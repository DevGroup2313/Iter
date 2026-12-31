// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package machine is the Mac, for the brain.
package machine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/brain"
	"iter/internal/front"
	"iter/internal/wgfile"
	"iter/internal/wire"
	"iter/mac/internal/hold"
	"iter/mac/internal/names"
	"iter/mac/internal/pair"
	"iter/mac/internal/road"
	"iter/mac/internal/tool"
)

// Machine is the Mac. One and the same network card of Iter's stands on it from the first Hold to the last, whatever country the tunnel leads
// to (core/internal/front): while nobody reads from it, whatever goes into it goes nowhere.
type Machine struct {
	Block *hold.Hold
	Log   *device.Logger // what the tunnel says, when a trial asks for it

	front  *front.Front
	wire   *wire.Wire
	socks  *pair.Pair
	server netip.AddrPort
	out    string // the way by which the sealed packets leave

	at   place
	turn int    // which network this is, counting from the first
	name string // what it is called: the newer the Mac, the less it tells that to anyone but a program the person has allowed it to
}

// place is what a network is known by: the card, the next machine, and that machine's own number, which may be known only a little later.
type place struct{ card, gate, number string }

func (p place) same(o place) bool {
	return p.card == o.card && p.gate == o.gate && (p.number == o.number || p.number == "" || o.number == "")
}

// New makes the Mac, with the file in which it writes down what it changes.
func New(path string) *Machine { return &Machine{Block: hold.New(path)} }

// Now is the time on the wall: Go's other clock stands still while the Mac sleeps.
func (m *Machine) Now() time.Time { return time.Now().Round(0) }

func (m *Machine) way(six bool) road.Way {
	for _, w := range m.Block.Ways() {
		if !w.Half && !w.VPN && w.Six == six {
			return w
		}
	}
	return road.Way{}
}

// Online says whether there is a way out besides the tunnel.
func (m *Machine) Online() bool { return m.way(false).Card != 0 || m.way(true).Card != 0 }

// OnlyV6 says whether that way is for IPv6 alone.
func (m *Machine) OnlyV6() bool { return m.way(false).Card == 0 && m.way(true).Card != 0 }

// OtherVPN says whether another VPN has taken the way out.
func (m *Machine) OtherVPN() bool {
	for _, w := range m.Block.Ways() {
		if w.VPN {
			return true
		}
	}
	return false
}

// Find looks up the address of a server. While the internet is held, the network's own name servers are asked by Iter itself, and nobody
// else may ask them.
func (m *Machine) Find(host string) (string, error) {
	six := m.OnlyV6()
	if !m.Block.On() {
		c, stop := context.WithTimeout(context.Background(), 6*time.Second)
		defer stop()
		a, err := names.Find(c, net.DefaultResolver, host, six)
		return a.String(), err
	}
	w := m.way(six)
	list := names.Of(w.Card)
	list = list[:min(len(list), 3)]
	defer m.Block.Ask(list)()
	err := errors.New("no name server")
	for _, s := range list {
		var a netip.Addr
		if a, err = names.Ask(w.Card, s, host, six); err == nil {
			return a.String(), nil
		}
	}
	return "", err
}

// Hold holds everything that would leave beside the tunnel, or lets it go.
func (m *Machine) Hold(on bool) error {
	if on {
		if m.front == nil {
			m.front = front.New()
		}
		a := time.Now()
		err := m.Block.Begin()
		if took := time.Since(a); took > time.Millisecond {
			log.Printf("held after %d ms: %v", took.Milliseconds(), err)
		}
		return err
	}
	m.front = nil
	m.Block.End()
	go names.Fresh()
	return nil
}

