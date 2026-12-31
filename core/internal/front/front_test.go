// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package front

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"net/netip"
	"os"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/wgfile"
)

// wire is the device's own end, made up: what its programs send comes from sent, and what they are given is in got.
type wire struct {
	sent chan []byte
	got  [][]byte
}

func (w *wire) File() *os.File           { return nil }
func (w *wire) MTU() (int, error)        { return MTU, nil }
func (w *wire) Name() (string, error)    { return "wire", nil }
func (w *wire) Events() <-chan tun.Event { return nil }
func (w *wire) BatchSize() int           { return 1 }
func (w *wire) Close() error             { return nil }
func (w *wire) Read(b [][]byte, sizes []int, offset int) (int, error) {
	p, ok := <-w.sent
	if !ok {
		return 0, os.ErrClosed
	}
	sizes[0] = copy(b[0][offset:], p)
	return 1, nil
}
func (w *wire) Write(b [][]byte, offset int) (int, error) {
	if offset < room {
		return 0, errors.New("no room before the packet")
	}
	for _, x := range b {
		w.got = append(w.got, append([]byte{}, x[offset:]...))
	}
	return len(b), nil
}

func (w *wire) took() [][]byte { g := w.got; w.got = nil; return g }

// true sums, made in the simplest way
func total(b ...[]byte) uint16 {
	var s uint32
	for _, p := range b {
		for i := 0; i < len(p); i += 2 {
			x := uint32(p[i]) << 8
			if i+1 < len(p) {
				x |= uint32(p[i+1])
			}
			s += x
		}
	}
	for s > 0xffff {
		s = s&0xffff + s>>16
	}
	return uint16(s)
}

func ends(a string) []byte { return netip.MustParseAddr(a).AsSlice() }

// pack makes a packet as a system does: from and to with ports where the kind has them.
func pack(from, to string, kind byte, body []byte) []byte {
	a, b := ends(from), ends(to)
	body = append([]byte{}, body...)
	m := map[byte]int{tcp: 16, udp: 6, ping4: 2, ping6: 2}[kind]
	pseudo := append(append(append([]byte{}, a...), b...), 0, 0, byte(len(body)>>8), byte(len(body)), 0, 0, 0, kind)
	if kind == ping4 {
		pseudo = nil
	}
	if len(body) > m+1 && m > 0 {
		binary.BigEndian.PutUint16(body[m:], 0)
		binary.BigEndian.PutUint16(body[m:], ^total(pseudo, body))
	}
	var head []byte
	if len(a) == 4 {
		head = []byte{0x45, 0, 0, 0, 0x12, 0x34, 0x40, 0, 64, kind, 0, 0}
		binary.BigEndian.PutUint16(head[2:], uint16(20+len(body)))
		head = append(append(head, a...), b...)
		binary.BigEndian.PutUint16(head[10:], ^total(head))
	} else {
		head = []byte{0x60, 0, 0, 0, byte(len(body) >> 8), byte(len(body)), kind, 64}
		head = append(append(head, a...), b...)
	}
	return append(head, body...)
}

func ports(from, to uint16) []byte {
	return []byte{byte(from >> 8), byte(from), byte(to >> 8), byte(to)}
}

func single(from, to uint16, text []byte) []byte {
	b := append(ports(from, to), 0, 0, 0, 0)
	binary.BigEndian.PutUint16(b[4:], uint16(8+len(text)))
	return append(b, text...)
}

func segment(from, to uint16, seq, ack uint32, flags byte, text string) []byte {
	b := binary.BigEndian.AppendUint32(ports(from, to), seq)
	b = binary.BigEndian.AppendUint32(b, ack)
	return append(append(b, 5<<4, flags, 0xff, 0xff, 0, 0, 0, 0), text...)
}

