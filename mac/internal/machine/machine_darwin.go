// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package machine is the Mac, for the brain: Iter's helper does it all itself, as the computer's administrator (the owner's word, 28 December
// 2026: "Build with Mac password"), without Apple's packet tunnel, which runs only in programs signed through the Apple Developer Program.
//
// One and the same network of Iter's stands on the Mac from the first Hold to the last, whatever country the tunnel leads to: a card of the
// kind macOS makes for tunnels (utun), with the front's one address and name servers (core/internal/front), and the two halves of the
// internet routed into it. While no tunnel reads from it, whatever goes into it goes nowhere. Each tunnel reads from a twin of the card,
// and closing the tunnel closes only its twin.
package machine

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/brain"
	"iter/internal/front"
	"iter/internal/wgfile"
	"iter/internal/wire"
	"iter/mac/internal/block"
	"iter/mac/internal/road"
)

// Machine is the Mac.
type Machine struct {
	Dir string         // Iter's own folder, which only the administrator reads
	Log *device.Logger // what the tunnel says, when a trial asks for it

	held  bool
	base  tun.Device // the card, held open while the block stands; nothing reads from it
	card  string
	front *front.Front
	wire  *wire.Wire
	k     kept
}

// kept is what an Iter that ends without warning leaves for the next: what it took away, and what it put.
type kept struct {
	Held  bool     `json:"held"`
	Token string   `json:"token"`
	Card4 string   `json:"card4,omitempty"`
	Gate4 string   `json:"gate4,omitempty"`
	Card6 string   `json:"card6,omitempty"`
	Gate6 string   `json:"gate6,omitempty"`
	Ends  []string `json:"ends,omitempty"`
}

func (m *Machine) keptPath() string { return filepath.Join(m.Dir, "held.json") }

func (m *Machine) read() kept {
	var k kept
	if b, err := os.ReadFile(m.keptPath()); err == nil {
		_ = json.Unmarshal(b, &k)
	}
	return k
}

func (m *Machine) write() error {
	b, _ := json.Marshal(m.k)
	tmp := m.keptPath() + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.keptPath())
}

// Running says whether an earlier Iter held the Mac when it ended: the brain then takes it over (Adopt).
func (m *Machine) Running() bool { return m.read().Held }

// Now is the time on the wall.
func (m *Machine) Now() time.Time { return time.Now().Round(0) }

// ways are the ways out of the Mac now, or, while the block stands, the ones it took away.
func (m *Machine) ways() (road.Way, road.Way) {
	if m.held {
		return way(m.k.Card4, m.k.Gate4), way(m.k.Card6, m.k.Gate6)
	}
	all := road.Ways(m.card)
	return road.Real(all, false), road.Real(all, true)
}

func way(card, gate string) road.Way {
	c, err := net.InterfaceByName(card)
	if err != nil || c.Flags&net.FlagUp == 0 {
		return road.Way{}
	}
	g, _ := netip.ParseAddr(gate)
	return road.Way{Card: c.Index, Name: c.Name, Gate: g}
}

// addressed says whether a card has an address of the kind, other than one of its own link.
func addressed(name string, six bool) bool {
	c, err := net.InterfaceByName(name)
	if err != nil {
		return false
	}
	as, _ := c.Addrs()
	for _, a := range as {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			if x := p.Addr(); x.Is6() == six && !x.IsLinkLocalUnicast() && !x.IsLoopback() {
				return true
			}
		}
	}
	return false
}

// Online says whether there is a way out besides the tunnel.
func (m *Machine) Online() bool {
	w4, w6 := m.ways()
	return (w4.Card != 0 && addressed(w4.Name, false)) || (w6.Card != 0 && addressed(w6.Name, true))
}

// OnlyV6 says whether that way is an IPv6 one only.
func (m *Machine) OnlyV6() bool {
	w4, w6 := m.ways()
	return !(w4.Card != 0 && addressed(w4.Name, false)) && w6.Card != 0 && addressed(w6.Name, true)
}

