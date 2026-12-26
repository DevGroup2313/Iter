// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package brain decides. It knows what the person asked, listens to how the tunnel is, and says which of five states Iter is in.
// From the moment a tunnel starts to open until the person turns Iter off, everything that would leave outside the tunnel is held:
// while it opens, while it moves to another country, and when it drops. Only one thing lets go by itself: a first opening that finds
// no answer, because nothing was protected before it.
//
// Every method is called from one goroutine. The machine around it (Windows, or a made-up one in the tests) is behind an interface.
package brain

import (
	"net/netip"
	"time"

	"iter/internal/keep"
	"iter/internal/wgfile"
)

// State is one of five, by the names the page uses.
type State string

// The five states.
const (
	Off     State = "off"
	Opening State = "opening"
	On      State = "on"
	Closing State = "closing"
	Lost    State = "lost"
)

// What can go wrong, by the names of the page's own lines (err.*).
const (
	NoFile   = "nofile"
	NoAnswer = "noanswer"
	NoNet    = "nonet"
	OtherVPN = "other.vpn"
	Other    = "other"
)

// Status is how things stand.
type Status struct {
	State   State
	Country string
	Since   time.Time
	Err     string
}

// Pulse is what the tunnel says of itself: when the server last answered a greeting (never: zero), and the bytes in and out.
type Pulse struct {
	Answered time.Time
	In, Out  uint64
}

// Net is the network the device is on.
type Net struct {
	ID, Name string
	Wifi     bool
	Internet bool // whether the internet is reached through it (not a page that asks for a room number first)
}

// Machine is what the device does for the brain.
type Machine interface {
	Now() time.Time
	Online() bool                     // there is a way out besides the tunnel
	OnlyV6() bool                     // and it is an IPv6 one only
	OtherVPN() bool                   // another VPN has taken that way
	Find(host string) (string, error) // the address of a server known by name
	Hold(on bool) error               // hold everything that would leave outside the tunnel, or let it go
	Open(file string) error           // start a tunnel in the place of the one there was
	Close()                           // end it
	Arrived()                         // the tunnel is open: names of sites found before are forgotten
	Pulse() (Pulse, error)            // an error: there is no tunnel
}

const (
	patience     = 7 * time.Second  // for one of several servers: two greetings
	patienceOne  = 20 * time.Second // for the only server: four
	silence      = 20 * time.Second // something was asked, and nothing came back for so long
	asked        = 400              // bytes: more than the tunnel says by itself in that time
	oldest       = 195 * time.Second
	noNetwork    = 4 * time.Second
	selfRecovery = 12 * time.Second
	slept        = 20 * time.Second
)

// Brain is the one who decides.
type Brain struct {
	m    Machine
	k    *keep.Keep
	tell func(Status)

	st       Status
	company  string
	file     wgfile.File
	found    map[string]string // addresses already found, for when a name cannot be looked up
	held     bool              // something was protected before this opening began
	tries    []wgfile.Server
	at       int
	began    time.Time
	started  bool // at least one of the tries could be started
	wait     time.Duration
	again    time.Time
	last     time.Time
	heard    time.Time
	in, out  uint64
	offline  time.Time
	restless time.Time // after a sleep: no judging before this

	awake     bool
	net       Net
	dismissed string // the network on which the person turned Iter off
	signin    bool
	notBefore time.Time
	autoWait  time.Duration
}

// New makes a brain, off.
func New(m Machine, k *keep.Keep, tell func(Status)) *Brain {
	return &Brain{m: m, k: k, tell: tell, st: Status{State: Off}, found: map[string]string{}}
}

// Status is how things stand now.
func (b *Brain) Status() Status { return b.st }

// Net is the network last heard of.
func (b *Brain) Net() Net { return b.net }

func (b *Brain) set(s State, country, err string) {
	since := b.st.Since
	if s != On {
		since = time.Time{}
	}
	b.st = Status{State: s, Country: country, Since: since, Err: err}
	b.tell(b.st)
}

// fail says why nothing was done, and leaves everything as it was.
func (b *Brain) fail(err string) {
	s := b.st
	s.Err = err
	b.tell(s)
}

// Connect opens the tunnel to a country, or moves it there. The person asked for it.
func (b *Brain) Connect(company, country string) {
	b.signin = false
	b.connect(company, country)
}

