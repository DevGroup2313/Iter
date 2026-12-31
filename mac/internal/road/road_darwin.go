// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package road is what the Mac knows of its ways out: its network cards, and the table that says which of them leads where.
package road

import (
	"cmp"
	"encoding/binary"
	"errors"
	"log"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"unsafe"

	"golang.org/x/net/route"
	"golang.org/x/sys/unix"
)

// Way is a way to the whole internet: a road for everything, or one of the two halves that VPNs lay in its place.
type Way struct {
	Card   int        // the number of its network card
	Name   string     // and its name
	Gate   netip.Addr // the next machine on it, if it is named by an address
	Six    bool       // for IPv6
	Half   bool
	VPN    bool // the card is not a real one
	Scoped bool // only a program that names the card takes it
	Gone   bool // Iter has taken it out of the table
}

// Ways reads them from the Mac's table, but for those of one card (Iter's own). A road that only a program naming the card would take
// is not among them: the Mac's own programs have several of those. Nor is one that Iter has turned.
func Ways(but string) []Way {
	return slices.DeleteFunc(table(), func(w Way) bool { return w.Name == but || w.Scoped || w.Turned() })
}

// Whole is every road for everything by a real card and a next machine on it, also those that only a program naming the card would take.
func Whole() []Way {
	return slices.DeleteFunc(table(), func(w Way) bool { return w.VPN || w.Half || !w.Gate.IsValid() || w.Turned() })
}

// Away is every road that Iter has turned.
func Away() []Way { return slices.DeleteFunc(table(), func(w Way) bool { return !w.Turned() }) }

// Turned says whether a road leads to the machine that is not there.
func (w Way) Turned() bool { return w.Gate.IsValid() && w.Gate.WithZone("") == nowhere(w.Six) }

// Same says whether two roads have one and the same place in the table, whatever machine they lead by.
func (w Way) Same(o Way) bool {
	return w.Card == o.Card && w.Six == o.Six && w.Half == o.Half && w.Scoped == o.Scoped
}

func table() []Way {
	table, err := route.FetchRIB(unix.AF_UNSPEC, route.RIBTypeRoute, 0)
	if err != nil {
		return nil
	}
	messages, err := route.ParseRIB(route.RIBTypeRoute, table)
	if err != nil {
		return nil
	}
	var out []Way
	for _, x := range messages {
		m, ok := x.(*route.RouteMessage)
		if !ok || m.Flags&unix.RTF_UP == 0 || m.Flags&(unix.RTF_HOST|unix.RTF_REJECT|unix.RTF_BLACKHOLE) != 0 {
			continue
		}
		w := Way{Card: m.Index, Scoped: m.Flags&unix.RTF_IFSCOPE != 0}
		if to, bits := place(m.Addrs); bits > 1 || !to.IsValid() || (bits == 0 && !to.IsUnspecified()) {
			continue
		} else {
			w.Six, w.Half = to.Is6(), bits == 1
		}
		c, err := net.InterfaceByIndex(m.Index)
		if err != nil || c.Flags&net.FlagUp == 0 || c.Flags&net.FlagLoopback != 0 {
			continue
		}
		w.Name, w.VPN = c.Name, virtual(c)
		if len(m.Addrs) > unix.RTAX_GATEWAY {
			w.Gate = address(m.Addrs[unix.RTAX_GATEWAY])
		}
		out = append(out, w)
	}
	return out
}

func address(a route.Addr) netip.Addr {
	switch a := a.(type) {
	case *route.Inet4Addr:
		return netip.AddrFrom4(a.IP)
	case *route.Inet6Addr:
		return netip.AddrFrom16(a.IP)
	}
	return netip.Addr{}
}