// OtherVPN says whether another VPN has taken the way out: a tunnel's card that is not Iter's carries the whole internet, or both halves.
func (m *Machine) OtherVPN() bool {
	for _, w := range road.Ways(m.card) {
		if w.VPN {
			return true
		}
	}
	return false
}

// Find is the address of a server known by name, asked of the Mac's own resolver (before the block stands, or of a name it remembers).
func (m *Machine) Find(host string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	as, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return "", err
	}
	six := m.OnlyV6()
	var other string
	for _, a := range as {
		a = a.Unmap()
		if a.Zone() != "" {
			continue
		}
		if a.Is4() != six {
			return a.String(), nil
		}
		if other == "" {
			other = a.String()
		}
	}
	if other == "" {
		return "", errors.New("no address for the server")
	}
	return other, nil
}

// do runs one of the Mac's own tools.
func do(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return errors.New(name + " " + strings.Join(args, " ") + ": " + strings.TrimSpace(string(out)))
	}
	return nil
}

// Hold holds everything that would leave outside the tunnel, or lets it go.
func (m *Machine) Hold(on bool) error {
	if !on {
		return m.let()
	}
	if m.held {
		return nil
	}
	err := m.hold()
	if err != nil {
		_ = m.let()
	}
	return err
}

func (m *Machine) hold() error {
	was := m.read()
	all := road.Ways("")
	w4, w6 := road.Real(all, false), road.Real(all, true)
	m.k = kept{Held: true, Ends: was.Ends}
	if w4.Card != 0 {
		m.k.Card4, m.k.Gate4 = w4.Name, gate(w4)
	} else {
		m.k.Card4, m.k.Gate4 = was.Card4, was.Gate4 // an earlier Iter took it away
	}
	if w6.Card != 0 {
		m.k.Card6, m.k.Gate6 = w6.Name, gate(w6)
	} else {
		m.k.Card6, m.k.Gate6 = was.Card6, was.Gate6
	}
	// the card, its address and its routes: from here on, what would go out goes into it
	t, err := tun.CreateTUN("utun", front.MTU)
	if err != nil {
		return err
	}
	m.base, m.front = t, front.New()
	if m.card, err = t.Name(); err != nil {
		return err
	}
	var own4, own6 string
	for _, p := range front.Own {
		if p.Addr().Is4() {
			own4 = p.Addr().String()
		} else {
			own6 = p.Addr().String()
		}
	}
	steps := [][]string{
		{"/sbin/ifconfig", m.card, "inet", own4, own4, "netmask", "255.255.255.255", "mtu", "1280", "up"},
		{"/sbin/ifconfig", m.card, "inet6", own6, "prefixlen", "128", "alias"},
		{"/sbin/route", "-q", "-n", "add", "-inet", "0.0.0.0/1", "-interface", m.card},
		{"/sbin/route", "-q", "-n", "add", "-inet", "128.0.0.0/1", "-interface", m.card},
		{"/sbin/route", "-q", "-n", "add", "-inet6", "::/1", "-interface", m.card},
		{"/sbin/route", "-q", "-n", "add", "-inet6", "8000::/1", "-interface", m.card},
	}
	for _, s := range steps {
		if err := do(s[0], s[1:]...); err != nil {
			return err
		}
	}
	// the rules, with a token of Iter's own; a token an earlier Iter left is given back
	if m.k.Token, err = block.Up(m.card); err != nil {
		return err
	}
	if was.Token != "" && was.Token != m.k.Token {
		_ = do("/sbin/pfctl", "-X", was.Token)
	}
	if err := block.Ends(m.endAddrs()); err != nil {
		return err
	}
	m.held = true
	if err := m.write(); err != nil {
		return err
	}
	// the road to the router away, for as long as the block stands; the servers keep roads of their own
	m.forget()
	m.reset()
	for _, e := range m.k.Ends {
		m.endRoute(e)
	}
	return block.Names(front.Names)
}

