// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package front is one and the same network before every tunnel, on the tablet and on the Mac.
//
// Each server knows a device by an address of the server's own choosing, and has a name server of its own. If the device's system were
// told of each, it would have to lay a new network in the place of the old one whenever the country changes, and between the two, for some
// thousandths of a second, what another program sends can go out beside the tunnel (Android 11 was seen to do that). So the system is
// told of one address and of two name servers, once, for as long as Iter protects the device; here, inside Iter, they are changed into
// what the server knows, and back.
//
// The front also tells the device's programs what their system would have told them: that a connection has ended, when the country is no
// longer the one it was made from, and that there is no IPv6, where a server has none.
package front

import (
	"bytes"
	"encoding/binary"
	"net/netip"
	"sync"
	"time"

	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/wgfile"
)

// MTU is the size of a packet that passes everywhere.
const MTU = 1280

// Own is the address the device has, one of each kind, and Names the name servers it is told of. The first range is kept by the
// internet's own rules for measuring instruments, the second for private networks: neither is anyone's.
var (
	Own   = []netip.Prefix{netip.MustParsePrefix("198.18.0.1/32"), netip.MustParsePrefix("fd6b:93a1:5ce4::1/128")}
	Names = []netip.Addr{netip.MustParseAddr("198.18.0.2"), netip.MustParseAddr("fd6b:93a1:5ce4::2"), netip.MustParseAddr("198.18.0.3")}
)

const (
	ping4, tcp, udp, ping6 = 1, 6, 17, 58

	room    = 16               // before each packet, for what the device's driver puts there
	most    = 6144             // connections remembered at one time
	fresh   = 120              // seconds a name found is kept by the device's system: soon after a move, it is asked for anew
	quiet   = 3 * time.Minute  // a conversation of single packets that has been still for so long is over
	forgets = 3 * time.Hour    // and a connection
	sweep   = 30 * time.Second // between two looks at what can be forgotten
)

// side is one kind of address, IPv4 or IPv6.
type side struct {
	own    []byte   // the device's, as its system knows it
	names  [][]byte // the name servers', the same
	server []byte   // the device's, as the server knows it; nil: the server knows none
	also   [][]byte // every one the file gives
	real   [][]byte // the server's name servers, in the places of names
}

// Front is what stays when a tunnel is changed for another.
type Front struct {
	mu    sync.Mutex
	to    string // the server the last tunnel led to, and the addresses it knew the device by
	turn  uint32 // which tunnel this is, counting only those that led elsewhere than the one before
	flows map[flow]last
	swept time.Time
	asked [2][2][1 << 16]byte // which of the two name servers a port of the device has asked: [IPv6][TCP][port]
}

// flow is one conversation of a program of the device with a place on the internet.
type flow struct {
	there       [16]byte
	port, mine  uint16
	six, single bool // single: in single packets (UDP)
}

// last is where it stood.
type last struct {
	seq, ack uint32 // the next byte from the device; the next one it waits for
	turn     uint32
	seen     time.Time
}

// New makes a front, before any tunnel.
func New() *Front { return &Front{flows: map[flow]last{}} }

type device struct {
	tun.Device
	f     *Front
	sides [2]side
	mtu   int
	turn  uint32

	mu   sync.Mutex // of what follows, which only Write uses
	keep [][]byte
	cut  [8]uint32 // the last answers of a name server that came in pieces
	cuts int
}