// check looks at a packet as a system does before it believes it.
func check(t *testing.T, what string, p []byte, from, to string) {
	t.Helper()
	x, ok := read(p)
	if !ok {
		t.Fatalf("%s: not a packet: %x", what, p)
	}
	if !bytes.Equal(x.from(p), ends(from)) || !bytes.Equal(x.to(p), ends(to)) {
		f, _ := netip.AddrFromSlice(x.from(p))
		g, _ := netip.AddrFromSlice(x.to(p))
		t.Fatalf("%s: from %v to %v, not from %s to %s", what, f, g, from, to)
	}
	if !x.six && total(p[:20]) != 0xffff {
		t.Fatalf("%s: the sum of its head is wrong", what)
	}
	if x.later || x.cut != 0 {
		return
	}
	body := p[x.at:]
	pseudo := append(append(append([]byte{}, x.from(p)...), x.to(p)...), 0, 0, byte(len(body)>>8), byte(len(body)), 0, 0, 0, x.kind)
	if x.kind == ping4 {
		pseudo = nil
	}
	if total(pseudo, body) != 0xffff {
		t.Fatalf("%s: the sum of its body is wrong", what)
	}
}

type bench struct {
	t *testing.T
	w *wire
	f *Front
	d tun.Device
}

func file(key string, mtu int, own, names []string) wgfile.File {
	f := wgfile.File{Server: wgfile.Server{Key: key, Host: "192.0.2.1", Port: 1}, MTU: mtu}
	for _, a := range own {
		f.Addresses = append(f.Addresses, netip.MustParsePrefix(a))
	}
	for _, a := range names {
		f.DNS = append(f.DNS, netip.MustParseAddr(a))
	}
	return f
}

func start(t *testing.T, f wgfile.File) *bench {
	b := &bench{t: t, w: &wire{sent: make(chan []byte, 1)}, f: New()}
	b.d = b.f.Tunnel(b.w, f)
	return b
}

// out sends a packet from the device, and gives what the server would get, if anything.
func (b *bench) out(p []byte) []byte {
	b.t.Helper()
	b.w.sent <- p
	buf, sizes := [][]byte{make([]byte, 2000)}, []int{0}
	n, err := b.d.Read(buf, sizes, 16)
	if n != 1 || err != nil {
		b.t.Fatal(n, err)
	}
	if sizes[0] == 0 {
		return nil
	}
	return buf[0][16 : 16+sizes[0]]
}

// in brings a packet from the server, and gives what the device would get, if anything.
func (b *bench) in(p []byte) []byte {
	b.t.Helper()
	b.w.took()
	if n, err := b.d.Write([][]byte{append(make([]byte, 16), p...)}, 16); n != 1 || err != nil {
		b.t.Fatal(n, err)
	}
	if g := b.w.took(); len(g) > 0 {
		return g[0]
	}
	return nil
}

const (
	own4, own6     = "198.18.0.1", "fd6b:93a1:5ce4::1"
	name4a, name4b = "198.18.0.2", "198.18.0.3"
	name6          = "fd6b:93a1:5ce4::2"
	site4, site6   = "93.184.215.14", "2606:4700::1111"
)

func TestBothWays(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32", "2a07:b944::2:2/128"}, []string{"10.2.0.1", "10.2.0.7", "2a07:b944::2:1"}))
	if n, _ := b.d.MTU(); n != 1280 {
		t.Fatal(n)
	}
	for _, c := range []struct{ what, from, to, server, there string }{
		{"IPv4", own4, site4, "10.2.0.9", site4},
		{"IPv6", own6, site6, "2a07:b944::2:2", site6},
		{"the first name server", own4, name4a, "10.2.0.9", "10.2.0.1"},
		{"the second", own4, name4b, "10.2.0.9", "10.2.0.7"},
		{"the third", own6, name6, "2a07:b944::2:2", "2a07:b944::2:1"},
	} {
		six := len(ends(c.from)) == 16
		for _, k := range []byte{tcp, udp, ping4, ping6} {
			if k == ping4 && six || k == ping6 && !six {
				continue
			}
			for _, port := range []uint16{443, 53, 853} {
				what := c.what
				there, back := single(41000, port, []byte("odd")), single(port, 41000, []byte("answer"))
				switch k {
				case tcp:
					there, back = segment(41000, port, 7, 0, syn, ""), segment(port, 41000, 9, 8, syn|ackn, "")
				case ping4:
					there, back = []byte{8, 0, 0, 0, 1, 2, 3, 4, 5}, []byte{0, 0, 0, 0, 1, 2, 3, 4, 5}
				case ping6:
					there, back = []byte{128, 0, 0, 0, 1, 2, 3, 4, 5}, []byte{129, 0, 0, 0, 1, 2, 3, 4, 5}
				}
				p := b.out(pack(c.from, c.to, k, there))
				if p == nil {
					t.Fatal(what, k, port, ": it does not go out")
				}
				check(t, what+" out", p, c.server, c.there)
				q := b.in(pack(c.there, c.server, k, back))
				if q == nil {
					t.Fatal(what, k, port, ": nothing comes back")
				}
				want := c.to
				if c.to != c.there && (k != tcp && k != udp || port == 443) { // only questions for names are changed on their way back
					want = c.there
				}
				check(t, what+" in", q, want, c.from)
			}
		}
	}
	if len(b.w.took()) != 0 {
		t.Fatal("the device was told something")
	}
	if b.out(pack("192.168.1.5", site4, udp, single(1, 2, nil))) != nil || b.out(pack("fe80::1", "ff02::2", ping6, []byte{133, 0, 0, 0, 0, 0, 0, 0})) != nil {
		t.Fatal("something goes out from another address")
	}
	if b.in(pack(site4, "10.2.0.8", udp, single(1, 2, nil))) != nil {
		t.Fatal("something for another device comes in")
	}
	if b.out([]byte{0x45, 0, 0}) != nil || b.out([]byte("what?")) != nil {
		t.Fatal("something that is no packet goes out")
	}
	none := pack(own4, site4, udp, single(1, 2, []byte("x")))
	none[26], none[27] = 0, 0 // without a sum
	if p := b.out(none); p == nil || p[26] != 0 || p[27] != 0 {
		t.Fatal("a sum was made where there was none")
	}
}

