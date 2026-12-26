// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/brain"
	"iter/internal/keep"
	"iter/internal/wgfile"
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

// machine is the tablet, for the brain. Android keeps the tunnel's own network standing from the first Hold to the last: while nobody
// reads from it, whatever goes into it goes nowhere.
type machine struct {
	t    *Tablet
	net  network
	held bool
	dev  *device.Device
	bind conn.Bind
	made func(fd int) (tun.Device, error)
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

// the network that stands while there is no tunnel: an address kept for measuring instruments, and a name server that is not there, so
// that a question for a name goes nowhere either
var nowhere = []netip.Prefix{netip.MustParsePrefix("198.18.0.1/32")}
var nobody = []netip.Addr{netip.MustParseAddr("198.18.0.2")}

const smallest = 1280 // the size of a packet that passes everywhere

func shape(own []netip.Prefix, names []netip.Addr, mtu int) map[string]any {
	if mtu == 0 {
		mtu = smallest
	}
	var a, n []string
	for _, p := range own {
		a = append(a, p.String())
	}
	for _, x := range names {
		n = append(n, x.String())
	}
	return map[string]any{"addresses": a, "names": n, "routes": routes(own, names), "mtu": mtu}
}

func (m *machine) Hold(on bool) error {
	if on && m.held {
		return nil
	}
	if !on { // said even if nothing is held here: Android may still hold what was laid before this process began (Hand.java)
		m.held = false
		m.t.road.put(map[string]any{"t": "let"})
		return nil
	}
	_, err := m.t.ask(8*time.Second, func(answer) { m.t.later(func() { m.t.road.put(map[string]any{"t": "tidy", "held": m.held}) }) }, "hold", shape(nowhere, nobody, 0))
	m.held = err == nil
	return err
}

func (m *machine) Open(file string) error {
	f, err := wgfile.Read([]byte(file))
	if err != nil {
		return err
	}
	m.Close()
	a, err := m.t.ask(8*time.Second, func(a answer) {
		if a.Err == "" {
			shut(a.Fd)
		}
	}, "open", shape(f.Addresses, f.DNS, f.MTU))
	if err != nil {
		return err
	}
	m.held = true
	return m.start(a.Fd, f)
}

func hexKey(s string) string {
	b, _ := base64.StdEncoding.DecodeString(s)
	return hex.EncodeToString(b)
}

// peer is the other end, in the words of WireGuard's own library.
func peer(f wgfile.File) string {
	s := "public_key=" + hexKey(f.Server.Key) + "\n"
	if f.SharedKey != "" {
		s += "preshared_key=" + hexKey(f.SharedKey) + "\n"
	}
	at := f.Server.Host
	if strings.Contains(at, ":") {
		at = "[" + at + "]"
	}
	return s + "endpoint=" + at + ":" + strconv.Itoa(f.Server.Port) + "\npersistent_keepalive_interval=25\nallowed_ip=0.0.0.0/0\nallowed_ip=::/0\n"
}

func (m *machine) start(fd int, f wgfile.File) error {
	t, err := m.made(fd)
	if err != nil {
		shut(fd)
		return err
	}
	bind := conn.NewStdNetBind()
	dev := device.NewDevice(t, bind, logger())
	// its sockets are taken out of the tunnel before the other end is known: the first greeting must not go into the tunnel itself
	err = dev.IpcSet("private_key=" + hexKey(f.PrivateKey) + "\n")
	if err == nil {
		err = dev.Up()
	}
	if err == nil {
		err = m.outside(bind)
	}
	if err == nil {
		err = dev.IpcSet(peer(f))
	}
	if err != nil {
		dev.Close()
		return err
	}
	m.dev, m.bind = dev, bind
	return nil
}

// outside has Android send what the tunnel's own sockets send beside the tunnel.
func (m *machine) outside(bind conn.Bind) error {
	_, err := m.t.ask(5*time.Second, nil, "outside", map[string]any{"fds": sockets(bind)})
	return err
}

// moved is heard when the tablet has gone from one network to another: the sockets are made anew there, and the server is greeted.
func (m *machine) moved() {
	if m.dev == nil {
		return
	}
	if m.dev.BindUpdate() == nil && m.outside(m.bind) == nil {
		m.dev.SendKeepalivesToPeersWithCurrentKeypair()
	}
}

func (m *machine) Close() {
	if m.dev != nil {
		m.dev.Close()
		m.dev, m.bind = nil, nil
	}
}

func (m *machine) Arrived() {}

func (m *machine) Pulse() (brain.Pulse, error) {
	var p brain.Pulse
	if m.dev == nil {
		return p, errors.New("no tunnel")
	}
	select {
	case <-m.dev.Wait():
		m.dev, m.bind = nil, nil
		return p, errors.New("the tunnel has ended")
	default:
	}
	s, err := m.dev.IpcGet()
	if err != nil {
		return p, err
	}
	var sec, nano int64
	for _, l := range strings.Split(s, "\n") {
		k, v, _ := strings.Cut(l, "=")
		switch k {
		case "last_handshake_time_sec":
			sec, _ = strconv.ParseInt(v, 10, 64)
		case "last_handshake_time_nsec":
			nano, _ = strconv.ParseInt(v, 10, 64)
		case "rx_bytes":
			p.In, _ = strconv.ParseUint(v, 10, 64)
		case "tx_bytes":
			p.Out, _ = strconv.ParseUint(v, 10, 64)
		}
	}
	if sec != 0 || nano != 0 {
		p.Answered = time.Unix(sec, nano)
	}
	return p, nil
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
