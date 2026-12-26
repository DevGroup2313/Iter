// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// What really leaves this computer: Windows' own packet monitor listens at the network card itself, below everything that could be
// mistaken about it.

// this computer's two addresses inside the made-up tunnel
var mine4, mine6 = netip.MustParseAddr("10.99.0.2"), netip.MustParseAddr("fd99::2")

func monitor(words ...string) (string, error) {
	b, err := exec.Command("pktmon", words...).CombinedOutput()
	return strings.TrimSpace(string(b)), err
}

// listen begins to write down the head of every packet that passes a network card.
func (t *trial) listen(dir string) string {
	file := filepath.Join(dir, "card.etl")
	_, _ = monitor("stop")
	_, _ = monitor("filter", "remove")
	_ = os.Remove(file)
	said, err := monitor("start", "--capture", "--comp", "nics", "--pkt-size", "96", "--file-name", file, "--file-size", "400")
	t.ok(err == nil, "Windows' own packet monitor listens at the network card", said, err)
	if said, err = monitor("status"); err == nil {
		t.print("the monitor:", strings.Join(strings.Fields(said), " "))
	}
	return file
}

// The addresses of a home network, written here a second time, so that a mistake in Iter's own list is seen.
var atHome = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("224.0.0.0/4"), netip.MustParsePrefix("255.255.255.255/32"),
	netip.MustParsePrefix("fe80::/10"), netip.MustParsePrefix("fc00::/7"), netip.MustParsePrefix("ff00::/8"), netip.MustParsePrefix("::/128"),
}

// packets reads a record in the pcapng form, and gives each packet that holds an IP one, without what lies around it, and when it passed.
// It counts all of them.
func packets(file string, each func(at time.Time, p []byte)) (int, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	type card struct {
		kind  uint16 // 1 is Ethernet, 101 is bare IP
		parts uint64 // of a second, in which it counts the time
	}
	var cards []card
	n, le := 0, binary.LittleEndian
	for len(b) >= 12 {
		kind, size := le.Uint32(b), int(le.Uint32(b[4:]))
		if size < 12 || size > len(b) {
			return n, fmt.Errorf("a piece of %d bytes, and %d are left", size, len(b))
		}
		body := b[8 : size-4]
		b = b[size:]
		switch {
		case kind == 0x0a0d0d0a:
			if len(body) < 4 || le.Uint32(body) != 0x1a2b3c4d {
				return n, errors.New("not such a record")
			}
			cards = nil
		case kind == 1 && len(body) >= 8:
			c := card{le.Uint16(body), 1e6}
			for o := body[8:]; len(o) >= 4 && le.Uint16(o) != 0; { // what else is said of the card: 9 is how finely it counts
				l := int(le.Uint16(o[2:]))
				if le.Uint16(o) == 9 && l == 1 && len(o) > 4 && o[4] < 20 {
					c.parts = 1
					for range o[4] {
						c.parts *= 10
					}
				}
				o = o[min(len(o), 4+(l+3)&^3):]
			}
			cards = append(cards, c)
		case kind == 6 && len(body) >= 20:
			i, got := int(le.Uint32(body)), int(le.Uint32(body[12:]))
			if i >= len(cards) || 20+got > len(body) {
				return n, errors.New("a packet of a card that was not named")
			}
			n++
			c, when := cards[i], uint64(le.Uint32(body[4:]))<<32|uint64(le.Uint32(body[8:]))
			at := time.Unix(int64(when/c.parts), int64(float64(when%c.parts)/float64(c.parts)*1e9))
			p := body[20 : 20+got]
			if c.kind == 1 {
				if len(p) < 18 {
					continue
				}
				from, is := 14, binary.BigEndian.Uint16(p[12:])
				if is == 0x8100 {
					from, is = 18, binary.BigEndian.Uint16(p[16:])
				}
				if is != 0x0800 && is != 0x86dd {
					continue
				}
				p = p[from:]
			}
			each(at, p)
		}
	}
	return n, nil
}

