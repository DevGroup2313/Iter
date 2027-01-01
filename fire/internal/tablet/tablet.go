// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package tablet is Iter's own half on an Android tablet: one loop, in which everything happens in order. The other half is Android's
// (fire/src): the page's view, the VPN service, the key store. They speak by two short roads, in JSON: what Take gives is for Android
// to show or to do, and what Android says comes in by Give.
package tablet

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.zx2c4.com/wireguard/device"

	"iter/internal/brain"
	"iter/internal/desk"
	"iter/internal/keep"
	"iter/internal/native"
	"iter/internal/relays"
)

// Tablet is Iter on a tablet.
type Tablet struct {
	road *road
	asks asks
	do   chan func()

	m    *machine
	keep *keep.Keep
	b    *brain.Brain
	desk *desk.Desk
	book native.Book
	set  settings
	path string

	waits bool // Iter is to connect by itself, and waits for a way out
	takes int  // how often Iter still tries to take up what was open when Android ended it
}

// settings are the few things that are Android's own to show: the seal at the top of the screen, and its language.
type settings struct {
	NoSeal bool   `json:"noseal"`
	Lang   string `json:"lang"`
}

// New starts Iter in a folder that no other app can read.
func New(dir string) *Tablet { return start(dir, relays.Read) }

func start(dir string, read func() (relays.List, error)) *Tablet {
	t := &Tablet{road: newRoad(), do: make(chan func(), 256), path: filepath.Join(dir, "tablet.json")}
	t.asks.wait = map[int]chan answer{}
	t.m = &machine{t: t, made: fromAndroid}
	if b, err := os.ReadFile(t.path); err == nil {
		_ = json.Unmarshal(b, &t.set)
	}
	t.book = native.Words(t.set.Lang)
	go t.run(dir, read)
	return t
}

// Take waits for the next thing Android has to show or to do.
func (t *Tablet) Take() []byte { return t.road.take() }

func (t *Tablet) later(f func()) { t.do <- f }

func (t *Tablet) page(x any) { t.road.put(map[string]any{"t": "page", "m": x}) }

func (t *Tablet) run(dir string, read func() (relays.List, error)) {
	t.keep = keep.Open(dir, seal{t})
	t.b = brain.New(t.m, t.keep, func(s brain.Status) {
		log.Println("state:", s.State, s.Country, s.Err)
		t.page(desk.StateOf(s))
		t.show()
	})
	t.desk = &desk.Desk{Brain: t.b, Keep: t.keep, Platform: "fire", Can: map[string]bool{"tray": true, "dot": false}, All: t.say, Later: t.later, Read: read, Changed: func() {}}
	t.show()
	tick := time.NewTimer(time.Second)
	for {
		select {
		case f := <-t.do:
			f()
		case <-tick.C:
		}
		next := t.b.Tick()
		if waits := next > 0 && t.b.Status().State == brain.Off; waits != t.waits {
			t.waits = waits
			t.show()
		}
		if next > 0 {
			tick.Reset(next)
		} else {
			tick.Stop()
		}
	}
}

// say gives the page a word of the shared part's, with what this tablet adds to it.
func (t *Tablet) say(x any) {
	if m, ok := x.(map[string]any); ok {
		switch m["t"] {
		case "device":
			m["tray"] = !t.set.NoSeal
		case "wifi":
			m["ask"], m["always"] = t.m.net.Ask, t.m.net.Always
		}
	}
	t.page(x)
}

// show tells Android how things stand, in the words of the seal at the top of the screen.
func (t *Tablet) show() {
	s := t.b.Status()
	text := t.book.Say("tray.is.off")
	switch s.State {
	case brain.On:
		text = t.book.Say("tray.is.on", s.Country)
	case brain.Lost:
		text = t.book.Say("tray.is.lost")
	case brain.Opening:
		text = t.book.Say("st.opening")
	}
	t.road.put(map[string]any{"t": "state", "state": string(s.State), "country": s.Country, "since": since(s.Since), "text": text, "off": t.book.Say("tray.off"), "seal": !t.set.NoSeal, "when": t.keep.When(), "lang": t.book.Lang, "waits": t.waits})
}

func since(at time.Time) int64 {
	if at.IsZero() {
		return 0
	}
	return at.UnixMilli()
}

func (t *Tablet) save() {
	if b, err := json.Marshal(t.set); err == nil {
		_ = os.WriteFile(t.path, b, 0o600)
	}
}

