// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"errors"
	"net/netip"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/brain"
	"iter/internal/front"
	"iter/internal/keep"
	"iter/internal/wgfile"
	"iter/internal/wire"
)

// network is what Android says of the network the tablet is on, beside the tunnel.
type network struct {
	ID       string `json:"id"`
	Name     string `json:"name"` // of a Wi-Fi network, if Android tells it
	Wifi     bool   `json:"wifi"`
	Internet bool   `json:"internet"` // Android has reached the internet through it
	Online   bool   `json:"online"`
	V6       bool   `json:"v6"`     // IPv6 only
	Ask      bool   `json:"ask"`    // Android would tell the name, or tell it always, if a person allowed it
	Always   string `json:"always"` // Android's own word for "always"
}

// machine is the tablet, for the brain. One and the same network of Iter's stands on it from the first Hold to the last, whatever
// country the tunnel leads to (core/internal/front): while nobody reads from it, whatever goes into it goes nowhere.
type machine struct {
	t     *Tablet
	net   network
	held  bool
	fd    int // Iter's own hold on that network
	front *front.Front
	wire  *wire.Wire
	made  func(fd int) (tun.Device, error)
}

// Now is the time on the wall: the other clock of Android stands still while the tablet sleeps.
func (m *machine) Now() time.Time { return time.Now().Round(0) }

func (m *machine) Online() bool   { return m.net.Online }
func (m *machine) OnlyV6() bool   { return m.net.V6 }
func (m *machine) OtherVPN() bool { return false } // Android has one VPN at a time, and has asked the person which

func (m *machine) Find(host string) (string, error) {
	a, err := m.t.ask(12*time.Second, nil, "find", map[string]any{"host": host})
	if err != nil {
		return "", err
	}
	six := ""
	for _, x := range a.List {
		ip, err := netip.ParseAddr(x)
		if err != nil || ip.Zone() != "" {
			continue
		}
		if ip = ip.Unmap(); ip.Is4() && !m.net.V6 {
			return ip.String(), nil
		}
		if six == "" {
			six = ip.String()
		}
	}
	if six == "" {
		return "", errors.New("no address for the server")
	}
	return six, nil
}

// shape is what Android is told of that network.
func shape() map[string]any {
	return map[string]any{"addresses": front.Own, "names": front.Names, "routes": routes(front.Names), "mtu": front.MTU}
}

func (m *machine) Hold(on bool) error {
	if on && m.held {
		return nil
	}
	if !on { // said even if nothing is held here: Android may still hold what was laid before this process began (Hand.java)
		if m.held {
			shut(m.fd)
		}
		m.held, m.front = false, nil
		m.t.road.put(map[string]any{"t": "let"})
		return nil
	}
	a, err := m.t.ask(8*time.Second, func(a answer) {
		if a.Err == "" {
			shut(a.Fd)
		}
		m.t.later(func() { m.t.road.put(map[string]any{"t": "tidy", "held": m.held}) })
	}, "hold", shape())
	if err == nil {
		m.held, m.fd, m.front = true, a.Fd, front.New()
	}
	return err
}

func (m *machine) Open(file string) error {
	f, err := wgfile.Read([]byte(file))
	if err != nil {
		return err
	}
	m.Close()
	if err := m.Hold(true); err != nil {
		return err
	}
	fd, err := twin(m.fd)
	if err != nil {
		return err
	}
	return m.start(fd, f)
}

func (m *machine) start(fd int, f wgfile.File) error {
	t, err := m.made(fd)
	if err != nil {
		shut(fd)
		return err
	}
	bind := conn.NewStdNetBind()
	m.wire, err = wire.Open(m.front.Tunnel(t, f), bind, f, logger(), func() error { return m.outside(bind) })
	return err
}

// outside has Android send what the tunnel's own sockets send beside the tunnel.
func (m *machine) outside(bind conn.Bind) error {
	_, err := m.t.ask(5*time.Second, nil, "outside", map[string]any{"fds": sockets(bind)})
	return err
}

// moved is heard when the tablet has gone from one network to another.
func (m *machine) moved() {
	if m.wire != nil {
		_ = m.wire.Moved()
	}
}

func (m *machine) Close() {
	if m.wire != nil {
		m.wire.Close()
		m.wire = nil
	}
}

func (m *machine) Arrived() {}

func (m *machine) Pulse() (brain.Pulse, error) {
	if m.wire == nil {
		return brain.Pulse{}, errors.New("no tunnel")
	}
	p, err := m.wire.Pulse()
	if errors.Is(err, wire.ErrEnded) {
		m.wire = nil
	}
	return p, err
}

// seal is Android's own key store: the key is made there and never leaves it.
type seal struct{ t *Tablet }

func (s seal) do(what string, text []byte, name string) ([]byte, error) {
	var err error
	for i := range 3 {
		if i > 0 {
			time.Sleep(time.Duration(i) * 400 * time.Millisecond)
		}
		var a answer
		if a, err = s.t.ask(6*time.Second, nil, what, map[string]any{"data": text, "name": name}); err == nil {
			return a.Data, nil
		}
		if err.Error() == "never" { // it was sealed with a key that is gone
			return nil, err
		}
	}
	return nil, errors.Join(keep.ErrNotNow, err)
}

func (s seal) Seal(text []byte, name string) ([]byte, error)   { return s.do("seal", text, name) }
func (s seal) Open(sealed []byte, name string) ([]byte, error) { return s.do("unseal", sealed, name) }