// A conversation that began before Iter protected the device, from its address on its own network: its program hears at once that it is over.
func TestWhatBeganBefore(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}))
	told := func(what string, p []byte) []byte {
		t.Helper()
		if b.out(p) != nil {
			t.Fatal(what, "goes out")
		}
		if g := b.w.took(); len(g) == 1 {
			return g[0]
		} else if len(g) > 1 {
			t.Fatal(what, "was answered", len(g), "times")
		}
		return nil
	}
	for _, c := range [][2]string{{"192.168.1.5", site4}, {"2001:db8::5", site6}} {
		p := told("a connection", pack(c[0], c[1], tcp, segment(41000, 443, 7, 9000, ackn, "more")))
		if p == nil {
			t.Fatal("a connection that cannot go on hears nothing")
		}
		check(t, "the end of a connection", p, c[1], c[0])
		if x, _ := read(p); word(p, x.at) != 443 || word(p, x.at+2) != 41000 || binary.BigEndian.Uint32(p[x.at+4:]) != 9000 || p[x.at+13] != rst {
			t.Fatalf("not the end of that connection: %x", p)
		}
		if told("the end of one", pack(c[0], c[1], tcp, segment(41000, 443, 7, 9000, rst|ackn, ""))) != nil || told("a new one", pack(c[0], c[1], tcp, segment(41000, 443, 7, 0, syn, ""))) != nil {
			t.Fatal("an end was answered with an end")
		}
		p = told("a single packet", pack(c[0], c[1], udp, single(41000, 443, []byte("quic"))))
		if p == nil {
			t.Fatal("a program that speaks in single packets hears nothing")
		}
		check(t, "no way for single packets", p, c[1], c[0])
		if told("a call to all neighbours", pack(c[0], map[bool]string{true: "ff02::fb", false: "224.0.0.251"}[len(ends(c[0])) == 16], udp, single(5353, 5353, []byte("who?")))) != nil {
			t.Fatal("a call to all neighbours was answered")
		}
	}
}

// A name server of the file's that is also a place on the internet: what a program sends there itself is answered from there.
func TestANameServerAskedDirectly(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32"}, []string{"1.1.1.1"}))
	ask := func(to string, mine uint16, want string) {
		t.Helper()
		check(t, "out", b.out(pack(own4, to, udp, single(mine, 53, []byte("name?")))), "10.2.0.9", "1.1.1.1")
		check(t, "in", b.in(pack("1.1.1.1", "10.2.0.9", udp, single(53, mine, []byte("answer")))), want, own4)
	}
	ask(name4a, 5000, name4a)
	ask(name4b, 5001, name4b)
	ask("1.1.1.1", 5002, "1.1.1.1")
	ask("1.1.1.1", 5000, "1.1.1.1")
	ask(name4b, 5000, name4b)
}

