// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package brain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"iter/internal/keep"
	"iter/internal/wgfile"
)

type plain struct{}

func (plain) Seal(t []byte, _ string) ([]byte, error) { return t, nil }
func (plain) Open(t []byte, _ string) ([]byte, error) { return t, nil }

// made is a machine that is not there: a clock turned by hand, a network that can be cut, servers that answer or not.
type made struct {
	t        *testing.T
	now      time.Time
	online   bool
	other    bool
	names    map[string]string
	hold     bool
	holdErr  error
	openErr  error
	tunnel   bool
	opened   []string
	openedAt time.Time
	answers  func(file string) bool // whether the server in this file answers
	answered time.Time
	in, out  uint64
	leaks    int // moments with neither tunnel nor hold while something was protected
}

func (m *made) Now() time.Time { return m.now }
func (m *made) Online() bool   { return m.online }
func (m *made) OnlyV6() bool   { return false }
func (m *made) OtherVPN() bool { return m.other }
func (m *made) Find(h string) (string, error) {
	if a := m.names[h]; a != "" && m.online {
		return a, nil
	}
	return "", errors.New("no such name")
}
func (m *made) Hold(on bool) error {
	if on && m.holdErr != nil {
		return m.holdErr
	}
	m.hold = on
	return nil
}
func (m *made) Open(file string) error {
	if !m.hold {
		m.t.Error("a tunnel was opened with nothing held")
	}
	m.opened = append(m.opened, file)
	m.tunnel = false
	if m.openErr != nil {
		return m.openErr
	}
	m.tunnel, m.openedAt, m.answered, m.in, m.out = true, m.now, time.Time{}, 0, 0
	return nil
}
func (m *made) Close()   { m.tunnel = false }
func (m *made) Arrived() {}
func (m *made) Pulse() (Pulse, error) {
	if !m.tunnel {
		return Pulse{}, errors.New("no tunnel")
	}
	return Pulse{Answered: m.answered, In: m.in, Out: m.out}, nil
}

type rig struct {
	*made
	b    *Brain
	k    *keep.Keep
	said []string
	due  time.Time
}

func file(company string) wgfile.File {
	addr, host := "10.2.0.2/32", "198.51.100.7"
	if company == "mullvad" {
		addr = "10.64.9.8/32"
	}
	if company == "own" {
		host = "vpn.example.org"
	}
	f, err := wgfile.Read([]byte("[Interface]\nPrivateKey = QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=\nAddress = " + addr + "\nDNS = 10.2.0.1\n[Peer]\nPublicKey = QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI=\nEndpoint = " + host + ":51820\n"))
	if err != nil {
		panic(err)
	}
	return f
}

func set(t *testing.T) *rig {
	m := &made{t: t, now: time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC), online: true, names: map[string]string{"vpn.example.org": "203.0.113.9"}, answers: func(string) bool { return true }}
	r := &rig{made: m, k: keep.Open(t.TempDir(), plain{})}
	_ = r.k.Add("mullvad", "", file("mullvad"))
	_ = r.k.Add("proton", "FR", file("proton"))
	_ = r.k.Add("own", "HT", file("own"))
	r.b = New(m, r.k, func(s Status) {
		r.said = append(r.said, strings.TrimRight(fmt.Sprintf("%s %s %s", s.State, s.Country, s.Err), " "))
	})
	return r
}

// run lets time pass a tenth of a second at a time: the server answers half a second after a tunnel opens, the person's own traffic
// goes out all the while, and the brain looks when it asked to.
func (r *rig) run(d time.Duration) {
	for end := r.now.Add(d); r.now.Before(end); {
		r.now = r.now.Add(100 * time.Millisecond)
		if r.tunnel {
			alive := r.online && r.answers(r.opened[len(r.opened)-1])
			if alive && r.now.Sub(r.openedAt) >= 500*time.Millisecond && (r.answered.IsZero() || r.now.Sub(r.answered) > 120*time.Second) {
				r.answered = r.now
				r.in += 92
			}
			r.out += 60
			if alive && !r.answered.IsZero() {
				r.in += 200
			}
		}
		if s := r.b.Status().State; (s == On || s == Lost || (s == Opening && r.b.held)) && !r.hold {
			r.leaks++
		}
		if !r.due.IsZero() && !r.now.Before(r.due) {
			r.look()
		}
	}
	if r.leaks > 0 {
		r.t.Fatalf("for %d moments something could leave outside the tunnel", r.leaks)
	}
}