// reset takes the Mac's own card down and up once, as Iter takes hold, so that every connection opened before ends. The trials of
// 28 December found two of Apple's connections, open before the hold, sending outside the tunnel 3 s, 16 s and 23 s after it: they
// have a quicker way out than the packet filter and the routes can stop, and the card going down ends them. On Wi-Fi the Mac joins its
// network again by itself, in a few seconds. The road to the router that the Mac lays again as the card comes back is taken away.
func (m *Machine) reset() {
	card := m.k.Card4
	if card == "" {
		card = m.k.Card6
	}
	if card == "" {
		return
	}
	began := time.Now()
	e1 := do("/sbin/ifconfig", card, "down")
	time.Sleep(time.Second)
	e2 := do("/sbin/ifconfig", card, "up")
	back := false
	for i := 0; i < 30; i++ { // up to 15 s for the card's address to come back
		time.Sleep(500 * time.Millisecond)
		if ifc, err := net.InterfaceByName(card); err == nil {
			if as, err := ifc.Addrs(); err == nil {
				for _, a := range as {
					if p, ok := a.(*net.IPNet); ok && p.IP.To4() != nil && !p.IP.IsLinkLocalUnicast() {
						back = true
					}
				}
			}
		}
		if back {
			break
		}
	}
	m.forget()
	log.Printf("reset: %s down %v, up %v; its address back %v after %v", card, e1, e2, back, time.Since(began).Round(100*time.Millisecond))
}

func gate(w road.Way) string {
	if !w.Gate.IsValid() {
		return ""
	}
	return w.Gate.String()
}

// forget takes away the Mac's default routes, the ones bound to the card as well, and the routers' entries among its neighbours.
func (m *Machine) forget() {
	if m.k.Card4 != "" {
		e1 := do("/sbin/route", "-q", "-n", "delete", "-inet", "default")
		e2 := do("/sbin/route", "-q", "-n", "delete", "-inet", "-ifscope", m.k.Card4, "default")
		var e3 error
		if m.k.Gate4 != "" {
			e3 = do("/usr/sbin/arp", "-d", m.k.Gate4)
		}
		log.Printf("forget: default %v; bound to %s %v; router %v; %d cached roads through the router", e1, m.k.Card4, e2, e3, cached("inet", m.k.Card4))
	}
	if m.k.Card6 != "" {
		_ = do("/sbin/route", "-q", "-n", "delete", "-inet6", "default")
		_ = do("/sbin/route", "-q", "-n", "delete", "-inet6", "-ifscope", m.k.Card6, "default")
		if m.k.Gate6 != "" {
			_ = do("/usr/sbin/ndp", "-d", scoped(m.k.Gate6, m.k.Card6))
		}
		log.Printf("forget: IPv6 on %s; %d cached roads through the router", m.k.Card6, cached("inet6", m.k.Card6))
	}
}

// cached takes away the roads the Mac made for itself, through the router, to each place a connection had reached (macOS keeps one
// for each, marked W, "was cloned"). A road to one place is narrower than the tunnel's two halves of the internet, so it was taken
// before them: in a trial of 28 December two of Apple's connections, open before Iter took hold, went on by such roads 3 s and 23 s
// after. The roads to the home network's own devices are kept.
func cached(family, card string) int {
	out, err := exec.Command("/usr/sbin/netstat", "-rn", "-f", family).Output()
	if err != nil {
		return 0
	}
	n := 0
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[3] != card || !strings.Contains(f[2], "W") || !strings.Contains(f[2], "G") {
			continue
		}
		dest := f[0]
		if strings.HasPrefix(dest, "fe80:") || dest == "default" {
			continue
		}
		args := []string{"-q", "-n", "delete", "-" + family}
		if strings.Contains(f[2], "H") {
			args = append(args, "-host", dest)
		} else {
			args = append(args, "-net", dest)
		}
		if strings.Contains(f[2], "I") {
			args = append(args, "-ifscope", card)
		}
		if do("/sbin/route", args...) == nil {
			n++
		}
	}
	return n
}