// packet is what its first bytes say: who sent it, to whom, by which doors, and how much it carries.
type packet struct {
	from, to netip.Addr
	kind     byte // 6 is TCP, 17 is UDP
	door     [2]uint16
	marks    byte // TCP's: 4 is a reset
	data     int  // the bytes it carries; -1 if it does not say
}

func read(p []byte) (x packet) {
	var body []byte
	size := 0
	switch {
	case len(p) >= 20 && p[0]>>4 == 4:
		x.from, x.to = netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20]))
		head := int(p[0]&15) * 4
		x.kind, body, size = p[9], p[min(len(p), head):], int(binary.BigEndian.Uint16(p[2:]))-head
	case len(p) >= 40 && p[0]>>4 == 6:
		x.from, x.to = netip.AddrFrom16([16]byte(p[8:24])), netip.AddrFrom16([16]byte(p[24:40]))
		x.kind, body, size = p[6], p[40:], int(binary.BigEndian.Uint16(p[4:]))
	default:
		return
	}
	x.data = -1
	if (x.kind == 6 || x.kind == 17) && len(body) >= 4 {
		x.door = [2]uint16{binary.BigEndian.Uint16(body), binary.BigEndian.Uint16(body[2:])}
	}
	if x.kind == 6 && len(body) >= 14 && size > 0 {
		x.marks, x.data = body[13], size-int(body[12]>>4)*4
	} else if x.kind == 17 && size >= 8 {
		x.data = size - 8
	}
	return
}

func (x packet) String() string {
	switch x.kind {
	case 6:
		marks := ""
		for i, m := range []string{"FIN", "SYN", "RST", "PSH", "ACK"} {
			if x.marks>>i&1 == 1 {
				marks += " " + m
			}
		}
		return fmt.Sprintf("TCP port %d%s, %d bytes", x.door[1], marks, x.data)
	case 17:
		return fmt.Sprintf("UDP port %d", x.door[1])
	}
	return fmt.Sprintf("kind %d", x.kind)
}

// left ends that, and says whether anything left this computer for anywhere but home, other than through the tunnel.
func (t *trial) left(file string) {
	said, err := monitor("stop")
	card := strings.TrimSuffix(file, ".etl") + ".pcapng"
	if err == nil {
		said, err = monitor("etl2pcap", file, "--out", card)
	}
	near := func(ip netip.Addr) bool {
		for _, p := range atHome {
			if p.Contains(ip) {
				return true
			}
		}
		return false
	}
	seen, tunnel, resets, home := 0, 0, 0, map[string]int{}
	var away []string
	past := map[[2]netip.AddrPort]bool{} // the connections of what got past
	var all int
	if err == nil {
		all, err = packets(card, func(at time.Time, p []byte) {
			seen++
			x := read(p)
			switch {
			case !x.from.IsValid():
				away = append(away, fmt.Sprintf("not understood: %x", p[:min(len(p), 24)]))
			case x.from == mine4 || x.from == mine6: // this computer's address inside the tunnel: seen before it is sealed, never on a real card
				tunnel++
			case x.from.Is4() && x.from != t.here: // what others send here
			case near(x.to):
				home[fmt.Sprintf("%s %s", x.to, x)]++
			case x.from.Is6() && !near(x.from): // the same, by IPv6: this computer has no address of its own on the internet there
			case x.kind == 6 && x.marks&4 != 0 && x.data == 0: // Windows says "there is no such connection any more", and nothing else
				resets++
			default:
				away = append(away, fmt.Sprintf("%.2f s: %s door %d to %s %s", at.Sub(t.t0).Seconds(), x.from, x.door[0], x.to, x))
				past[[2]netip.AddrPort{netip.AddrPortFrom(x.from, x.door[0]), netip.AddrPortFrom(x.to, x.door[1])}] = true
			}
		})
	}
	size := int64(-1)
	if i, e := os.Stat(file); e == nil {
		size = i.Size()
	}
	t.print("the monitor wrote", size, "bytes;", strings.Join(strings.Fields(said), " "))
	if !t.ok(err == nil && all > 0, fmt.Sprintf("what it wrote down can be read: %d packets, %d of them IP", all, seen), err) {
		return
	}
	n := 0
	var l []string
	for what, k := range home {
		n += k
		l = append(l, fmt.Sprintf("%6d x %s", k, what))
	}
	sort.Strings(l)
	slices.Reverse(l)
	t.print("to its own network:", strings.Join(l[:min(len(l), 12)], "; "))
	t.ok(len(away) == 0 && seen > 100, fmt.Sprintf("the network card itself: %d packets while the internet was held, %d on their way into the tunnel, %d from this computer to its own network, and %d past the tunnel to anywhere else, beside %d empty resets", seen, tunnel, n, len(away), resets), len(away))
	for _, x := range away[:min(len(away), 60)] {
		t.print("  ", x)
	}
	for c := range past {
		whose := "not among those that were open when the internet was held"
		if o, is := t.were[c]; is {
			whose = "open before Iter: " + o
		}
		t.print("the connection", c[0], "to", c[1], "was", whose, "- all that passed on it:")
		lines := 0
		_, _ = packets(card, func(at time.Time, p []byte) {
			x := read(p)
			a, b := netip.AddrPortFrom(x.from, x.door[0]), netip.AddrPortFrom(x.to, x.door[1])
			if ((a == c[0] && b == c[1]) || (a == c[1] && b == c[0])) && lines < 40 {
				lines++
				t.print(fmt.Sprintf("     %.4f s: %s to %s %s", at.Sub(t.t0).Seconds(), a, b, x))
			}
		})
	}
}

