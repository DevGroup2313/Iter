// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package machine does on Windows what the brain asks for: it starts and stops the tunnel's service, holds the internet, and looks at
// the network.
package machine

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/conf/dpapi"
	"golang.zx2c4.com/wireguard/windows/driver"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"iter/internal/brain"
	"iter/windows/internal/firewall"
	"iter/windows/internal/tunnel"
)

// The two services. The first is there from the moment the computer starts; the second runs only while a tunnel is open.
const (
	Service = "Iter"
	Tunnel  = "IterTunnel"
)

// Machine is this computer.
type Machine struct {
	hold    *firewall.Hold
	adapter *driver.Adapter
}

// Now is the time.
func (m *Machine) Now() time.Time { return time.Now() }

// way is a road to the whole internet that this computer has: a default route, or the two halves some VPNs use in its place.
type way struct {
	family winipcfg.AddressFamily
	half   bool
	vpn    bool
	cost   uint64
}

func ways() []way {
	var out []way
	for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
		table, err := winipcfg.GetIPForwardTable2(family)
		if err != nil {
			continue
		}
		for i := range table {
			r := &table[i]
			if r.DestinationPrefix.PrefixLength > 1 || r.Loopback {
				continue
			}
			row, err := r.InterfaceLUID.Interface()
			if err != nil || row.OperStatus != winipcfg.IfOperStatusUp || row.InterfaceGUID == tunnel.GUID || row.Type == winipcfg.IfTypeSoftwareLoopback {
				continue
			}
			w := way{family: family, half: r.DestinationPrefix.PrefixLength == 1, vpn: isVPN(row), cost: uint64(r.Metric)}
			if ip, err := r.InterfaceLUID.IPInterface(family); err == nil {
				w.cost += uint64(ip.Metric)
			}
			out = append(out, w)
		}
	}
	return out
}

// isVPN tells another VPN's network connection from a real one, by its kind or by its maker's words.
func isVPN(row *winipcfg.MibIfRow2) bool {
	switch row.Type {
	case winipcfg.IfTypePropVirtual, winipcfg.IfTypePPP, winipcfg.IfTypeTunnel:
		return true
	}
	d := strings.ToLower(row.Description())
	for _, w := range []string{"vpn", "wireguard", "wintun", "tap-windows", "openvpn", "zerotier"} {
		if strings.Contains(d, w) {
			return true
		}
	}
	return false
}

// Online says whether there is a way out besides Iter's own tunnel.
func (m *Machine) Online() bool {
	for _, w := range ways() {
		if !w.half {
			return true
		}
	}
	return false
}

// OnlyV6 says whether every way out is an IPv6 one.
func (m *Machine) OnlyV6() bool {
	six := false
	for _, w := range ways() {
		if w.half {
			continue
		}
		if w.family == windows.AF_INET {
			return false
		}
		six = true
	}
	return six
}

// OtherVPN says whether another VPN stands between this computer and its real connection.
func (m *Machine) OtherVPN() bool {
	real, vpn := false, false
	for _, w := range ways() {
		if w.vpn {
			vpn = true
		} else if !w.half {
			real = true
		}
	}
	return vpn && real
}

// Find looks up a server's name: by asking the network's own name server directly (which the block lets this program do), then, if
// that gives nothing, as every program does.
func (m *Machine) Find(host string) (string, error) {
	if m.hold != nil {
		if err := m.hold.Names(true); err != nil {
			return "", err
		}
		defer func() { _ = m.hold.Names(false) }()
	}
	var last error
	for _, r := range []*net.Resolver{{PreferGo: true}, net.DefaultResolver} {
		for _, kind := range []string{"ip4", "ip6"} {
			ctx, done := context.WithTimeout(context.Background(), 4*time.Second)
			a, err := r.LookupNetIP(ctx, kind, host)
			done()
			if err == nil && len(a) > 0 {
				return a[0].Unmap().String(), nil
			}
			last = err
		}
	}
	return "", fmt.Errorf("no address for the server: %w", last)
}

// Hold holds the internet, or lets it go.
func (m *Machine) Hold(on bool) error {
	if !on {
		if m.hold != nil {
			m.hold.Release()
			m.hold = nil
			freshNames()
		}
		return nil
	}
	if m.hold != nil {
		return nil
	}
	h, err := firewall.NewHold(Service, Tunnel)
	if err == nil {
		m.hold = h
	}
	return err
}

func open(name string, access uint32) (*mgr.Service, func(), error) {
	c, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, nil, err
	}
	h, err := windows.OpenService(c, windows.StringToUTF16Ptr(name), access)
	if err != nil {
		_ = windows.CloseServiceHandle(c)
		return nil, nil, err
	}
	return &mgr.Service{Name: name, Handle: h}, func() { _ = windows.CloseServiceHandle(h); _ = windows.CloseServiceHandle(c) }, nil
}

// server is the address of the company's server in a tunnel's file.
func server(file string) (netip.AddrPort, error) {
	_, rest, _ := strings.Cut(file, "\nEndpoint = ")
	at, _, _ := strings.Cut(rest, "\n")
	return netip.ParseAddrPort(at)
}