// place is where a road leads: an address, and how many of its bits count.
func place(a []route.Addr) (netip.Addr, int) {
	if len(a) <= unix.RTAX_NETMASK {
		return netip.Addr{}, 0
	}
	bits := 0
	for _, b := range address(a[unix.RTAX_NETMASK]).AsSlice() {
		for ; b&0x80 != 0; b <<= 1 {
			bits++
		}
	}
	return address(a[unix.RTAX_DST]), bits
}

func virtual(c *net.Interface) bool {
	for _, w := range []string{"utun", "ppp", "ipsec", "tun", "tap", "gif", "stf"} {
		if strings.HasPrefix(c.Name, w) {
			return true
		}
	}
	return false
}

// Real is the way out that Iter's sealed packets take: the first whole road by a real card, or one that another VPN has taken, if there
// is no other. Its Card is 0 if there is none at all.
func Real(ways []Way, six bool) Way {
	var second Way
	for _, w := range ways {
		if w.Half || w.Six != six {
			continue
		}
		if !w.VPN {
			return w
		}
		if second.Card == 0 {
			second = w
		}
	}
	return second
}

// Stands says whether a road that was taken away could be taken again: its card is up, and has an address of that kind.
func (w Way) Stands() bool {
	c, err := net.InterfaceByIndex(w.Card)
	if err != nil || c.Name != w.Name || c.Flags&net.FlagUp == 0 || c.Flags&net.FlagRunning == 0 {
		return false
	}
	list, _ := c.Addrs()
	for _, a := range list {
		if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr().Is6() == w.Six && !p.Addr().IsLinkLocalUnicast() {
			return true
		}
	}
	return false
}

// ---------- changes to the Mac's table ----------

var count atomic.Int32

// message is something for the Mac's table, in the table's own form.
func message(kind, flags, card int, to netip.Prefix, gate route.Addr) ([]byte, error) {
	m := route.RouteMessage{Version: unix.RTM_VERSION, Type: kind, Flags: flags | unix.RTF_UP | unix.RTF_STATIC, ID: uintptr(os.Getpid()), Seq: int(count.Add(1)), Addrs: make([]route.Addr, unix.RTAX_MAX)}
	m.Addrs[unix.RTAX_DST] = spoken(to.Addr(), card)
	if gate != nil {
		m.Addrs[unix.RTAX_GATEWAY] = gate
	}
	if flags&unix.RTF_HOST == 0 {
		m.Addrs[unix.RTAX_NETMASK] = mask(to)
	}
	if flags&unix.RTF_IFSCOPE != 0 {
		m.Index = card
	}
	return m.Marshal()
}

// send tells the table, and gives its answer.
func send(b []byte) error {
	s, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		return err
	}
	defer unix.Close(s)
	_, err = unix.Write(s, b)
	return err
}

func say(kind, flags, card int, to netip.Prefix, gate route.Addr) error {
	b, err := message(kind, flags, card, to, gate)
	if err != nil {
		return err
	}
	return send(b)
}

// spoken is an address as the table speaks of it: one that is only good on its own card carries the card's number within.
func spoken(a netip.Addr, card int) route.Addr {
	if a = a.WithZone("").Unmap(); a.Is4() {
		return &route.Inet4Addr{IP: a.As4()}
	}
	b := a.As16()
	if a.IsLinkLocalUnicast() {
		b[2], b[3] = byte(card>>8), byte(card)
	}
	return &route.Inet6Addr{IP: b}
}

func mask(p netip.Prefix) route.Addr {
	b := net.CIDRMask(p.Bits(), p.Addr().BitLen())
	if len(b) == 4 {
		return &route.Inet4Addr{IP: [4]byte(b)}
	}
	return &route.Inet6Addr{IP: [16]byte(b)}
}

// Lead sends a range of addresses into a card.
func Lead(card int, to netip.Prefix) error {
	return say(unix.RTM_ADD, 0, card, to, &route.LinkAddr{Index: card})
}

