//go:build linux && !android

// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"

	"iter/internal/relays"
	"iter/internal/world"
)

// robot is Android's half, for the tests: it does what fire/src does, and its tunnel is a real one, of this computer.
type robot struct {
	test *testing.T
	tab  *Tablet
	mu   sync.Mutex
	did  []string // hold, let, open, outside, in order
	seen []map[string]any
	keys bool // the key store answers
	hold bool // an answer to "hold" is given
	real bool
	last int
}

func (r *robot) say(x any) {
	b, err := json.Marshal(x)
	if err != nil {
		r.test.Error(err)
	}
	r.tab.Give(b)
}

func (r *robot) page(m map[string]any) { r.say(map[string]any{"t": "page", "m": m}) }

func (r *robot) work() {
	for {
		var m struct {
			T         string
			N         int
			M         map[string]any
			Data      []byte
			Name      string
			Host      string
			Addresses []string
			Names     []string
			Routes    []string
			Mtu       int
			State     string
			Waits     bool
		}
		if err := json.Unmarshal(r.tab.Take(), &m); err != nil {
			r.test.Error(err)
			return
		}
		a := map[string]any{"t": "answer", "n": m.N}
		r.mu.Lock()
		switch m.T {
		case "page":
			r.seen = append(r.seen, m.M)
		case "state":
			r.did = append(r.did, "state "+m.State)
			if m.Waits {
				r.did = append(r.did, "waits")
			}
		case "find":
			r.did = append(r.did, "find "+m.Host)
			a["list"] = []string{"::1", "127.0.0.1"}
		case "hold":
			r.did = append(r.did, "hold")
			if !r.hold {
				a = nil
			}
		case "open":
			r.did = append(r.did, "open")
			fd, err := interfaceOf(m.Addresses[0], m.Mtu)
			if err != nil {
				a["err"] = err.Error()
			}
			a["fd"], r.last = fd, fd
		case "let", "outside", "tidy":
			r.did = append(r.did, m.T)
		case "seal", "unseal":
			if !r.keys {
				a["err"] = "not now"
				break
			}
			out := make([]byte, len(m.Data))
			for i, b := range m.Data {
				out[i] = ^b
			}
			a["data"] = out
		default:
			r.test.Errorf("Android does not know %q", m.T)
		}
		r.mu.Unlock()
		if m.N > 0 && a != nil {
			r.say(a)
		}
	}
}

// interfaceOf opens a network interface of this computer, as Android's VPN service does of the tablet.
func interfaceOf(address string, mtu int) (int, error) {
	p, err := netip.ParsePrefix(address)
	if err != nil {
		return -1, err
	}
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	const name = "itertest"
	r, _ := unix.NewIfreq(name)
	r.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI)
	if err = unix.IoctlIfreq(fd, unix.TUNSETIFF, r); err != nil {
		_ = unix.Close(fd)
		return -1, err
	}
	s, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	defer unix.Close(s)
	for _, x := range []struct {
		what uint
		ip   netip.Addr
	}{{unix.SIOCSIFADDR, p.Addr()}, {unix.SIOCSIFNETMASK, netip.MustParseAddr("255.255.255.0")}} {
		var q struct {
			name [16]byte
			a    unix.RawSockaddrInet4
			_    [8]byte
		}
		copy(q.name[:], name)
		q.a.Family, q.a.Addr = unix.AF_INET, x.ip.As4()
		if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(s), uintptr(x.what), uintptr(unsafe.Pointer(&q))); e != 0 {
			return -1, e
		}
	}
	r, _ = unix.NewIfreq(name)
	r.SetUint32(uint32(mtu))
	if err = unix.IoctlIfreq(s, unix.SIOCSIFMTU, r); err != nil {
		return -1, err
	}
	r, _ = unix.NewIfreq(name)
	r.SetUint16(unix.IFF_UP | unix.IFF_RUNNING)
	return fd, unix.IoctlIfreq(s, unix.SIOCSIFFLAGS, r)
}

func (r *robot) until(what string, patience time.Duration, ok func(m map[string]any) bool) map[string]any {
	r.test.Helper()
	for end := time.Now().Add(patience); ; time.Sleep(20 * time.Millisecond) {
		r.mu.Lock()
		for i, m := range r.seen {
			if ok(m) {
				r.seen = r.seen[i+1:]
				r.mu.Unlock()
				return m
			}
		}
		r.mu.Unlock()
		if time.Now().After(end) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.test.Fatalf("%s: not in %v (the page heard %v; Android was asked %v)", what, patience, r.seen, r.did)
		}
	}
}