// Tunnel puts the front before the device's own end of a tunnel to the server a file names. Closing it closes that end.
func (f *Front) Tunnel(t tun.Device, file wgfile.File) tun.Device {
	d := &device{Device: t, f: f, mtu: MTU}
	if file.MTU > 0 && file.MTU < MTU {
		d.mtu = file.MTU
	}
	to := file.Server.Key + file.Server.Host
	for i := range d.sides {
		s := &d.sides[i]
		four := i == 0
		for _, p := range Own {
			if p.Addr().Is4() == four {
				s.own = p.Addr().AsSlice()
			}
		}
		for _, p := range file.Addresses {
			if a := p.Addr().Unmap(); a.Is4() == four && (four || d.mtu >= MTU) { // IPv6 needs packets of 1280
				s.also = append(s.also, a.AsSlice())
				to += a.String()
			}
		}
		if len(s.also) > 0 {
			s.server = s.also[0]
		}
		var real [][]byte
		for _, a := range file.DNS {
			if a = a.Unmap(); a.Is4() == four {
				real = append(real, a.AsSlice())
			}
		}
		for _, a := range Names {
			if a.Is4() != four {
				continue
			}
			s.names = append(s.names, a.AsSlice())
			if n := len(s.names) - 1; len(real) > 0 {
				s.real = append(s.real, real[min(n, len(real)-1)])
			}
		}
	}
	f.mu.Lock()
	var ended [][]byte
	if to != f.to {
		f.to = to
		f.turn++
		for k, l := range f.flows {
			switch {
			case l.turn+1 < f.turn: // from two countries ago
				delete(f.flows, k)
			case !k.single && l.ack != 0: // one that was only asked for is asked for again, from the new country
				ended = append(ended, reset(k.six, k.address(), d.sides[at(k.six)].own, k.port, k.mine, l.ack, l.seq, true))
			}
		}
	}
	d.turn = f.turn
	f.mu.Unlock()
	for _, p := range ended {
		d.tell(p)
	}
	return d
}

func (d *device) MTU() (int, error) { return d.mtu, nil }

// tell gives the device a packet of the front's own.
func (d *device) tell(p []byte) {
	if p != nil {
		_, _ = d.Device.Write([][]byte{p}, room)
	}
}

// Read takes what the device sends, and gives on what goes to the server.
func (d *device) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	n, err := d.Device.Read(bufs, sizes, offset)
	for i := range n {
		if sizes[i] > 0 && !d.out(bufs[i][offset:offset+sizes[i]]) {
			sizes[i] = 0 // nothing: it is passed over
		}
	}
	return n, err
}

// Write takes what the server sends, and gives on what is for the device.
func (d *device) Write(bufs [][]byte, offset int) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keep = d.keep[:0]
	for _, b := range bufs {
		if len(b) > offset && d.in(b[offset:]) {
			d.keep = append(d.keep, b)
		}
	}
	if len(d.keep) == 0 {
		return len(bufs), nil
	}
	if n, err := d.Device.Write(d.keep, offset); err != nil {
		return n, err
	}
	return len(bufs), nil
}