func (r *rig) look() {
	if d := r.b.Tick(); d > 0 {
		r.due = r.now.Add(d)
	} else {
		r.due = time.Time{}
	}
}

func (r *rig) is(want State, why string) {
	r.t.Helper()
	if s := r.b.Status().State; s != want {
		r.t.Fatalf("%s: %s, not %s (said %v)", why, s, want, r.said)
	}
}

func (r *rig) connect(company, country string) { r.b.Connect(company, country); r.look() }

func TestConnectAndOff(t *testing.T) {
	r := set(t)
	r.connect("mullvad", "FR")
	r.is(Opening, "at once")
	r.run(2 * time.Second)
	r.is(On, "after the answer")
	if l, ok := r.k.Last(); !ok || l.Country != "FR" || l.Company != "mullvad" || !r.b.Status().Since.Equal(l.At) {
		t.Fatal("the last country and its time were not kept")
	}
	r.run(10 * time.Minute)
	r.is(On, "ten minutes later")
	r.b.Off()
	r.is(Off, "turned off")
	if r.hold || r.tunnel {
		t.Fatal("something is still held or open")
	}
	if got := strings.Join(r.said, ", "); got != "opening FR, on FR, closing FR, off" {
		t.Fatal(got)
	}
}

func TestAnotherServerOfTheSameCountry(t *testing.T) {
	r := set(t)
	r.answers = func(f string) bool { return strings.Contains(f, ":123\n") } // only the third
	r.connect("mullvad", "ES")
	r.run(20 * time.Second)
	r.is(On, "the third server answered")
	if len(r.opened) != 3 {
		t.Fatalf("%d tries", len(r.opened))
	}
	seen := map[string]bool{}
	for _, f := range r.opened {
		_, e, _ := strings.Cut(f, "Endpoint = ")
		seen[strings.Split(e, ":")[0]] = true
	}
	if len(seen) != 3 {
		t.Fatal("the same server was tried twice")
	}
}

func TestNoAnswerLetsGo(t *testing.T) {
	for _, company := range []string{"mullvad", "proton"} {
		r := set(t)
		r.answers = func(string) bool { return false }
		r.connect(company, "FR")
		r.run(40 * time.Second)
		r.is(Off, "nothing answered")
		if r.hold || r.tunnel || r.said[len(r.said)-1] != "off  noanswer" {
			t.Fatal(r.said)
		}
	}
}

func TestWhatStopsItBeforehand(t *testing.T) {
	for _, c := range []struct {
		why, company, country, want string
		set                         func(*rig)
	}{
		{"no file", "proton", "JP", "nofile", func(*rig) {}},
		{"no network", "mullvad", "FR", "nonet", func(r *rig) { r.online = false }},
		{"another VPN", "mullvad", "FR", "other.vpn", func(r *rig) { r.other = true }},
		{"no server there", "mullvad", "HT", "noanswer", func(*rig) {}},
		{"the hold fails", "mullvad", "FR", "other", func(r *rig) { r.holdErr = errors.New("no") }},
		{"the tunnel cannot start", "mullvad", "FR", "other", func(r *rig) { r.openErr = errors.New("no") }},
	} {
		r := set(t)
		c.set(r)
		r.connect(c.company, c.country)
		r.run(time.Second)
		r.is(Off, c.why)
		if last := r.said[len(r.said)-1]; last != "off  "+c.want || r.hold || r.tunnel {
			t.Errorf("%s: %q", c.why, last)
		}
	}
}

func TestStopWhileOpening(t *testing.T) {
	r := set(t)
	r.answers = func(string) bool { return false }
	r.connect("proton", "FR")
	r.run(5 * time.Second)
	r.is(Opening, "still trying")
	r.b.Off()
	r.is(Off, "stopped")
	r.run(time.Minute)
	if len(r.opened) != 1 || r.hold {
		t.Fatal("it went on after the person stopped it")
	}
}