func (r *robot) state(s, country, err string) map[string]any {
	r.test.Helper()
	return r.until("the state "+s+" "+country+" "+err, 12*time.Second, func(m map[string]any) bool {
		e, _ := m["err"].(string)
		return m["t"] == "state" && m["state"] == s && m["country"] == country && e == err
	})
}

func (r *robot) was() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	d := r.did
	r.did = nil
	return d
}

func pair(t *testing.T) (secret, public []byte) {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k.Bytes(), k.PublicKey().Bytes()
}

type server struct {
	port         int
	file, secret string
}

var once sync.Once
var servers []server

// two made-up servers, once for all tests (they live as long as the tests do)
func made(t *testing.T) []server {
	once.Do(func() {
		var args []string
		for i := range 2 {
			l, err := net.ListenPacket("udp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := l.LocalAddr().(*net.UDPAddr).Port
			_ = l.Close()
			his, hisPublic := pair(t)
			mine, minePublic := pair(t)
			args = append(args, fmt.Sprint(port), hex.EncodeToString(his), hex.EncodeToString(minePublic))
			s64 := base64.StdEncoding.EncodeToString
			servers = append(servers, server{port, fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = 10.77.%d.2/32\nDNS = 10.77.%d.1\n[Peer]\nPublicKey = %s\nAllowedIPs = 0.0.0.0/0\nEndpoint = vpn.example:%d\n",
				s64(mine), i, i, s64(hisPublic), port), s64(mine)})
		}
		go world.Run(args)
		time.Sleep(300 * time.Millisecond)
	})
	return servers
}

func begin(t *testing.T, dir string) *robot {
	r := &robot{test: t, keys: true, hold: true}
	r.tab = start(dir, func() (relays.List, error) { return relays.List{}, os.ErrNotExist })
	go r.work()
	r.say(map[string]any{"t": "net", "id": "w1", "name": "Home", "wifi": true, "internet": true, "online": true})
	r.say(map[string]any{"t": "here"})
	return r
}

// asks a word of the made-up server through the tunnel, and gives its answer
func through(t *testing.T, to string) string {
	t.Helper()
	c, err := net.Dial("udp", to+":7")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	b := make([]byte, 200)
	for range 5 {
		_, _ = c.Write([]byte("who am I"))
		_ = c.SetReadDeadline(time.Now().Add(700 * time.Millisecond))
		if n, err := c.Read(b); err == nil {
			return string(b[:n])
		}
	}
	return ""
}

func needsRoot(t *testing.T) {
	t.Helper()
	fd, err := interfaceOf("10.77.9.2/32", 1280)
	if err != nil {
		t.Skip("this computer does not let the test open a tunnel: ", err)
	}
	_ = unix.Close(fd)
}