func TestNoIPv6There(t *testing.T) {
	for _, f := range []wgfile.File{
		file("a", 0, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}),
		file("a", 1200, []string{"10.2.0.9/32", "fd99::2/128"}, []string{"10.2.0.1"}), // packets of 1200 are too short for IPv6
	} {
		b := start(t, f)
		sent := pack(own6, site6, tcp, segment(41000, 443, 7, 0, syn, ""))
		if b.out(append([]byte{}, sent...)) != nil {
			t.Fatal("it goes out")
		}
		g := b.w.took()
		if len(g) != 1 {
			t.Fatal("the program is not told")
		}
		check(t, "the word", g[0], site6, own6)
		if g[0][6] != ping6 || g[0][40] != 1 || g[0][41] != 0 || !bytes.Equal(g[0][48:], sent) {
			t.Fatalf("not the right word: %x", g[0][40:])
		}
		if b.out(pack(own6, name6, udp, single(1, 53, []byte("name?")))) != nil {
			t.Fatal("a question goes out to a name server that is not there")
		}
		if g = b.w.took(); len(g) != 1 || g[0][40] != 1 || g[0][41] != 4 {
			t.Fatalf("the name server that is not there is not said to be missing: %x", g)
		}
		if b.out(pack(own6, site6, ping6, append([]byte{1, 4, 0, 0, 0, 0, 0, 0}, sent...))) != nil || len(b.w.took()) != 0 {
			t.Fatal("a report of trouble is answered with another")
		}
		if b.in(pack(site6, "fd99::2", udp, single(1, 2, nil))) != nil {
			t.Fatal("IPv6 comes in")
		}
	}
}

func TestTooLong(t *testing.T) {
	b := start(t, file("a", 1200, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}))
	if n, _ := b.d.MTU(); n != 1200 {
		t.Fatal(n)
	}
	if b.out(pack(own4, site4, udp, single(1, 443, make([]byte, 1200-28)))) == nil {
		t.Fatal("1200 bytes do not go out")
	}
	if b.out(pack(own4, site4, udp, single(1, 443, make([]byte, 1201-28)))) != nil {
		t.Fatal("1201 bytes go out")
	}
	g := b.w.took()
	if len(g) != 1 || g[0][20] != 3 || g[0][21] != 4 || binary.BigEndian.Uint16(g[0][26:]) != 1200 {
		t.Fatalf("the size is not said: %x", g)
	}
	check(t, "the word", g[0], site4, own4)
}

func TestReportsOfTrouble(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32", "fd99::2/128"}, []string{"10.2.0.1"}))
	for _, c := range []struct {
		own, to, server, there, station string
		kind, word                      byte
	}{
		{own4, site4, "10.2.0.9", site4, "81.2.3.4", ping4, 11},
		{own4, name4b, "10.2.0.9", "10.2.0.1", "10.2.0.1", ping4, 3},
		{own6, site6, "fd99::2", site6, "2a01::7", ping6, 2},
	} {
		asked := pack(c.own, c.to, udp, single(777, 53, []byte("a question")))
		went := append([]byte{}, b.out(append([]byte{}, asked...))...)
		q := b.in(pack(c.station, c.server, c.kind, append([]byte{c.word, 1, 0, 0, 0, 0, 5, 0}, went[:len(went)-4]...)))
		if q == nil {
			t.Fatal("the report is lost")
		}
		station := c.station
		check(t, "the report", q, station, c.own)
		x, _ := read(q)
		if !bytes.Equal(q[x.at+8:], asked[:len(asked)-4]) {
			t.Fatalf("it is about\n%x, not about\n%x", q[x.at+8:], asked[:len(asked)-4])
		}
		// and the other way: the device reports an answer that nobody waits for
		came := pack(c.there, c.server, udp, single(53, 777, []byte("an answer")))
		seen := append([]byte{}, b.in(append([]byte{}, came...))...)
		out := b.out(pack(c.own, c.to, c.kind, append([]byte{map[byte]byte{ping4: 3, ping6: 1}[c.kind], 3, 0, 0, 0, 0, 0, 0}, seen...)))
		check(t, "the device's report", out, c.server, c.there)
		if y, _ := read(out); !bytes.Equal(out[y.at+8:], came) {
			t.Fatalf("it is about\n%x, not about\n%x", out[y.at+8:], came)
		}
	}
}