// Open begins a tunnel in the place of the one there was.
func (m *Machine) Open(file string) error {
	f, err := wgfile.Read([]byte(file))
	if err != nil {
		return err
	}
	host, err := netip.ParseAddr(f.Server.Host)
	if err != nil {
		return err
	}
	m.Close()
	if err := m.Hold(true); err != nil {
		return err
	}
	m.server = netip.AddrPortFrom(host, uint16(f.Server.Port))
	if err := m.Block.Server(m.server); err != nil {
		return err
	}
	fd, err := m.Block.Twin()
	if err != nil {
		return err
	}
	t, err := tun.CreateTUNFromFile(os.NewFile(uintptr(fd), ""), 0) // it closes the file if it fails
	if err != nil {
		return err
	}
	w := m.way(host.Is6())
	m.out, m.socks = told(w), pair.New(card(w))
	m.wire, err = wire.Open(m.front.Tunnel(t, f), m.socks, f, m.logger(), func() error { return nil })
	return err
}

// card is the number of the card the sealed packets leave by. Without a way out they are tied to the Mac's own inside, where they go nowhere.
func card(w road.Way) int {
	if w.Card != 0 {
		return w.Card
	}
	if c, err := net.InterfaceByName("lo0"); err == nil {
		return c.Index
	}
	return 1
}

// told is a way and the Mac's own addresses on it, in one line, to see whether anything about it is new.
func told(w road.Way) string {
	if w.Card == 0 {
		return ""
	}
	c, err := net.InterfaceByIndex(w.Card)
	if err != nil {
		return ""
	}
	a, _ := c.Addrs()
	return fmt.Sprint(w.Card, w.Gate, a)
}

// Changed is called when the Mac's table of ways, or one of its cards, has changed.
func (m *Machine) Changed() {
	m.Block.Changed()
	if m.wire == nil {
		return
	}
	w := m.way(m.server.Addr().Is6())
	if s := told(w); s != "" && s != m.out {
		log.Println("the way out is another one:", w.Name)
		m.out = s
		m.socks.Card(w.Card)
		_ = m.Block.Server(m.server)
		_ = m.wire.Moved()
	}
}

// Look says what network the Mac is on.
func (m *Machine) Look() brain.Net {
	w := m.way(false)
	if w.Card == 0 {
		w = m.way(true)
	}
	if w.Card == 0 {
		return brain.Net{}
	}
	now := place{w.Name, w.Gate.String(), road.Neighbour(w.Card, w.Gate)}
	switch {
	case !m.at.same(now):
		m.at, m.name = now, ""
		m.turn++
	case m.at.number == "":
		m.at.number = now.number
	}
	n := brain.Net{ID: strconv.Itoa(m.turn), Wifi: road.Wifi(w.Name), Internet: true}
	if n.Wifi {
		if m.name == "" {
			m.name = called(w.Name)
		}
		n.Name = m.name
	}
	return n
}

// Named is what Iter's window says the network is called.
func (m *Machine) Named(name string) {
	if name != "" {
		m.name = name
	}
}

// called is the name of the Wi-Fi network a card is on, if the Mac tells it to its administrator. Newer ones keep it to themselves; then the
// window reads it, once the person has allowed that.
func called(card string) string {
	said, _ := tool.Run("", "/usr/sbin/ipconfig", "getsummary", card)
	for _, l := range strings.Split(said, "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(l), "SSID : "); ok && name != "<redacted>" {
			return strings.TrimSpace(name)
		}
	}
	return ""
}

// Close ends the tunnel. The internet stays held.
func (m *Machine) Close() {
	if m.wire != nil {
		m.wire.Close()
		m.wire = nil
	}
}

// Arrived has the Mac forget the names of sites it found before.
func (m *Machine) Arrived() { go names.Fresh() }

// Pulse says how the tunnel is.
func (m *Machine) Pulse() (brain.Pulse, error) {
	if m.wire == nil {
		return brain.Pulse{}, errors.New("no tunnel")
	}
	p, err := m.wire.Pulse()
	if errors.Is(err, wire.ErrEnded) {
		m.wire = nil
	}
	return p, err
}

func (m *Machine) logger() *device.Logger {
	if m.Log != nil {
		return m.Log
	}
	return device.NewLogger(device.LogLevelSilent, "")
}

// Running says whether an earlier Iter held the Mac when it ended: the brain then takes it over (Adopt).
func (m *Machine) Running() bool { return m.Block.Running() }