func TestALifeOnATablet(t *testing.T) {
	needsRoot(t)
	s := made(t)
	dir := t.TempDir()
	r := begin(t, dir)
	r.page(map[string]any{"t": "hello", "build": 1})
	d := r.until("the device", time.Second, func(m map[string]any) bool { return m["t"] == "device" })
	if can := d["can"].(map[string]any); d["platform"] != "fire" || can["tray"] != true || can["dot"] != false || d["tray"] != true {
		t.Fatal("not this device: ", d)
	}
	w := r.until("the network", time.Second, func(m map[string]any) bool { return m["t"] == "wifi" && m["name"] != "" })
	if w["name"] != "Home" {
		t.Fatal("not this network: ", w)
	}
	if w["ask"] != false || w["always"] != "" {
		t.Fatal("a name that is known is asked for: ", w)
	}
	r.state("off", "", "")
	r.say(map[string]any{"t": "net", "id": "w1", "wifi": true, "internet": true, "online": true, "ask": true, "always": "Allow all the time"})
	w = r.until("the network whose name Android does not tell", time.Second, func(m map[string]any) bool { return m["t"] == "wifi" })
	if w["name"] != "" || w["ask"] != true || w["always"] != "Allow all the time" {
		t.Fatal("the page does not know what to ask for: ", w)
	}
	r.say(map[string]any{"t": "net", "id": "w1", "name": "Home", "wifi": true, "internet": true, "online": true})

	r.page(map[string]any{"t": "connect", "company": "own", "country": "FR"})
	r.state("off", "", "err.nofile")
	for i, c := range []string{"FR", "DE"} {
		r.page(map[string]any{"t": "load", "company": "own", "country": c, "text": base64.StdEncoding.EncodeToString([]byte(s[i].file))})
		r.until("loaded", 2*time.Second, func(m map[string]any) bool { return m["t"] == "said" && m["what"] == "loaded" })
	}
	_ = filepath.Walk(dir, func(p string, i os.FileInfo, _ error) error {
		if !i.IsDir() {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), s[0].secret) || strings.Contains(string(b), "vpn.example") {
				t.Error("the file lies open on the disk: ", p)
			}
		}
		return nil
	})

	r.was()
	at := time.Now()
	r.page(map[string]any{"t": "connect", "company": "own", "country": "FR"})
	r.state("opening", "FR", "")
	r.state("on", "FR", "")
	t.Log("open in ", time.Since(at).Round(time.Millisecond))
	want := []string{"state opening", "find vpn.example", "hold", "open", "outside", "state on"}
	if got := r.was(); !slices.Equal(got, want) {
		t.Fatalf("Android was asked %v, not %v", got, want)
	}
	if got := through(t, "10.77.0.9"); got != fmt.Sprintf("server %d heard 10.77.0.2", s[0].port) {
		t.Fatalf("through the tunnel: %q", got)
	}

	r.say(map[string]any{"t": "again"}) // heard while the tunnel is open, it changes nothing
	time.Sleep(300 * time.Millisecond)
	if got := r.was(); len(got) != 0 {
		t.Fatalf("an open tunnel was touched: %v", got)
	}

	r.page(map[string]any{"t": "connect", "company": "own", "country": "DE"})
	r.state("on", "DE", "")
	if got := r.was(); slices.Contains(got, "let") {
		t.Fatalf("the internet was let through on the way to another country: %v", got)
	}
	if got := through(t, "10.77.1.9"); got != fmt.Sprintf("server %d heard 10.77.1.2", s[1].port) {
		t.Fatalf("in the other country: %q", got)
	}

	r.say(map[string]any{"t": "net", "id": "w2", "name": "Station", "wifi": true, "internet": true, "online": true})
	for end := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		r.mu.Lock()
		again := slices.Contains(r.did, "outside")
		r.mu.Unlock()
		if again {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the sockets were not made anew on the other network")
		}
	}
	if got := through(t, "10.77.1.9"); got == "" {
		t.Fatal("nothing goes through on the other network")
	}

	// Android ends the app: another copy of it takes the tunnel up again, and holds everything until it is there
	r.was()
	r2 := begin(t, dir)
	at = time.Now()
	r2.say(map[string]any{"t": "again"})
	r2.state("lost", "DE", "")
	if got := r2.was(); !slices.Contains(got, "hold") {
		t.Fatalf("not held: %v", got)
	}
	r.say(map[string]any{"t": "taken"}) // the first one is gone
	r.state("off", "", "")
	r2.state("on", "DE", "")
	t.Log("taken up again in ", time.Since(at).Round(time.Millisecond))
	if got := through(t, "10.77.1.9"); got == "" {
		t.Fatal("nothing goes through after it was taken up again")
	}

	r2.was()
	r2.say(map[string]any{"t": "off"}) // the seal's own key
	r2.state("closing", "DE", "")
	r2.state("off", "", "")
	if got := r2.was(); !slices.Contains(got, "let") || got[len(got)-1] != "state off" {
		t.Fatalf("not let go: %v", got)
	}
	if got := through(t, "10.77.1.9"); got != "" {
		t.Fatalf("the tunnel is still open: %q", got)
	}

	r2.say(map[string]any{"t": "always"})
	r2.state("on", "DE", "")
	r2.say(map[string]any{"t": "taken"}) // another VPN has taken its place
	r2.state("off", "", "")
	r2.say(map[string]any{"t": "refused"})
	r2.state("off", "", "err.device")
}

// On other people's Wi-Fi Iter connects by itself: it waits there until Android has reached the internet (a page that asks for a room
// number comes first), and Android must know that it waits, or it would end the service.
func TestOtherPeoplesWifi(t *testing.T) {
	needsRoot(t)
	s := made(t)
	dir := t.TempDir()
	r := begin(t, dir)
	r.page(map[string]any{"t": "load", "company": "own", "country": "FR", "text": base64.StdEncoding.EncodeToString([]byte(s[0].file))})
	r.page(map[string]any{"t": "connect", "company": "own", "country": "FR"})
	r.state("on", "FR", "")
	r.page(map[string]any{"t": "off"})
	r.state("off", "", "")
	r.page(map[string]any{"t": "wifi-add"})
	r.until("the network is marked", time.Second, func(m map[string]any) bool { return m["t"] == "wifi" && fmt.Sprint(m["own"]) == "[Home]" })
	r.page(map[string]any{"t": "when", "when": "wifi"})
	r.say(map[string]any{"t": "net", "id": "w2", "name": "Home", "wifi": true, "internet": true, "online": true})
	time.Sleep(300 * time.Millisecond)
	r.was()
	r.say(map[string]any{"t": "net", "id": "w3", "name": "Hotel", "wifi": true, "online": true})
	for end := time.Now().Add(2 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if got := r.was(); slices.Contains(got, "waits") {
			break
		} else if slices.Contains(got, "hold") || time.Now().After(end) {
			t.Fatalf("it does not wait for the internet: %v", got)
		}
	}
	r.say(map[string]any{"t": "net", "id": "w3", "name": "Hotel", "wifi": true, "internet": true, "online": true})
	r.state("on", "FR", "")
	if got := r.was(); slices.Contains(got, "waits") && got[len(got)-1] == "waits" {
		t.Fatalf("it is still said to wait: %v", got)
	}
	r.say(map[string]any{"t": "taken"})
	r.state("off", "", "")
}