func (b *Brain) connect(company, country string) {
	f, ok := b.k.File(company, country)
	if !ok {
		b.fail(NoFile)
		return
	}
	protected := b.st.State == On || b.st.State == Lost || (b.st.State == Opening && b.held)
	if b.st.State == Off {
		if !b.m.Online() {
			b.fail(NoNet)
			return
		}
		if b.m.OtherVPN() {
			b.fail(OtherVPN)
			return
		}
	}
	if b.st.State == Off {
		b.set(Opening, country, "")
	}
	tries := b.servers(company, country, f)
	if len(tries) == 0 {
		if b.st.State == Opening && !protected {
			b.release(NoAnswer)
		} else {
			b.fail(NoAnswer)
		}
		return
	}
	b.company, b.file, b.held, b.tries, b.at, b.started, b.wait = company, f, protected, tries, -1, false, 0
	if b.st.State != Opening || b.st.Country != country {
		b.set(Opening, country, "")
	}
	if err := b.m.Hold(true); err != nil {
		b.release(Other)
		return
	}
	b.next()
}

// servers lists the servers to try, each by its address.
func (b *Brain) servers(company, country string, f wgfile.File) []wgfile.Server {
	if company == "mullvad" {
		return b.k.Servers().Pick(country, 4, b.m.OnlyV6())
	}
	s := f.Server
	if _, err := netip.ParseAddr(s.Host); err != nil {
		if a, err := b.m.Find(s.Host); err == nil {
			b.found[s.Host] = a
		}
		s.Host = b.found[s.Host]
		if s.Host == "" {
			return nil
		}
	}
	return []wgfile.Server{s}
}

// next tries the next server of the list.
func (b *Brain) next() {
	for b.at++; b.at < len(b.tries); b.at++ {
		if err := b.m.Open(b.file.Tunnel(b.tries[b.at])); err == nil {
			b.began, b.started = b.m.Now(), true
			return
		}
	}
	b.tries = nil
	if b.st.State == Opening && !b.held {
		if b.started {
			b.release(NoAnswer)
			b.notBefore = b.m.Now().Add(b.autoWait) // the internet is let through for a while before it is held for another try
		} else {
			b.release(Other)
		}
		return
	}
	b.wait = min(max(2*b.wait, 4*time.Second), time.Minute)
	b.again = b.m.Now().Add(b.wait)
	if b.st.State != Lost {
		b.set(Lost, b.st.Country, NoAnswer)
	}
}

// release ends the tunnel and lets the internet through again.
func (b *Brain) release(err string) {
	b.m.Close()
	_ = b.m.Hold(false)
	b.tries, b.file, b.held = nil, wgfile.File{}, false
	b.set(Off, "", err)
}

// Off is the person's word: turn it off, stop opening it, or open the internet again after a drop.
func (b *Brain) Off() {
	b.signin, b.dismissed = false, b.net.ID
	if b.st.State == Off {
		b.fail("")
		return
	}
	b.set(Closing, b.st.Country, "")
	b.release("")
}

// Tick looks at the tunnel, and says how soon to look again (0: no need to).
func (b *Brain) Tick() time.Duration {
	now := b.m.Now()
	woke := !b.last.IsZero() && now.Sub(b.last) > slept
	b.last = now
	switch b.st.State {
	case On:
		return b.listen(now, woke)
	case Opening:
		return b.trying(now)
	case Lost:
		if b.tries != nil {
			return b.trying(now)
		}
		return b.waiting(now)
	}
	b.last = time.Time{}
	if b.itself() {
		return 15 * time.Second
	}
	if b.st.State != Off {
		return 250 * time.Millisecond
	}
	return 0
}

func (b *Brain) trying(now time.Time) time.Duration {
	p, err := b.m.Pulse()
	if err == nil && !p.Answered.IsZero() {
		b.arrived(now, p)
		return time.Second
	}
	limit := patience
	if len(b.tries) == 1 {
		limit = patienceOne
	}
	if gone := now.Sub(b.began); gone > limit || (err != nil && gone > 3*time.Second) {
		b.next()
	}
	return 250 * time.Millisecond
}

func (b *Brain) arrived(now time.Time, p Pulse) {
	b.tries, b.wait, b.held = nil, 0, true
	b.heard, b.in, b.out, b.offline, b.restless = now, p.In, p.Out, time.Time{}, time.Time{}
	b.autoWait, b.notBefore, b.signin = 0, time.Time{}, false
	b.st.Since = now
	_ = b.k.SetLast(keep.Last{Country: b.st.Country, Company: b.company, At: now})
	b.m.Arrived()
	b.set(On, b.st.Country, "")
}

// listen judges whether a tunnel that is on still leads somewhere.
func (b *Brain) listen(now time.Time, woke bool) time.Duration {
	p, err := b.m.Pulse()
	if err != nil {
		b.lose(now, 0)
		return 250 * time.Millisecond
	}
	if woke {
		b.restless = now.Add(selfRecovery)
	}
	if p.In != b.in || woke {
		b.in, b.out, b.heard = p.In, p.Out, now
	}
	if b.m.Online() {
		b.offline = time.Time{}
	} else if b.offline.IsZero() {
		b.offline = now
	}
	quiet := now.Sub(b.heard)
	switch {
	case !b.offline.IsZero() && now.Sub(b.offline) > noNetwork:
		b.lose(now, selfRecovery)
	case now.Before(b.restless):
	case quiet > silence && p.Out-b.out > asked, quiet > silence && now.Sub(p.Answered) > oldest:
		b.lose(now, selfRecovery)
	}
	return time.Second
}