func at(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

// out changes a packet the device sends; false: it goes no further.
func (d *device) out(p []byte) bool {
	x, ok := read(p)
	if !ok {
		return false
	}
	s := &d.sides[at(x.six)]
	from, to := x.from(p), x.to(p)
	if !bytes.Equal(from, s.own) { // from before the front was there, or what a system says to its neighbours
		if x.ports(p) {
			d.tell(ended(p, x))
		}
		return false
	}
	if s.server == nil {
		d.tell(refuse(p, x, noNetwork, 0))
		return false
	}
	if len(p) > d.mtu {
		d.tell(refuse(p, x, tooLong, d.mtu))
		return false
	}
	name := index(s.names, to)
	if name >= 0 && s.real == nil { // the server has name servers of the other kind only
		d.tell(refuse(p, x, noNetwork, 0))
		return false
	}
	if x.ports(p) {
		mine, port := word(p, x.at), word(p, x.at+2)
		if port == 53 || port == 853 {
			d.f.mu.Lock()
			d.f.asked[at(x.six)][at(x.kind == tcp)][mine] = byte(name + 1)
			d.f.mu.Unlock()
		}
		if back, on := d.goes(p, x, to, mine, port, name >= 0); !on {
			d.tell(back)
			return false
		}
	}
	d.within(p, x, s.own, s.server, s.names, s.real, false)
	x.change(p, x.src(), s.server)
	if name >= 0 {
		x.change(p, x.dst(), s.real[name])
	}
	return true
}

// goes writes down where a conversation stands. One that was begun from another country has ended: it goes no further, and what is
// returned tells the device.
func (d *device) goes(p []byte, x parts, to []byte, mine, port uint16, name bool) ([]byte, bool) {
	k := flow{port: port, mine: mine, six: x.six, single: x.kind == udp}
	copy(k.there[:], to)
	now := time.Now()
	d.f.mu.Lock()
	defer d.f.mu.Unlock()
	l, known := d.f.flows[k]
	if x.kind == udp {
		if name {
			return nil, true // a question for a name is over as soon as it is answered
		}
		if known && l.turn != d.turn && now.Sub(l.seen) < quiet {
			delete(d.f.flows, k) // said once: a program that does not hear it goes on from the new country
			return refuse(p, x, noPort, 0), false
		}
		d.f.remember(k, last{turn: d.turn, seen: now}, now)
		return nil, true
	}
	if len(p) < x.at+20 {
		return nil, false
	}
	flags := p[x.at+13]
	seq, ack := binary.BigEndian.Uint32(p[x.at+4:]), binary.BigEndian.Uint32(p[x.at+8:])
	if known && l.turn != d.turn && flags&(syn|ackn|rst) != syn {
		if flags&(ackn|rst) == ackn {
			return reset(x.six, to, x.from(p), port, mine, ack, 0, false), false
		}
		return nil, false
	}
	if flags&rst != 0 {
		delete(d.f.flows, k)
		return nil, true
	}
	n := uint32(len(p) - x.at - int(p[x.at+12]>>4)*4)
	if int32(n) < 0 {
		n = 0
	}
	if flags&(syn|fin) != 0 {
		n++
	}
	if known && l.turn == d.turn && int32(seq+n-l.seq) < 0 {
		n = l.seq - seq // sent once more
	}
	d.f.remember(k, last{seq: seq + n, ack: ack, turn: d.turn, seen: now}, now)
	return nil, true
}

// remember keeps the list of conversations short.
func (f *Front) remember(k flow, l last, now time.Time) {
	f.flows[k] = l
	if len(f.flows) <= most && now.Sub(f.swept) < sweep {
		return
	}
	f.swept = now
	for o, l := range f.flows {
		if age := now.Sub(l.seen); age > forgets || o.single && age > quiet {
			delete(f.flows, o)
		}
	}
	if len(f.flows) > most {
		for o := range f.flows {
			if o != k {
				delete(f.flows, o)
			}
			if len(f.flows) <= most*3/4 {
				break
			}
		}
	}
}

func (k flow) address() []byte {
	if k.six {
		return k.there[:]
	}
	return k.there[:4]
}

// in changes a packet that comes from the server; false: it goes no further.
func (d *device) in(p []byte) bool {
	x, ok := read(p)
	if !ok {
		return false
	}
	s := &d.sides[at(x.six)]
	from, to := x.from(p), x.to(p)
	if s.server == nil || index(s.also, to) < 0 {
		return false
	}
	name := -1
	if n := index(s.real, from); n >= 0 {
		switch {
		case x.later:
			for _, c := range d.cut {
				if c == x.cut && c != 0 {
					name = n
				}
			}
		case x.ports(p):
			if port := word(p, x.at); port == 53 || port == 853 {
				d.f.mu.Lock()
				name = int(d.f.asked[at(x.six)][at(x.kind == tcp)][word(p, x.at+2)]) - 1
				d.f.mu.Unlock()
			}
			if name >= 0 && x.cut != 0 {
				d.cut[d.cuts%len(d.cut)] = x.cut
				d.cuts++
			}
		}
	}
	d.within(p, x, s.server, s.own, s.real, s.names, true)
	x.change(p, x.dst(), s.own)
	if name >= 0 && name < len(s.names) {
		x.change(p, x.src(), s.names[name])
		if x.kind == udp && x.cut == 0 && word(p, x.at) == 53 {
			soon(p, x)
		}
	}
	return true
}

// within changes the packet that a report of trouble (ICMP) tells of, and carries the beginning of: in from a server, that is one the device
// had sent; out from the device, one it had been sent.
func (d *device) within(p []byte, x parts, was, is []byte, names, others [][]byte, sent bool) {
	if x.later || x.cut != 0 || len(p) < x.at+8 || !trouble(x.kind, p[x.at]) {
		return
	}
	q := p[x.at+8:]
	y, ok := begin(q)
	if !ok || y.six != x.six {
		return
	}
	one, other := y.src(), y.dst()
	if !sent {
		one, other = other, one
	}
	n := len(was)
	if !bytes.Equal(q[one:one+n], was) {
		return
	}
	y.change(q, one, is)
	if i := index(names, q[other:other+n]); i >= 0 && i < len(others) && !y.later && len(q) >= y.at+4 {
		far, near := word(q, y.at+2), word(q, y.at)
		if !sent {
			far, near = near, far
		}
		if far == 53 || far == 853 {
			if sent {
				d.f.mu.Lock()
				i = int(d.f.asked[at(x.six)][at(y.kind == tcp)][near]) - 1
				d.f.mu.Unlock()
			}
			if i >= 0 && i < len(others) {
				y.change(q, other, others[i])
			}
		}
	}
	x.sum(p)
}

// ---------- packets ----------

const fin, syn, rst, ackn = 1, 2, 4, 16

func word(p []byte, at int) uint16 { return binary.BigEndian.Uint16(p[at:]) }

func index(list [][]byte, a []byte) int {
	for i, x := range list {
		if bytes.Equal(x, a) {
			return i
		}
	}
	return -1
}

// parts is where the parts of a packet are.
type parts struct {
	six   bool
	kind  byte
	at    int    // where what it carries begins
	cut   uint32 // of one that was cut into pieces: which one it was
	later bool   // not the first piece: there are no ports in it
}

func (x parts) src() int {
	if x.six {
		return 8
	}
	return 12
}

func (x parts) dst() int {
	if x.six {
		return 24
	}
	return 16
}

func (x parts) size() int {
	if x.six {
		return 16
	}
	return 4
}

func (x parts) from(p []byte) []byte { return p[x.src() : x.src()+x.size()] }
func (x parts) to(p []byte) []byte   { return p[x.dst() : x.dst()+x.size()] }

// ports says whether the packet begins with the two ports of a conversation.
func (x parts) ports(p []byte) bool {
	return !x.later && (x.kind == tcp || x.kind == udp) && len(p) >= x.at+8
}

// read looks at a whole packet.
func read(p []byte) (parts, bool) {
	x, ok := begin(p)
	if !ok || x.six && len(p) != 40+int(word(p, 4)) || !x.six && len(p) != int(word(p, 2)) {
		return x, false
	}
	return x, true
}

// begin looks at the beginning of a packet, of which the rest may be missing.
func begin(p []byte) (parts, bool) {
	if len(p) >= 20 && p[0]>>4 == 4 {
		x := parts{kind: p[9], at: int(p[0]&15) * 4}
		if piece := word(p, 6); piece&0x3fff != 0 {
			x.cut, x.later = 1<<16|uint32(word(p, 4)), piece&0x1fff != 0
		}
		return x, x.at >= 20 && x.at <= len(p)
	}
	if len(p) < 40 || p[0]>>4 != 6 {
		return parts{}, false
	}
	x := parts{six: true, kind: p[6], at: 40}
	for {
		switch x.kind {
		case 0, 43, 60: // words for the way, for the way's stations, for the other end
			if len(p) < x.at+8 {
				return x, false
			}
			x.kind, x.at = p[x.at], x.at+8+int(p[x.at+1])*8
		case 44: // a piece
			if len(p) < x.at+8 {
				return x, false
			}
			piece := word(p, x.at+2)
			if piece&^6 != 0 {
				x.cut = binary.BigEndian.Uint32(p[x.at+4:]) | 1
			}
			x.kind, x.at = p[x.at], x.at+8
			if piece&^7 != 0 {
				x.later = true
				return x, x.at <= len(p)
			}
		default:
			return x, x.at <= len(p)
		}
		if x.at > len(p) {
			return x, false
		}
	}
}

// fix corrects a sum after some of the bytes it covers have changed (RFC 1624).
func fix(p []byte, at int, was, is []byte) {
	s := uint32(^word(p, at))
	for i := 0; i+1 < len(was); i += 2 {
		s += uint32(^word(was, i)) + uint32(word(is, i))
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	binary.BigEndian.PutUint16(p[at:], ^uint16(s))
}

// change puts another address in the place of the one at a place of the packet, and corrects every sum that covers it.
func (x parts) change(p []byte, at int, is []byte) {
	var old [16]byte
	was := old[:copy(old[:], p[at:at+len(is)])]
	copy(p[at:], is)
	if !x.six {
		fix(p, 10, was, is)
	}
	if x.later {
		return
	}
	switch sum := x.at + mark(x.kind); {
	case x.kind != tcp && x.kind != udp && !(x.six && x.kind == ping6), len(p) < sum+2:
	case x.kind == udp && word(p, sum) == 0: // none was made
	default:
		fix(p, sum, was, is)
		if x.kind == udp && word(p, sum) == 0 {
			p[sum], p[sum+1] = 0xff, 0xff
		}
	}
}

// mark is where the sum of what a packet carries is.
func mark(kind byte) int {
	switch kind {
	case tcp:
		return 16
	case udp:
		return 6
	}
	return 2
}

// sum makes the sum of what a whole packet carries anew.
func (x parts) sum(p []byte) {
	m := x.at + mark(x.kind)
	p[m], p[m+1] = 0, 0
	var s uint32
	add := func(b []byte) {
		for ; len(b) > 1; b = b[2:] {
			s += uint32(b[0])<<8 | uint32(b[1])
		}
		if len(b) == 1 {
			s += uint32(b[0]) << 8
		}
	}
	add(p[x.at:])
	if x.kind != ping4 {
		add(x.from(p))
		add(x.to(p))
		s += uint32(len(p)-x.at) + uint32(x.kind)
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	if s = uint32(^uint16(s)); s == 0 && x.kind == udp {
		s = 0xffff
	}
	binary.BigEndian.PutUint16(p[m:], uint16(s))
}

// made is the beginning of a packet of the front's own: all of it with the room before it, the packet, and its parts.
func made(six bool, from, to []byte, kind byte, body int) ([]byte, []byte, parts) {
	head := 20
	if six {
		head = 40
	}
	all := make([]byte, room+head+body)
	p := all[room:]
	x := parts{six: six, kind: kind, at: head}
	if six {
		p[0], p[6], p[7] = 0x60, kind, 64
		binary.BigEndian.PutUint16(p[4:], uint16(body))
	} else {
		p[0], p[8], p[9] = 0x45, 64, kind
		binary.BigEndian.PutUint16(p[2:], uint16(head+body))
	}
	copy(p[x.src():], from)
	copy(p[x.dst():], to)
	if !six {
		binary.BigEndian.PutUint16(p[10:], 0xffff)
		var none [10]byte
		fix(p, 10, none[:], p[:10])
		fix(p, 10, none[:8], p[12:20])
	}
	return all, p, x
}

// reset ends a connection of the device's, as the other end would.
func reset(six bool, from, to []byte, port, mine uint16, seq, ack uint32, acks bool) []byte {
	all, p, x := made(six, from, to, tcp, 20)
	b := p[x.at:]
	binary.BigEndian.PutUint16(b, port)
	binary.BigEndian.PutUint16(b[2:], mine)
	binary.BigEndian.PutUint32(b[4:], seq)
	b[12], b[13] = 5<<4, rst
	if acks {
		binary.BigEndian.PutUint32(b[8:], ack)
		b[13] |= ackn
	}
	x.sum(p)
	return all
}

// ended answers a packet of a conversation that began before the front was there, from the device's address on its own network: it cannot go
// on from here, and its program is told so at once, as the other end would tell it.
func ended(p []byte, x parts) []byte {
	if x.kind == udp {
		return refuse(p, x, noPort, 0)
	}
	if len(p) < x.at+20 || p[x.at+13]&(ackn|rst) != ackn {
		return nil
	}
	return reset(x.six, x.to(p), x.from(p), word(p, x.at+2), word(p, x.at), binary.BigEndian.Uint32(p[x.at+8:]), 0, false)
}

type why int

const (
	noNetwork why = iota
	noPort
	tooLong
)

// trouble says whether a word of the network's own (ICMP) is a report of trouble, which carries the packet it is about.
func trouble(kind, word byte) bool {
	return kind == ping4 && (word == 3 || word == 4 || word == 5 || word == 11 || word == 12) || kind == ping6 && word < 128
}

// refuse says why a packet goes no further, as a station on its way would. Of a report of trouble, nothing is reported.
func refuse(p []byte, x parts, w why, size int) []byte {
	to := x.to(p)
	if x.later || (x.kind == ping4 || x.kind == ping6) && (len(p) <= x.at || trouble(x.kind, p[x.at])) || x.six && to[0] == 0xff || !x.six && to[0] >= 224 {
		return nil
	}
	if w == noNetwork && x.kind == udp {
		w = noPort // the only word of the two that a system passes on at once to a program that speaks in single packets
	}
	kind, keep, words := byte(ping4), 548, [3][2]byte{{3, 0}, {3, 3}, {3, 4}}
	if x.six {
		kind, keep, words = ping6, MTU-48, [3][2]byte{{1, 0}, {1, 4}, {2, 0}}
	}
	keep = min(keep, len(p))
	all, q, y := made(x.six, to, x.from(p), kind, 8+keep)
	b := q[y.at:]
	b[0], b[1] = words[w][0], words[w][1]
	binary.BigEndian.PutUint16(b[6:], uint16(size))
	copy(b[8:], p[:keep])
	y.sum(q)
	return all
}

// soon has the device's system forget a name it found after two minutes at most: after a move, a site may be somewhere else.
func soon(p []byte, x parts) {
	m := p[x.at+8:]
	if len(m) < 12 {
		return
	}
	i := 12
	name := func() bool { // passes over a name
		for i < len(m) {
			switch n := int(m[i]); {
			case n == 0:
				i++
				return true
			case n >= 0xc0:
				i += 2
				return i <= len(m)
			case n > 63:
				return false
			default:
				i += n + 1
			}
		}
		return false
	}
	for range word(m, 4) {
		if !name() || i+4 > len(m) {
			return
		}
		i += 4
	}
	var places []int
	for range int(word(m, 6)) + int(word(m, 8)) + int(word(m, 10)) {
		if !name() || i+10 > len(m) {
			return
		}
		if kind := word(m, i); kind != 41 && binary.BigEndian.Uint32(m[i+4:]) > fresh {
			places = append(places, i+4)
		}
		i += 10 + int(word(m, i+8))
		if i > len(m) {
			return
		}
	}
	if len(places) == 0 {
		return
	}
	for _, at := range places {
		binary.BigEndian.PutUint32(m[at:], fresh)
	}
	if word(p, x.at+6) != 0 {
		x.sum(p)
	}
}