func TestMoveToAnotherCountry(t *testing.T) {
	r := set(t)
	r.connect("mullvad", "FR")
	r.run(3 * time.Second)
	r.connect("mullvad", "ES")
	r.is(Opening, "moving")
	r.run(3 * time.Second)
	r.is(On, "moved")
	if r.b.Status().Country != "ES" {
		t.Fatal("not there")
	}
	// a country that does not answer: what was protected stays protected, and Iter goes on trying
	r.answers = func(string) bool { return false }
	r.connect("mullvad", "DE")
	r.run(45 * time.Second)
	r.is(Lost, "no answer after a move")
	if !r.hold {
		t.Fatal("the internet was let through")
	}
	r.answers = func(string) bool { return true }
	r.run(20 * time.Second)
	r.is(On, "it came back")
	// a country with no file: the tunnel there is stays
	r.connect("proton", "JP")
	r.is(On, "nothing to move with")
	if last := r.said[len(r.said)-1]; last != "on DE nofile" {
		t.Fatal(last)
	}
}

func TestDropsAndComesBack(t *testing.T) {
	r := set(t)
	r.connect("mullvad", "FR")
	r.run(time.Minute)
	n := len(r.opened)
	up := true
	r.answers = func(string) bool { return up }
	up = false
	r.run(30 * time.Second)
	r.is(Lost, "the server went silent")
	up = true
	r.run(5 * time.Second)
	r.is(On, "it came back by itself")
	if len(r.opened) != n {
		t.Fatal("a tunnel that comes back needs no other")
	}
	// silent for good: another server of the same country is tried
	gone := r.opened[len(r.opened)-1]
	r.answers = func(f string) bool { return f != gone }
	r.run(2 * time.Minute)
	r.is(On, "another server")
	if len(r.opened) == n || r.b.Status().Country != "FR" {
		t.Fatal("it should have moved to another server in France")
	}
}

func TestTheTunnelItselfStops(t *testing.T) {
	r := set(t)
	r.connect("proton", "FR")
	r.run(time.Minute)
	r.tunnel = false // its process was ended
	r.run(2 * time.Second)
	if got := strings.Join(r.said, ", "); !strings.HasSuffix(got, "on FR, lost FR, on FR") {
		t.Fatal(got)
	}
}

func TestNoNetworkForAWhile(t *testing.T) {
	r := set(t)
	r.connect("own", "HT")
	r.run(time.Minute)
	if !strings.Contains(r.opened[0], "203.0.113.9:51820") {
		t.Fatal("the server's name was not looked up first")
	}
	r.online = false
	r.run(10 * time.Minute)
	r.is(Lost, "no network")
	r.online = true
	r.run(30 * time.Second)
	r.is(On, "the network is back")
}

func TestAfterASleep(t *testing.T) {
	r := set(t)
	r.connect("mullvad", "FR")
	r.run(time.Minute)
	n := len(r.said)
	r.now = r.now.Add(7 * time.Hour) // the lid was closed
	r.run(time.Minute)
	r.is(On, "after a sleep")
	if len(r.said) != n {
		t.Fatalf("a sleep is not a drop: %v", r.said[n:])
	}
}

func TestAQuietTunnelIsNotADrop(t *testing.T) {
	r := set(t)
	r.connect("mullvad", "FR")
	r.run(3 * time.Second)
	for i := 0; i < 600; i++ { // nobody is at the computer: only the tunnel's own small words, one each 25 seconds
		r.now = r.now.Add(time.Second)
		if i%25 == 0 {
			r.out += 32
		}
		if i%125 == 0 {
			r.answered, r.in, r.out = r.now, r.in+92, r.out+148
		}
		r.b.Tick()
	}
	r.is(On, "a quiet tunnel")
}

func TestAtSignIn(t *testing.T) {
	r := set(t)
	_ = r.k.SetWhen("signin")
	r.b.SignIn()
	r.is(Off, "no last country yet")
	_ = r.k.SetLast(keep.Last{Country: "FR", Company: "proton"})
	r.b.SignIn()
	r.look()
	r.is(Off, "no internet yet")
	r.b.Network(Net{ID: "1", Name: "Café", Wifi: true, Internet: true})
	r.look()
	r.run(3 * time.Second)
	r.is(On, "at sign in")
	r.b.Off()
	r.look()
	r.b.Network(Net{ID: "2", Name: "Library", Wifi: true, Internet: true})
	r.run(time.Minute)
	r.is(Off, "the person turned it off: it stays off until the next sign in")
}