// Open starts the tunnel's service with a new file, once the one before has ended.
func (m *Machine) Open(file string) error {
	m.Close()
	at, err := server(file)
	if err != nil {
		return err
	}
	if m.hold != nil {
		if err := m.hold.Server(at); err != nil {
			return err
		}
	}
	s, done, err := open(Tunnel, windows.SERVICE_START|windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer done()
	return s.Start(tunnel.Words(file)...)
}

// Close ends the tunnel, and waits until it has.
func (m *Machine) Close() {
	m.leave()
	_ = Stop(Tunnel, 12*time.Second)
	m.ended()
}

// ended closes the way to the server, once there is no tunnel to use it.
func (m *Machine) ended() {
	if m.hold != nil {
		_ = m.hold.Server(netip.AddrPort{})
	}
}

// leave lets go of the tunnel's network connection.
func (m *Machine) leave() {
	if m.hold != nil {
		_ = m.hold.Through(0)
	}
	if m.adapter != nil {
		_ = m.adapter.Close()
		m.adapter = nil
	}
}

// Stop ends a service and waits until it has; one that will not end is made to.
func Stop(name string, patience time.Duration) error {
	s, done, err := open(name, windows.SERVICE_STOP|windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer done()
	told := false
	for end := time.Now().Add(patience); ; time.Sleep(40 * time.Millisecond) {
		st, err := s.Query()
		if err != nil || st.State == svc.Stopped {
			return err
		}
		if !told && st.Accepts&svc.AcceptStop != 0 {
			_, err := s.Control(svc.Stop)
			told = err == nil
		}
		if time.Now().After(end) {
			if p, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, st.ProcessId); err == nil {
				_ = windows.TerminateProcess(p, 1)
				_ = windows.CloseHandle(p)
			}
			end = time.Now().Add(3 * time.Second)
			if told && patience == 0 {
				return errors.New("the service does not end")
			}
			patience = 0
			told = true
		}
	}
}

// Running says whether the tunnel's service is at work.
func (m *Machine) Running() bool { at, _ := m.stands(); return at }

// stands says the same, and whether the service has done all it does at its start: addresses, routes, name servers.
func (m *Machine) stands() (at, ready bool) {
	s, done, err := open(Tunnel, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false, false
	}
	defer done()
	st, err := s.Query()
	if err != nil {
		return false, false
	}
	return st.State != svc.Stopped && st.State != svc.StopPending, st.State == svc.Running
}

// Pulse asks the tunnel how it is. The first time, it also lets traffic pass through it.
func (m *Machine) Pulse() (brain.Pulse, error) {
	at, ready := m.stands()
	if !at {
		m.leave()
		m.ended()
		return brain.Pulse{}, errors.New("the tunnel's service is not running")
	}
	if m.adapter == nil {
		a, err := driver.OpenAdapter(tunnel.Name)
		if err != nil {
			return brain.Pulse{}, nil // not there yet
		}
		m.adapter = a
		if m.hold != nil {
			if err := m.hold.Through(uint64(a.LUID())); err != nil {
				return brain.Pulse{}, err
			}
		}
	}
	c, err := m.adapter.Configuration()
	if err != nil {
		m.leave()
		return brain.Pulse{}, nil // it is going, or not yet there: the service will say
	}
	if c.PeerCount == 0 {
		return brain.Pulse{}, nil
	}
	p := c.FirstPeer()
	if at := p.Endpoint.AddrPort(); m.hold != nil && at.IsValid() { // the server may speak from another address than the one it was found at
		if err := m.hold.Server(at); err != nil {
			return brain.Pulse{}, err
		}
	}
	out := brain.Pulse{In: p.RxBytes, Out: p.TxBytes}
	if ready && p.LastHandshake != 0 { // the server may answer before Windows has the routes in place: that is not open yet
		t := windows.Filetime{LowDateTime: uint32(p.LastHandshake), HighDateTime: uint32(p.LastHandshake >> 32)}
		out.Answered = time.Unix(0, t.Nanoseconds())
	}
	return out, nil
}

var flushNames = windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache")

// freshNames makes Windows forget the addresses it found for sites: some sites answer differently in each country.
func freshNames() {
	if flushNames.Find() == nil {
		_, _, _ = flushNames.Call()
	}
}

// Arrived is called once a tunnel is open.
func (m *Machine) Arrived() { freshNames() }

// Seal closes and opens texts with Windows' own key store, in the name of the computer itself.
type Seal struct{}

// Seal closes a text.
func (Seal) Seal(text []byte, name string) ([]byte, error) { return dpapi.Encrypt(text, "Iter "+name) }

// Open opens it again.
func (Seal) Open(sealed []byte, name string) ([]byte, error) {
	return dpapi.Decrypt(sealed, "Iter "+name)
}

// Folder makes the folder Iter keeps its things in, closed to everyone but the computer itself and its administrators.
func Folder(dir string) error {
	sd, err := windows.SecurityDescriptorFromString("O:SYG:SYD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	err = windows.CreateDirectory(name, &windows.SecurityAttributes{Length: 24, SecurityDescriptor: sd})
	if err == nil {
		return nil
	}
	if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}
	if i, err := os.Lstat(dir); err != nil || !i.IsDir() {
		return errors.New("the place of Iter's folder is taken")
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, owner, nil, dacl, nil)
}

// Wake starts a service that is not running, if whoever asks may.
func Wake(name string) error {
	s, done, err := open(name, windows.SERVICE_START|windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer done()
	if st, err := s.Query(); err != nil || st.State != svc.Stopped {
		return err
	}
	return s.Start()
}