func (w Way) whole() (netip.Prefix, int) {
	to, flags := netip.MustParsePrefix("0.0.0.0/0"), unix.RTF_GATEWAY
	if w.Six {
		to = netip.MustParsePrefix("::/0")
	}
	if w.Scoped {
		flags |= unix.RTF_IFSCOPE
	}
	return to, flags
}

// Drop takes the road out of the table.
func (w Way) Drop() error {
	to, flags := w.whole()
	return say(unix.RTM_DELETE, flags, w.Card, to, spoken(w.Gate, w.Card))
}

// Put lays it there again.
func (w Way) Put() error {
	to, flags := w.whole()
	return say(unix.RTM_ADD, flags, w.Card, to, spoken(w.Gate, w.Card))
}

// Host lays a road of its own to one machine, by the next machine on this one.
func (w Way) Host(a netip.Addr) error {
	return say(unix.RTM_ADD, unix.RTF_GATEWAY|unix.RTF_HOST, w.Card, netip.PrefixFrom(a, a.BitLen()), spoken(w.Gate, w.Card))
}

// Unhost takes such a road away.
func Unhost(a netip.Addr) error {
	return say(unix.RTM_DELETE, unix.RTF_HOST, 0, netip.PrefixFrom(a, a.BitLen()), nil)
}

// Unlearn has the Mac forget the hardware's own number of a machine on the same network, if it knows it: for that card, or for all, as it
// was learnt. Nothing else is asked for, since the Mac keeps a fixed way to its router beside it, which would go in its place.
func Unlearn(card int, a netip.Addr) {
	for _, e := range entries(card, a) {
		flags := unix.RTF_HOST | unix.RTF_LLINFO
		if e.scoped {
			flags |= unix.RTF_IFSCOPE
		}
		_ = say(unix.RTM_DELETE, flags, card, netip.PrefixFrom(a.WithZone(""), a.BitLen()), nil)
	}
}

// ---------- a road that leads nowhere ----------

// nowhere is the next machine of a road that is to lead nowhere. It is not there, and never was: the one address is of a range that belongs
// to no one, the other of Iter's own making.
func nowhere(six bool) netip.Addr {
	if six {
		return netip.MustParseAddr("fe80::4974:6572")
	}
	return netip.MustParseAddr("240.73.116.101")
}

// entry is what the Mac knows of a machine on a card's network: the hardware's own number, if it has one, whether it was written down by
// hand, and whether it is known for that card alone.
type entry struct {
	number       net.HardwareAddr
	hand, scoped bool
}

func entries(card int, a netip.Addr) []entry {
	family := unix.AF_INET
	if a.Is6() {
		family = unix.AF_INET6
	}
	table, err := route.FetchRIB(family, route.RIBType(unix.NET_RT_FLAGS), unix.RTF_LLINFO)
	if err != nil {
		return nil
	}
	messages, err := route.ParseRIB(route.RIBType(unix.NET_RT_FLAGS), table)
	if err != nil {
		return nil
	}
	var out []entry
	for _, x := range messages {
		m, ok := x.(*route.RouteMessage)
		if !ok || m.Index != card || len(m.Addrs) <= unix.RTAX_GATEWAY || address(m.Addrs[unix.RTAX_DST]) != a.WithZone("") {
			continue
		}
		if l, ok := m.Addrs[unix.RTAX_GATEWAY].(*route.LinkAddr); ok {
			out = append(out, entry{slices.Clone(l.Addr), m.Flags&unix.RTF_STATIC != 0, m.Flags&unix.RTF_IFSCOPE != 0})
		}
	}
	return out
}

// Neighbour is the hardware's own number of a machine on the same network, if the Mac has spoken with it.
func Neighbour(card int, a netip.Addr) string {
	for _, e := range entries(card, a) {
		if len(e.number) > 0 {
			return e.number.String()
		}
	}
	return ""
}

