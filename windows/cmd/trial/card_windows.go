// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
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

// packets reads a record in the pcapng form, and gives each packet that holds an IP one, without what lies around it. It counts all of them.
func packets(file string, each func(p []byte)) (int, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	var kinds []uint16 // of each card: 1 is Ethernet, 101 is bare IP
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
			kinds = nil
		case kind == 1 && len(body) >= 2:
			kinds = append(kinds, le.Uint16(body))
		case kind == 6 && len(body) >= 20:
			card, got := int(le.Uint32(body)), int(le.Uint32(body[12:]))
			if card >= len(kinds) || 20+got > len(body) {
				return n, errors.New("a packet of a card that was not named")
			}
			n++
			p := body[20 : 20+got]
			if kinds[card] == 1 {
				if len(p) < 18 {
					continue
				}
				at, is := 14, binary.BigEndian.Uint16(p[12:])
				if is == 0x8100 {
					at, is = 18, binary.BigEndian.Uint16(p[16:])
				}
				if is != 0x0800 && is != 0x86dd {
					continue
				}
				p = p[at:]
			}
			each(p)
		}
	}
	return n, nil
}

// ends reads who sent a packet, to whom, and by which door (0: it has none).
func ends(p []byte) (from, to netip.Addr, port string) {
	var kind byte
	var body []byte
	switch {
	case len(p) >= 20 && p[0]>>4 == 4:
		from, to = netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20]))
		kind, body = p[9], p[min(len(p), int(p[0]&15)*4):]
	case len(p) >= 40 && p[0]>>4 == 6:
		from, to = netip.AddrFrom16([16]byte(p[8:24])), netip.AddrFrom16([16]byte(p[24:40]))
		kind, body = p[6], p[40:]
	default:
		return
	}
	port = fmt.Sprintf("kind %d", kind)
	if (kind == 6 || kind == 17) && len(body) >= 4 {
		port = fmt.Sprintf("%s port %d", map[byte]string{6: "TCP", 17: "UDP"}[kind], binary.BigEndian.Uint16(body[2:]))
	}
	return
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
	seen, tunnel, home, away := 0, 0, map[string]int{}, map[string]int{}
	var all int
	if err == nil {
		all, err = packets(card, func(p []byte) {
			seen++
			from, to, port := ends(p)
			switch {
			case !from.IsValid():
				away[fmt.Sprintf("not understood: %x", p[:min(len(p), 24)])]++
			case from == mine4 || from == mine6: // this computer's address inside the tunnel: seen before it is sealed, never on a real card
				tunnel++
			case from.Is4() && from != t.here: // what others send here
			case near(to):
				home[fmt.Sprintf("%s %s", to, port)]++
			case from.Is6() && !near(from): // the same, by IPv6: this computer has no address of its own on the internet there
			default:
				away[fmt.Sprintf("%s to %s %s", from, to, port)]++
			}
		})
	}
	size := int64(-1)
	if i, e := os.Stat(file); e == nil {
		size = i.Size()
	}
	t.print("the monitor wrote", size, "bytes;", said)
	if !t.ok(err == nil && all > 0, fmt.Sprintf("what it wrote down can be read: %d packets, %d of them IP", all, seen), err) {
		return
	}
	list := func(m map[string]int) (string, int) {
		n := 0
		var l []string
		for what, k := range m {
			n += k
			l = append(l, fmt.Sprintf("%6d x %s", k, what))
		}
		sort.Strings(l)
		slices.Reverse(l)
		return strings.Join(l[:min(len(l), 12)], "; "), n
	}
	at, near4 := list(home)
	out, n := list(away)
	t.print("to its own network:", at)
	t.ok(n == 0 && seen > 100, fmt.Sprintf("the network card itself: %d packets while the internet was held, %d on their way into the tunnel, %d from this computer to its own network, and %d past the tunnel to anywhere else", seen, tunnel, near4, n), out)
}