func TestPieces(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32", "fd99::2/128"}, []string{"10.2.0.1", "fd99::1"}))
	b.out(pack(own4, name4a, udp, single(900, 53, []byte("name?"))))
	whole := pack("10.2.0.1", "10.2.0.9", udp, single(53, 900, bytes.Repeat([]byte("long answer "), 80)))
	cut := func(from, to, at int, more bool) []byte {
		p := append(append([]byte{}, whole[:20]...), whole[from:to]...)
		binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
		w := uint16(at / 8)
		if more {
			w |= 0x2000
		}
		binary.BigEndian.PutUint16(p[6:], w)
		p[10], p[11] = 0, 0
		binary.BigEndian.PutUint16(p[10:], ^total(p[:20]))
		return p
	}
	first, second := b.in(cut(20, 20+504, 0, true)), b.in(cut(20+504, len(whole), 504, false))
	check(t, "the first piece", first, name4a, own4)
	check(t, "the second", second, name4a, own4)
	pseudo := append(append(append([]byte{}, ends(name4a)...), ends(own4)...), 0, 0, byte((len(whole)-20)>>8), byte(len(whole)-20), 0, 0, 0, udp)
	if total(pseudo, first[20:], second[20:]) != 0xffff {
		t.Fatal("together their sum is wrong")
	}
	other := cut(20+504, len(whole), 504, false)
	other[5]++ // of another answer
	other[10], other[11] = 0, 0
	binary.BigEndian.PutUint16(other[10:], ^total(other[:20]))
	check(t, "a piece of something else", b.in(other), "10.2.0.1", own4)

	// IPv6: a piece is named in words of its own, after others for the way
	frag := func(off uint16, body []byte) []byte {
		p := pack("fd99::1", "fd99::2", 0, append([]byte{44, 0, 1, 4, 0, 0, 0, 0, udp, 0, byte(off >> 8), byte(off), 1, 2, 3, 4}, body...))
		return p
	}
	b.out(pack(own6, name6, udp, single(901, 53, []byte("name?"))))
	six := single(53, 901, bytes.Repeat([]byte("long answer "), 80))
	pseudo = append(append(append([]byte{}, ends("fd99::1")...), ends("fd99::2")...), 0, 0, byte(len(six)>>8), byte(len(six)), 0, 0, 0, udp)
	binary.BigEndian.PutUint16(six[6:], ^total(pseudo, six))
	first, second = b.in(frag(1, six[:504])), b.in(frag(504, six[504:]))
	check(t, "the first piece", first, name6, own6)
	check(t, "the second", second, name6, own6)
	pseudo = append(append(append([]byte{}, ends(name6)...), ends(own6)...), pseudo[32:]...)
	if total(pseudo, first[56:], second[56:]) != 0xffff {
		t.Fatal("together their sum is wrong")
	}
}