// scoped is an IPv6 address of a link, with its card.
func scoped(a, card string) string {
	if x, err := netip.ParseAddr(a); err == nil && x.IsLinkLocalUnicast() && x.Zone() == "" {
		return a + "%" + card
	}
	return a
}

func (m *Machine) endAddrs() []netip.Addr {
	var out []netip.Addr
	for _, e := range m.k.Ends {
		if a, err := netip.ParseAddr(e); err == nil {
			out = append(out, a)
		}
	}
	return out
}

// endRoute is a server's own road to the router, so that the tunnel's sealed packets go beside the tunnel, not into it.
func (m *Machine) endRoute(server string) {
	a, err := netip.ParseAddr(server)
	if err != nil || a.IsLoopback() || local(a) {
		return
	}
	if a.Is4() && m.k.Gate4 != "" {
		_ = do("/sbin/route", "-q", "-n", "delete", "-inet", "-host", a.String())
		_ = do("/sbin/route", "-q", "-n", "add", "-inet", "-host", a.String(), m.k.Gate4)
	} else if a.Is6() && m.k.Gate6 != "" {
		_ = do("/sbin/route", "-q", "-n", "delete", "-inet6", "-host", a.String())
		_ = do("/sbin/route", "-q", "-n", "add", "-inet6", "-host", a.String(), scoped(m.k.Gate6, m.k.Card6))
	}
}

// local says whether an address is the Mac's own, or on a network it is on, where no road to the router is needed.
func local(a netip.Addr) bool {
	cs, _ := net.Interfaces()
	for _, c := range cs {
		as, _ := c.Addrs()
		for _, x := range as {
			if p, err := netip.ParsePrefix(x.String()); err == nil && p.Masked().Contains(a) && !strings.HasPrefix(c.Name, "utun") {
				return true
			}
		}
	}
	return false
}