// write puts a machine down among those on a card's network, by hand. The Mac never looks for one that was written down by hand and
// without a number: nothing is asked on the network, and whatever is sent there is thrown away.
func write(card int, a netip.Addr, e entry) error {
	b, err := written(card, a, e)
	if err != nil {
		return err
	}
	if err = send(b); errors.Is(err, unix.EEXIST) {
		return nil
	}
	return err
}

// written is the message for it. The Mac wants room for a number, twelve bytes, and the word how many of them are filled. The library can
// only write the room full, so the word is put right afterwards: a machine whose number is only empty bytes is taken for one that is there,
// and a connection of Apple's fast road goes on by the machine it remembers.
func written(card int, a netip.Addr, e entry) ([]byte, error) {
	flags, at := unix.RTF_HOST, unix.SizeofRtMsghdr+unix.SizeofSockaddrInet4
	if a.Is6() {
		at = unix.SizeofRtMsghdr + unix.SizeofSockaddrInet6
		if len(e.number) == 0 { // with this mark, the Mac empties the number (bsd/netinet6/nd6.c: nd6_rtrequest)
			flags |= unix.RTF_LLINFO
		}
	}
	if e.scoped {
		flags |= unix.RTF_IFSCOPE
	}
	room := make([]byte, 12)
	if copy(room, e.number) < len(e.number) {
		return nil, errors.New("a number of an unknown kind")
	}
	b, err := message(unix.RTM_ADD, flags, card, netip.PrefixFrom(a.WithZone(""), a.BitLen()), &route.LinkAddr{Index: card, Addr: room})
	if err != nil {
		return nil, err
	}
	if len(b) < at+unix.SizeofSockaddrDatalink || b[at] != unix.SizeofSockaddrDatalink || b[at+1] != unix.AF_LINK || int(b[at+6]) != len(room) {
		return nil, errors.New("the message for the table is not as it was")
	}
	b[at+6] = byte(len(e.number))
	return b, nil
}

// turn has one road lead nowhere, right after the Mac has forgotten the machine by which it led.
func (w Way) turn() error {
	Unlearn(w.Card, w.Gate)
	return w.lead(nowhere(w.Six))
}

// lead has a road that is in the table go by another next machine.
func (w Way) lead(gate netip.Addr) error {
	to, flags := w.whole()
	return say(unix.RTM_CHANGE, flags, w.Card, to, spoken(gate, w.Card))
}

// Turn has roads lead nowhere, without a moment in which they are not there. A connection of Apple's fast road remembers the number of the
// next machine, and goes on by it when its way is taken from it, when there is none, and whenever the Mac cannot say at once where the way
// leads. Two things have it forget that number: that the Mac itself forgets the machine while the way still leads by it, which every
// connection is told, however silent it is (bsd/net/route.c: ROUTE_LLENTRY_DELETED); and a way that stands, to a machine without a number,
// at the next thing it sends (bsd/skywalk/nexus/flowswitch/fsw_ethernet.c: fsw_ethernet_resolve). So both are done, at one stroke. The Mac
// asks for the machine's number again as soon as a sealed packet goes by it; one that a person wrote down by hand is written down again. A
// road that could not be turned is one that Whole still finds.
func Turn(list []Way) {
	type place struct {
		card int
		gate netip.Addr
	}
	hand := map[place][]entry{}
	for _, w := range list {
		if err := write(w.Card, nowhere(w.Six), entry{scoped: true}); err != nil {
			log.Println("the machine that is not there:", w.Name, w.Six, err)
		}
		hand[place{w.Card, w.Gate}] = slices.DeleteFunc(entries(w.Card, w.Gate), func(e entry) bool { return !e.hand })
	}
	for _, w := range list {
		if err := w.turn(); err != nil {
			log.Println("a way out could not be turned:", w.Name, w.Six, w.Scoped, err)
		}
	}
	for _, w := range Whole() { // where a card has a second road beside the one for all, the Mac finds the second when it is asked for the first
		if second, ok := w.second(); ok {
			if err := errors.Join(second.Drop(), w.turn(), second.Put()); err != nil {
				log.Println("two ways out by one card:", w.Name, w.Six, err)
			}
		}
	}
	for at, list := range hand {
		for _, e := range list {
			if err := write(at.card, at.gate, e); err != nil {
				log.Println("a machine written down by hand:", at.card, err)
			}
		}
	}
}