func TestSignInWaitsForAnAnswer(t *testing.T) {
	r := set(t)
	_ = r.k.SetWhen("signin")
	_ = r.k.SetLast(keep.Last{Country: "FR", Company: "proton"})
	r.b.Network(Net{ID: "1", Internet: true})
	up := false
	r.answers = func(string) bool { return up }
	r.b.SignIn()
	r.look()
	r.run(45 * time.Second)
	r.is(Off, "no answer yet")
	if len(r.opened) != 1 || r.hold {
		t.Fatal("the internet should be let through for half a minute before the next try")
	}
	up = true
	r.run(2 * time.Minute)
	r.is(On, "it tried again")
}

func TestOnOtherWifi(t *testing.T) {
	r := set(t)
	_ = r.k.SetWhen("wifi")
	_ = r.k.SetOwn("Home", true)
	_ = r.k.SetLast(keep.Last{Country: "FR", Company: "mullvad"})
	r.b.Wake()
	see := func(n Net, want State, why string) {
		t.Helper()
		r.b.Network(n)
		r.look()
		r.run(3 * time.Second)
		r.is(want, why)
	}
	see(Net{ID: "h", Name: "Home", Wifi: true, Internet: true}, Off, "at home")
	see(Net{ID: "c", Name: "Network", Wifi: false, Internet: true}, Off, "on a cable")
	see(Net{ID: "a", Name: "Airport", Wifi: true}, Off, "before the airport's own page is answered")
	see(Net{ID: "a", Name: "Airport", Wifi: true, Internet: true}, On, "at the airport")
	r.b.Off()
	r.look()
	see(Net{ID: "a", Name: "Airport", Wifi: true, Internet: true}, Off, "turned off there by the person")
	see(Net{ID: "g", Name: "Gate 4", Wifi: true, Internet: true}, On, "on the next one")
	r.b.Leave()
	see(Net{ID: "x", Name: "Hotel", Wifi: true, Internet: true}, Off, "after the person quit Iter")
	r.b.Wake()
	r.look()
	r.run(3 * time.Second)
	r.is(On, "once Iter is there again")
}

func TestQuitForgetsLooseFiles(t *testing.T) {
	r := set(t)
	_ = r.k.SetSealed(false)
	r.connect("proton", "FR")
	r.run(3 * time.Second)
	r.b.Leave()
	r.is(Off, "quitting closes the tunnel")
	r.connect("proton", "FR")
	if last := r.said[len(r.said)-1]; last != "off  nofile" {
		t.Fatal(last)
	}
}

func TestTakesOverAnOpenTunnel(t *testing.T) {
	r := set(t)
	_ = r.k.SetLast(keep.Last{Country: "FR", Company: "mullvad"})
	r.tunnel, r.openedAt, r.opened = true, r.now.Add(-time.Hour), []string{"before"}
	r.b.Adopt()
	r.look()
	if !r.hold {
		t.Fatal("it should be held at once")
	}
	r.run(2 * time.Second)
	r.is(On, "the tunnel was still open")
	if r.b.Status().Country != "FR" || len(r.opened) != 1 {
		t.Fatal("it should be heard, not opened again")
	}
	r = set(t) // and one that nobody knows is closed
	r.tunnel = true
	r.b.Adopt()
	if r.tunnel || r.hold {
		t.Fatal("a tunnel to nowhere known should be closed")
	}
	r = set(t) // what is still held is let go, too, if it can no longer lead anywhere: the file was kept only while the program ran
	_ = r.k.SetLast(keep.Last{Country: "US", Company: "own"})
	r.hold = true
	r.b.Adopt()
	if r.hold {
		t.Fatal("the internet stays held, and nothing is on")
	}
}

func TestChoosingItDoesNotStartIt(t *testing.T) {
	r := set(t)
	_ = r.k.SetLast(keep.Last{Country: "FR", Company: "mullvad"})
	r.b.Wake()
	r.b.Network(Net{ID: "c", Name: "Café", Wifi: true, Internet: true})
	r.b.When("wifi")
	r.look()
	r.run(3 * time.Second)
	r.is(Off, "the person only chose a setting")
	r.b.Own("Café", true)
	r.b.Own("Café", false)
	r.look()
	r.is(Off, "or marked a network")
	r.b.Network(Net{ID: "l", Name: "Library", Wifi: true, Internet: true})
	r.look()
	r.run(3 * time.Second)
	r.is(On, "the next network")
}