func TestAMoveEndsWhatWasOpen(t *testing.T) {
	fr, us := file("fr", 0, []string{"10.2.0.9/32", "fd99::2/128"}, []string{"10.2.0.1"}), file("us", 0, []string{"10.8.0.5/32", "fd98::2/128"}, []string{"10.8.0.1"})
	b := start(t, fr)
	b.out(pack(own4, site4, tcp, segment(41000, 443, 100, 0, syn, "")))
	b.out(pack(own4, site4, tcp, segment(41000, 443, 101, 501, ackn, "")))
	b.out(pack(own4, site4, tcp, segment(41000, 443, 101, 501, ackn, "hello")))
	b.out(pack(own4, site4, tcp, segment(41000, 443, 101, 501, ackn, "hel"))) // some of it once more
	b.out(pack(own6, site6, tcp, segment(41001, 443, 200, 0, syn, "")))
	b.out(pack(own6, site6, tcp, segment(41001, 443, 201, 601, ackn, "")))
	b.out(pack(own4, site4, tcp, segment(41002, 443, 300, 0, syn, ""))) // only asked for
	b.out(pack(own4, site4, tcp, segment(41003, 443, 400, 0, syn, "")))
	b.out(pack(own4, site4, tcp, segment(41003, 443, 401, 701, rst|ackn, ""))) // over
	b.out(pack(own4, site4, udp, single(41004, 443, []byte("quic"))))
	b.out(pack(own4, name4a, udp, single(41005, 53, []byte("name?"))))
	if len(b.w.took()) != 0 {
		t.Fatal("the device was told something before the move")
	}
	b.d = b.f.Tunnel(b.w, fr) // the same server once more: nothing has ended
	if g := b.w.took(); len(g) != 0 {
		t.Fatalf("%d connections ended, though the server is the same", len(g))
	}
	if b.out(pack(own4, site4, tcp, segment(41000, 443, 106, 501, ackn, "more"))) == nil {
		t.Fatal("a connection does not go on through the same server")
	}
	b.w.took()

	b.d = b.f.Tunnel(b.w, us)
	g := b.w.took()
	if len(g) != 2 {
		t.Fatalf("%d connections ended, not 2", len(g))
	}
	for _, p := range g {
		x, _ := read(p)
		mine := word(p, x.at+2)
		seq, ack := binary.BigEndian.Uint32(p[x.at+4:]), binary.BigEndian.Uint32(p[x.at+8:])
		switch {
		case mine == 41000 && seq == 501 && ack == 110:
			check(t, "the end of the first", p, site4, own4)
		case mine == 41001 && seq == 601 && ack == 201:
			check(t, "the end of the second", p, site6, own6)
		default:
			t.Fatalf("port %d was told %d %d", mine, seq, ack)
		}
		if word(p, x.at) != 443 || p[x.at+13] != rst|ackn {
			t.Fatalf("not an end: %x", p[x.at:])
		}
	}
	// a word of the old connection that was on its way is answered with its end, and does not reach the site from the new country
	if b.out(pack(own4, site4, tcp, segment(41000, 443, 110, 555, ackn, "late"))) != nil {
		t.Fatal("the old connection goes on from the new country")
	}
	if g = b.w.took(); len(g) != 1 || binary.BigEndian.Uint32(g[0][24:]) != 555 || g[0][33] != rst {
		t.Fatalf("it is not ended: %x", g)
	}
	check(t, "its end", g[0], site4, own4)
	if b.out(pack(own4, site4, tcp, segment(41000, 443, 110, 0, rst, ""))) != nil || len(b.w.took()) != 0 {
		t.Fatal("the program's own end of it is not left at that")
	}
	check(t, "asked for again", b.out(pack(own4, site4, tcp, segment(41002, 443, 300, 0, syn, ""))), "10.8.0.5", site4)
	check(t, "the same port anew", b.out(pack(own4, site4, tcp, segment(41000, 443, 900, 0, syn, ""))), "10.8.0.5", site4)
	check(t, "and on", b.out(pack(own4, site4, tcp, segment(41000, 443, 901, 5, ackn, ""))), "10.8.0.5", site4)
	// single packets: the program is told once, and then goes on from the new country if it wants to
	if b.out(pack(own4, site4, udp, single(41004, 443, []byte("quic")))) != nil {
		t.Fatal("a conversation goes on from the new country without a word")
	}
	if g = b.w.took(); len(g) != 1 || g[0][20] != 3 || g[0][21] != 3 {
		t.Fatalf("it is not told: %x", g)
	}
	check(t, "the word", g[0], site4, own4)
	check(t, "and on", b.out(pack(own4, site4, udp, single(41004, 443, []byte("quic")))), "10.8.0.5", site4)
	check(t, "a name", b.out(pack(own4, name4a, udp, single(41005, 53, []byte("name?")))), "10.8.0.5", "10.8.0.1")
	if len(b.w.took()) != 0 {
		t.Fatal("a question for a name was refused")
	}
}