// remember keeps which connections are open now, and whose they are: Windows' own list.
func (t *trial) remember() {
	t.were = map[[2]netip.AddrPort]string{}
	b, err := exec.Command("powershell", "-NoProfile", "-Command", `Get-NetTCPConnection -State Established | ForEach-Object { "$($_.LocalAddress) $($_.LocalPort) $($_.RemoteAddress) $($_.RemotePort) $((Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue).ProcessName) since $($_.CreationTime.ToUniversalTime().ToString('HH:mm:ss'))" }`).Output()
	if err != nil {
		t.print("Windows does not say which connections are open:", err)
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		w := strings.SplitN(strings.TrimSpace(line), " ", 5)
		if len(w) < 5 {
			continue
		}
		here, e1 := netip.ParseAddrPort(net.JoinHostPort(w[0], w[1]))
		there, e2 := netip.ParseAddrPort(net.JoinHostPort(w[2], w[3]))
		if e1 == nil && e2 == nil {
			t.were[[2]netip.AddrPort{here, there}] = w[4]
		}
	}
}

// crowd is a number of connections that were open before Iter was, held by a program that knows nothing of it. Each has its own moment to
// speak while the internet is held, so that every one of them is, at that moment, a connection that Windows judged long ago.
type crowd struct {
	many []net.Conn
	said sync.WaitGroup
	cut  atomic.Int64
}

func (t *trial) gather(n int) *crowd {
	c := &crowd{}
	for i := range n {
		at := []string{"1.1.1.1", "1.0.0.1", "8.8.8.8", "8.8.4.4", "9.9.9.9"}[i%5]
		kind, door := "tcp4", "443"
		if i%4 == 3 {
			kind = "udp4" // as browsers speak to many sites now
		}
		x, err := net.DialTimeout(kind, net.JoinHostPort(at, door), 4*time.Second)
		if err != nil {
			continue
		}
		if kind == "udp4" {
			_, _ = x.Write([]byte("a first word")) // a connection of this kind begins with one
		}
		c.many = append(c.many, x)
	}
	return c
}

// speak lets each of them say something at its own moment within the time given.
func (c *crowd) speak(during time.Duration) {
	for i, x := range c.many {
		c.said.Add(1)
		time.AfterFunc(during*time.Duration(i+1)/time.Duration(len(c.many)+1), func() {
			defer c.said.Done()
			for range 4 {
				_ = x.SetWriteDeadline(time.Now().Add(time.Second))
				if _, err := x.Write([]byte(strings.Repeat("is anybody still there? ", 16))); err != nil {
					c.cut.Add(1)
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			_ = x.Close()
		})
	}
}