// let gives the Mac back what the block took away. It is said even if nothing is held here: an earlier Iter may have left a block.
func (m *Machine) let() error {
	m.Close()
	k := m.k
	if !m.held {
		k = m.read()
	}
	var errs []error
	if k.Card4 != "" && k.Gate4 != "" {
		_ = do("/sbin/route", "-q", "-n", "add", "-inet", "default", k.Gate4)
	}
	if k.Card6 != "" && k.Gate6 != "" {
		_ = do("/sbin/route", "-q", "-n", "add", "-inet6", "default", scoped(k.Gate6, k.Card6))
	}
	for _, e := range k.Ends {
		if a, err := netip.ParseAddr(e); err == nil && !a.IsLoopback() {
			kind := "-inet"
			if a.Is6() {
				kind = "-inet6"
			}
			_ = do("/sbin/route", "-q", "-n", "delete", kind, "-host", a.String())
		}
	}
	if err := block.Down(k.Token, m.k.Token); err != nil {
		errs = append(errs, err)
	}
	if err := block.Unnamed(); err != nil {
		errs = append(errs, err)
	}
	if m.base != nil {
		_ = m.base.Close() // the card goes, and its routes with it
		m.base = nil
	}
	m.held, m.card, m.front, m.k = false, "", nil, kept{}
	if err := os.Remove(m.keptPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Open starts a tunnel in the place of the one there was.
func (m *Machine) Open(file string) error {
	f, err := wgfile.Read([]byte(file))
	if err != nil {
		return err
	}
	m.Close()
	if err := m.Hold(true); err != nil {
		return err
	}
	if a, err := netip.ParseAddr(f.Server.Host); err == nil {
		s := a.Unmap().String()
		known := false
		for _, e := range m.k.Ends {
			known = known || e == s
		}
		if !known {
			m.k.Ends = append(m.k.Ends, s)
			if err := m.write(); err != nil {
				return err
			}
			if err := block.Ends(m.endAddrs()); err != nil {
				return err
			}
		}
		m.endRoute(s)
	}
	fd, err := unix.Dup(int(m.base.File().Fd()))
	if err != nil {
		return err
	}
	t, err := tun.CreateTUNFromFile(os.NewFile(uintptr(fd), m.card), front.MTU)
	if err != nil {
		unix.Close(fd)
		return err
	}
	m.wire, err = wire.Open(m.front.Tunnel(t, f), conn.NewStdNetBind(), f, m.logger(), func() error { return nil })
	return err
}

func (m *Machine) logger() *device.Logger {
	if m.Log != nil {
		return m.Log
	}
	return device.NewLogger(device.LogLevelSilent, "")
}

// Close ends the tunnel; the block, if any, stays.
func (m *Machine) Close() {
	if m.wire != nil {
		m.wire.Close()
		m.wire = nil
	}
}

// Arrived: the tunnel is open, and the names found before it are forgotten.
func (m *Machine) Arrived() { _ = block.Forget() }

// Pulse is what the tunnel says of itself.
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

// Keep is called whenever the Mac's roads change. While the block stands, a default route the Mac has laid again (a new network, or the
// same one asked anew) is taken away at once, and the servers' roads follow the new router. It says whether the way out has moved.
func (m *Machine) Keep() bool {
	if !m.held {
		return false
	}
	all := road.Ways(m.card)
	w4, w6 := road.Real(all, false), road.Real(all, true)
	if w4.Card == 0 && w6.Card == 0 {
		return false
	}
	log.Printf("keep: the Mac laid a default route again (%s %s, %s %s): taken away", w4.Name, gate(w4), w6.Name, gate(w6))
	moved := false
	if w4.Card != 0 {
		moved = moved || w4.Name != m.k.Card4 || gate(w4) != m.k.Gate4
		m.k.Card4, m.k.Gate4 = w4.Name, gate(w4)
	}
	if w6.Card != 0 {
		moved = moved || w6.Name != m.k.Card6 || gate(w6) != m.k.Gate6
		m.k.Card6, m.k.Gate6 = w6.Name, gate(w6)
	}
	_ = m.write()
	m.forget()
	for _, e := range m.k.Ends {
		m.endRoute(e)
	}
	if moved && m.wire != nil {
		_ = m.wire.Moved()
	}
	return moved
}

// Networks is the network the Mac is on, beside the tunnel.
func (m *Machine) Networks() brain.Net {
	w4, w6 := m.ways()
	w := w4
	if w.Card == 0 {
		w = w6
	}
	if w.Card == 0 {
		return brain.Net{}
	}
	n := brain.Net{ID: w.Name, Internet: m.Online()}
	if w.Gate.IsValid() {
		if hw := road.Neighbour(w.Card, w.Gate); hw != "" {
			n.ID = hw
		}
	}
	if road.Wifi(w.Name) {
		n.Wifi = true
		n.Name = wifiName(w.Name)
		if n.Name != "" {
			n.ID = "wifi:" + n.Name
		}
	}
	return n
}

// wifiName is the name of the Wi-Fi network a card is on, as the Mac's own tool tells it to its administrator.
func wifiName(card string) string {
	out, err := exec.Command("/usr/sbin/ipconfig", "getsummary", card).Output()
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(out), "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(l), "SSID : "); ok {
			if name = strings.TrimSpace(name); name != "" && name != "<redacted>" {
				return name
			}
		}
	}
	return ""
}

// Watch calls changed whenever the Mac's roads or cards change, as the Mac tells it.
func Watch(changed func()) error {
	s, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		return err
	}
	go func() {
		b := make([]byte, 2048)
		for {
			n, err := unix.Read(s, b)
			if err != nil {
				if errors.Is(err, unix.EINTR) {
					continue
				}
				return
			}
			if n >= 4 {
				switch b[3] { // the kind of message
				case unix.RTM_ADD, unix.RTM_DELETE, unix.RTM_CHANGE, unix.RTM_IFINFO, unix.RTM_NEWADDR, unix.RTM_DELADDR:
					changed()
				}
			}
		}
	}()
	return nil
}

// Folder makes Iter's own folder, which only the administrator reads.
func Folder(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(dir, 0o700)
}