func TestTheSealAndItsWords(t *testing.T) {
	dir := t.TempDir()
	r := begin(t, dir)
	r.page(map[string]any{"t": "page", "lang": "fr", "look": "night", "country": "FR", "company": "own"})
	r.page(map[string]any{"t": "show", "what": "tray", "on": false})
	r.page(map[string]any{"t": "hello"})
	r.until("the device", time.Second, func(m map[string]any) bool { return m["t"] == "device" && m["tray"] == false })
	again := start(dir, relays.Read)
	if m := string(again.Take()); !strings.Contains(m, "Iter est désactivé") || !strings.Contains(m, `"seal":false`) {
		t.Fatal("not remembered: ", m)
	}
}

// Android ended the app while its tunnel was open, and its file was kept only in memory: there is nothing to take up again, and what the
// second process still holds (Hand.java) is let go.
func TestNothingToTakeUp(t *testing.T) {
	r := begin(t, t.TempDir())
	time.Sleep(100 * time.Millisecond)
	r.was()
	r.say(map[string]any{"t": "again"})
	time.Sleep(200 * time.Millisecond)
	if got := r.was(); !slices.Contains(got, "let") || slices.Contains(got, "hold") {
		t.Fatalf("Android was asked %v", got)
	}
}

func TestAndroidThatIsSlow(t *testing.T) {
	r := begin(t, t.TempDir())
	got := make(chan string, 2)
	_, err := r.tab.ask(50*time.Millisecond, func(a answer) { got <- "late" }, "tidy", nil)
	if err == nil {
		got <- "at once"
	}
	select {
	case s := <-got:
		if s != "late" && s != "at once" {
			t.Fatal(s)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a late answer is lost")
	}
}

func TestRoutes(t *testing.T) {
	p := func(s ...string) []netip.Prefix {
		var out []netip.Prefix
		for _, x := range s {
			out = append(out, netip.MustParsePrefix(x))
		}
		return out
	}
	names := []netip.Addr{netip.MustParseAddr("10.2.0.1"), netip.MustParseAddr("fd00::1")}
	in := func(list []string, a string) bool {
		for _, r := range list {
			if netip.MustParsePrefix(r).Contains(netip.MustParseAddr(a)) {
				return true
			}
		}
		return false
	}
	four := routes(p("10.2.0.2/32"), names)
	both := routes(p("10.2.0.2/32", "fd00::2/128"), names)
	t.Log(len(four), "ranges for IPv4,", len(both), "for both")
	for _, a := range []string{"1.1.1.1", "8.8.8.8", "9.255.255.255", "11.0.0.0", "100.64.0.1", "172.15.255.255", "172.32.0.0", "192.167.255.255", "192.169.0.0", "169.253.255.255", "169.255.0.0", "223.255.255.255", "240.0.0.1", "0.0.0.1", "198.18.0.2", "10.2.0.1"} {
		if !in(four, a) || !in(both, a) {
			t.Error(a, "goes beside the tunnel")
		}
	}
	for _, a := range []string{"10.0.0.1", "10.2.0.3", "10.255.255.255", "172.16.0.1", "172.31.255.255", "192.168.1.1", "169.254.1.1", "224.0.0.251", "239.255.255.250", "255.255.255.255"} {
		if in(four, a) || in(both, a) {
			t.Error(a, "is at home, and goes into the tunnel")
		}
	}
	for _, a := range []string{"2606:4700::1111", "2a03::1", "::1:1", "fbff::1", "fec0::1", "fd00::1"} {
		if !in(both, a) {
			t.Error(a, "goes beside the tunnel")
		}
		if in(four, a) {
			t.Error(a, "is named, though the tunnel has no IPv6")
		}
	}
	for _, a := range []string{"fe80::1", "fc00::1", "fd12::1", "ff02::fb"} {
		if in(both, a) {
			t.Error(a, "is at home, and goes into the tunnel")
		}
	}
	if held := routes(nowhere, nobody); !in(held, "198.18.0.2") || !in(held, "1.1.1.1") || in(held, "192.168.1.1") {
		t.Error("the network that holds everything does not")
	}
}