// second is the road that a card has beside one for all, for the programs that name the card, if Iter has turned it.
func (w Way) second() (Way, bool) {
	list := Away()
	i := slices.IndexFunc(list, func(o Way) bool { return !w.Scoped && o.Scoped && o.Card == w.Card && o.Six == w.Six })
	if i < 0 {
		return Way{}, false
	}
	return list[i], true
}

// Return has roads lead again as they did before they were turned, or lays them anew if Iter had taken them away. One that the Mac itself
// has taken away since does not come back.
func Return(list []Way) {
	list = slices.Clone(list)
	slices.SortStableFunc(list, func(a, b Way) int { return cmp.Compare(one(a.Scoped), one(b.Scoped)) }) // those for all first
	turned := func(w Way) bool { return slices.ContainsFunc(Away(), w.Same) }
	for i := range list {
		w := list[i]
		if turned(w) {
			if second, ok := w.second(); ok { // its turn comes later in the list
				err := second.Drop()
				if j := slices.IndexFunc(list, second.Same); err == nil && j >= 0 {
					list[j].Gone = true
				}
			}
			err := w.lead(w.Gate)
			if err == nil && !turned(w) {
				continue
			}
			w.Gone = w.Drop() == nil
			log.Println("a way out could not be turned back:", w.Name, w.Six, w.Scoped, err)
		}
		if w.Gone && w.Stands() {
			if err := w.Put(); err != nil && !errors.Is(err, unix.EEXIST) {
				log.Println("a way out could not be put back:", w.Name, w.Six, w.Scoped, err)
			}
		}
	}
	for _, w := range Away() { // none that leads nowhere is ever left behind
		log.Println("a way out to nowhere was left:", w.Name, w.Six, w.Scoped, w.Drop())
	}
	cards, _ := net.Interfaces()
	for _, c := range cards {
		Unlearn(c.Index, nowhere(false))
		Unlearn(c.Index, nowhere(true))
	}
}

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

// Wifi says whether a network card is the Mac's Wi-Fi.
func Wifi(name string) bool {
	s, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	if err != nil {
		return false
	}
	defer unix.Close(s)
	var r struct { // struct ifreq
		name [16]byte
		kind uint32
		_    [12]byte
	}
	if len(name) >= len(r.name) {
		return false
	}
	copy(r.name[:], name)
	const ask, wifi = 0xc02069ad, 3 // SIOCGIFFUNCTIONALTYPE, IFRTYPE_FUNCTIONAL_WIFI_INFRA
	_, _, no := unix.Syscall(unix.SYS_IOCTL, uintptr(s), ask, uintptr(unsafe.Pointer(&r)))
	return no == 0 && r.kind == wifi
}

// Watch calls changed whenever the table or a card has changed.
func Watch(changed func()) error {
	s, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		return err
	}
	unix.CloseOnExec(s)
	go func() {
		b := make([]byte, 4096)
		for {
			n, err := unix.Read(s, b)
			if err != nil {
				if err == unix.EINTR || err == unix.ENOBUFS {
					changed()
					continue
				}
				return
			}
			if n < 4 {
				continue
			}
			switch b[3] {
			case unix.RTM_ADD, unix.RTM_DELETE, unix.RTM_CHANGE:
				if n >= 12 && binary.NativeEndian.Uint32(b[8:])&unix.RTF_HOST != 0 {
					continue // a way to one machine
				}
				changed()
			case unix.RTM_NEWADDR, unix.RTM_DELADDR, unix.RTM_IFINFO, unix.RTM_IFINFO2:
				changed()
			}
		}
	}()
	return nil
}