func (b *Brain) lose(now time.Time, wait time.Duration) {
	b.tries, b.wait, b.again = nil, 0, now.Add(wait)
	b.set(Lost, b.st.Country, "")
}

// waiting is a tunnel that dropped: it may come back by itself, and if it does not, another is opened in its place.
func (b *Brain) waiting(now time.Time) time.Duration {
	if p, err := b.m.Pulse(); err == nil && p.In != b.in && !p.Answered.IsZero() {
		b.arrived(now, p)
		return time.Second
	}
	if now.Before(b.again) {
		return 500 * time.Millisecond
	}
	if !b.m.Online() {
		b.again = now.Add(2 * time.Second)
		return time.Second
	}
	b.m.Close() // a tunnel that has died still keeps names of sites to itself
	tries := b.servers(b.company, b.st.Country, b.file)
	if len(tries) == 0 {
		b.again = now.Add(10 * time.Second)
		return time.Second
	}
	b.tries, b.at, b.started, b.in = tries, -1, false, 0
	b.next()
	return 250 * time.Millisecond
}

// Adopt takes over a tunnel that this program finds open when it starts again: it is held, and heard, or opened anew. If that cannot be,
// it is ended, and whatever was still held is let go.
func (b *Brain) Adopt() {
	if b.st.State != Off {
		return
	}
	l, ok := b.k.Last()
	var f wgfile.File
	if ok {
		f, ok = b.k.File(l.Company, l.Country)
	}
	if !ok || b.m.Hold(true) != nil {
		b.m.Close()
		_ = b.m.Hold(false)
		return
	}
	b.awake, b.company, b.file, b.held, b.in = true, l.Company, f, true, 0
	b.st.Country = l.Country
	wait := 5 * time.Second
	if _, err := b.m.Pulse(); err != nil {
		wait = 0 // there is no tunnel any more: nothing to wait for
	}
	b.lose(b.m.Now(), wait)
}

// When sets when Iter connects by itself. On the network the device is on now, it does not begin at once.
func (b *Brain) When(w string) {
	_ = b.k.SetWhen(w)
	b.dismissed, b.signin = b.net.ID, false
}

// Own marks a network as the person's own, or no longer; neither turns anything on at once.
func (b *Brain) Own(name string, own bool) {
	_ = b.k.SetOwn(name, own)
	if name == b.net.Name {
		b.dismissed = b.net.ID
	}
}

// SignIn is heard when a person signs in to the device.
func (b *Brain) SignIn() {
	b.awake = true
	b.signin = b.k.When() == "signin"
	b.itself()
}

// Wake is heard when Iter is there again: its window opened, or the device started with Iter set to connect by itself.
func (b *Brain) Wake() { b.awake = true; b.itself() }

// Leave is heard when the person quits Iter: the tunnel closes, and Iter does nothing by itself until it is there again.
func (b *Brain) Leave() {
	b.awake, b.signin = false, false
	if b.st.State != Off {
		b.Off()
	}
	b.k.Leave()
}

// Network is heard when the network changes, or what is known of it.
func (b *Brain) Network(n Net) {
	if n.ID != b.net.ID {
		b.notBefore, b.autoWait = time.Time{}, 0
		if n.ID != "" {
			b.dismissed = ""
		}
	}
	b.net = n
	b.itself()
}

// itself connects without being asked, if the person chose that and it is time. It says whether it is still waiting to.
func (b *Brain) itself() bool {
	if !b.awake || b.st.State != Off {
		return false
	}
	switch b.k.When() {
	case "signin":
		if !b.signin {
			return false
		}
	case "wifi":
		if !b.net.Wifi || b.net.ID == b.dismissed || b.k.IsOwn(b.net.Name) {
			return false
		}
	default:
		return false
	}
	l, ok := b.k.Last()
	if !ok {
		return false
	}
	now := b.m.Now()
	if !b.net.Internet || now.Before(b.notBefore) {
		return true
	}
	b.autoWait = min(max(2*b.autoWait, 30*time.Second), 10*time.Minute)
	b.notBefore = now.Add(b.autoWait)
	b.connect(l.Company, l.Country)
	if _, ok := b.k.File(l.Company, l.Country); !ok {
		b.signin, b.dismissed = false, b.net.ID // there is no file: said once, not again and again
		return false
	}
	return b.st.State == Off
}