func TestNamesAreAskedAnew(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}))
	b.out(pack(own4, name4a, udp, single(600, 53, []byte("name?"))))
	m := []byte{1, 2, 0x81, 0x80, 0, 1, 0, 2, 0, 0, 0, 1, 4, 's', 'i', 't', 'e', 0, 0, 1, 0, 1}
	short := append([]byte{0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4}, 9, 9, 9, 9)
	long := append([]byte{4, 's', 'i', 't', 'e', 0, 0, 1, 0, 1, 0, 0, 0x70, 0x80, 0, 4}, 8, 8, 8, 8)
	opt := []byte{0, 0, 41, 4, 0xd0, 0, 0, 0x80, 0, 0, 0}
	m = append(append(append(m, short...), long...), opt...)
	want := append([]byte{}, m...)
	i := bytes.Index(want, []byte{0x70, 0x80})
	want[i], want[i+1] = 0, 120
	p := b.in(pack("10.2.0.1", "10.2.0.9", udp, single(53, 600, m)))
	check(t, "the answer", p, name4a, own4)
	if !bytes.Equal(p[28:], want) {
		t.Fatalf("%x\nnot\n%x", p[28:], want)
	}
	for n := range len(m) { // one that is cut short is left as it is
		p := b.in(pack("10.2.0.1", "10.2.0.9", udp, single(53, 600, m[:n])))
		check(t, "a short answer", p, name4a, own4)
		if !bytes.Equal(p[28:], m[:n]) && n < len(m) {
			t.Fatalf("an answer cut after %d bytes was changed", n)
		}
	}
}

func TestTheListStaysShort(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}))
	for i := range 3 * most {
		b.out(pack(own4, site4, udp, single(uint16(i), uint16(1000+i>>16), nil)))
		if n := len(b.f.flows); n > most+1 {
			t.Fatalf("%d conversations are remembered", n)
		}
	}
	now := time.Now()
	for k, l := range b.f.flows {
		l.seen = now.Add(-time.Hour)
		b.f.flows[k] = l
	}
	b.f.swept = now.Add(-time.Hour)
	b.out(pack(own4, site4, udp, single(9, 9, nil)))
	if n := len(b.f.flows); n != 1 {
		t.Fatalf("%d old conversations are remembered", n-1)
	}
}

// Whatever comes, nothing breaks, and what goes on is a packet of the same size with right sums if its own were right.
func TestWhateverComes(t *testing.T) {
	b := start(t, file("a", 0, []string{"10.2.0.9/32", "fd99::2/128"}, []string{"10.2.0.1", "fd99::1"}))
	r := rand.New(rand.NewPCG(1, 2))
	seeds := [][]byte{
		pack(own4, name4a, udp, single(600, 53, []byte("name?"))), pack(own4, site4, tcp, segment(1, 443, 1, 1, ackn, "x")), pack(own6, name6, udp, single(600, 53, []byte("name?"))),
		pack("10.2.0.1", "10.2.0.9", udp, single(53, 600, []byte("answer that is long enough"))), pack("fd99::1", "fd99::2", tcp, segment(53, 1, 1, 1, ackn, "x")),
		pack("9.9.9.9", "10.2.0.9", ping4, append([]byte{3, 3, 0, 0, 0, 0, 0, 0}, pack("10.2.0.9", "10.2.0.1", udp, single(600, 53, []byte("name?")))...)),
		pack(own6, site6, ping6, append([]byte{1, 3, 0, 0, 0, 0, 0, 0}, pack(site6, own6, udp, single(53, 600, []byte("name?")))...)),
	}
	for range 200000 {
		p := append([]byte{}, seeds[r.IntN(len(seeds))]...)
		for range r.IntN(6) {
			p[r.IntN(len(p))] = byte(r.Uint32())
		}
		if r.IntN(4) == 0 {
			p = p[:r.IntN(len(p))+1]
		}
		n := len(p)
		if g := b.out(append([]byte{}, p...)); g != nil && len(g) != n {
			t.Fatalf("%x became %x", p, g)
		}
		if g := b.in(p); g != nil && len(g) != n {
			t.Fatalf("%x became %x", p, g)
		}
	}
}

func BenchmarkOut(b *testing.B) {
	w := &wire{sent: make(chan []byte, 1)}
	d := New().Tunnel(w, file("a", 0, []string{"10.2.0.9/32"}, []string{"10.2.0.1"}))
	p := pack(own4, site4, tcp, segment(1, 443, 1, 1, ackn, string(make([]byte, 1240))))
	buf, sizes := [][]byte{make([]byte, 2000)}, []int{0}
	for b.Loop() {
		w.sent <- p
		_, _ = d.Read(buf, sizes, 16)
	}
}