// Give takes something Android says: an answer, a word of the page's, or news of the tablet.
func (t *Tablet) Give(raw []byte) {
	var m struct {
		T    string          `json:"t"`
		M    json.RawMessage `json:"m"`
		On   bool            `json:"on"`
		Lang string          `json:"lang"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	switch m.T {
	case "answer":
		var a answer
		if json.Unmarshal(raw, &a) == nil {
			t.answered(a)
		}
	case "page":
		t.later(func() { t.hear(m.M) })
	case "net":
		var n network
		if json.Unmarshal(raw, &n) == nil {
			t.later(func() { t.network(n) })
		}
	case "here": // the app was opened
		t.later(func() { t.b.Wake() })
	case "began": // the tablet was switched on
		t.later(func() { t.b.SignIn() })
	case "again": // Android had ended the app while the tunnel was open, and has started it again
		t.later(func() { t.takes = 4; t.take() })
	case "always": // Android's own "always-on VPN" asks for a tunnel
		t.later(func() {
			t.enough()
			if l, ok := t.keep.Last(); ok && t.b.Status().State == brain.Off {
				t.b.Connect(l.Company, l.Country)
			}
		})
	case "off": // the seal's own key
		t.later(func() { t.enough(); t.b.Off() })
	case "gone": // the app was closed: files that are held in memory only are forgotten, unless they are in use
		t.later(func() {
			if t.b.Status().State == brain.Off {
				t.keep.Leave()
			}
		})
	case "taken": // another VPN took the place of this one, or the person ended it in Android's own settings
		t.later(func() {
			t.enough()
			t.m.Close()
			_ = t.m.Hold(false)
			if t.b.Status().State != brain.Off {
				t.b.Off()
			}
		})
	case "refused": // Android asked whether Iter may open a VPN, and the answer was no
		t.later(func() {
			t.enough()
			s := desk.StateOf(t.b.Status())
			s.Err = "err.device"
			t.page(s)
		})
	}
}

// pause is how long Iter waits before it tries once more to take up what was open.
var pause = 3 * time.Second

// take takes up the tunnel that was open when Android ended the app. A tablet that is still busy, with an update or with starting, may not
// let it at once: it is tried a few times. Until it is said how that went, Android's half keeps in mind that the tunnel was open.
func (t *Tablet) take() {
	if t.takes == 0 {
		return
	}
	if t.b.Status().State == brain.Off {
		t.b.Adopt()
	}
	if _, ok := t.keep.Last(); ok && t.b.Status().State == brain.Off && t.takes > 1 {
		t.takes--
		time.AfterFunc(pause, func() { t.later(t.take) })
		return
	}
	t.enough()
}

// enough ends that: it is taken up, or cannot be, or somebody has decided otherwise.
func (t *Tablet) enough() {
	if t.takes > 0 {
		t.takes = 0
		t.road.put(map[string]any{"t": "again"})
	}
}

func (t *Tablet) network(n network) {
	was := t.m.net
	t.m.net = n
	if n.ID != was.ID && n.Online {
		t.m.moved()
	}
	t.b.Network(brain.Net{ID: n.ID, Name: n.Name, Wifi: n.Wifi, Internet: n.Internet})
	if n != was {
		t.say(t.desk.Wifi())
	}
}

// hear takes one of the page's messages (docs/HOST.md).
func (t *Tablet) hear(raw []byte) {
	var m struct {
		T    string `json:"t"`
		Lang string `json:"lang"`
		What string `json:"what"`
		On   bool   `json:"on"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	switch m.T {
	case "page":
		if b := native.Words(m.Lang); b.Lang != t.set.Lang {
			t.book, t.set.Lang = b, b.Lang
			t.save()
			t.show()
		}
		return
	case "show":
		if m.What == "tray" {
			t.set.NoSeal = !m.On
			t.save()
			t.show()
		}
		return
	case "agreed", "here":
		return
	case "connect", "off", "unblock":
		t.enough()
	}
	t.desk.Hear(raw, t.say)
	if m.T == "when" {
		t.show() // Android must know whether to start Iter with the tablet
	}
}

// Loud makes the tablet write down what it does. Only a copy made for a trial does (fire/src: the app must be one Android may debug).
var loud bool

// Loud is called before New.
func Loud(w io.Writer) { loud = true; log.SetOutput(w); log.SetFlags(log.Ltime | log.Lmicroseconds) }

func init() { log.SetOutput(io.Discard) }

func logger() *device.Logger {
	if !loud {
		return device.NewLogger(device.LogLevelSilent, "")
	}
	return &device.Logger{Verbosef: log.Printf, Errorf: log.Printf}
}
