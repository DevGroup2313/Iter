// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package desk takes what the page says (docs/HOST.md) and answers it.
package desk

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"

	"iter/internal/brain"
	"iter/internal/keep"
	"iter/internal/relays"
	"iter/internal/wgfile"
)

// Desk answers. Everything but Read runs on the brain's own goroutine.
type Desk struct {
	Brain    *brain.Brain
	Keep     *keep.Keep
	Platform string
	Can      map[string]bool             // what this device can show of Iter besides its page: "tray" (its seal), "dot" (in the other apps)
	All      func(any)                   // says something to every open window
	Later    func(func())                // runs something on the brain's goroutine
	Read     func() (relays.List, error) // reads Mullvad's list again, from Mullvad
	Changed  func()                      // the brain may have something to look at sooner
}

type message struct {
	T       string `json:"t"`
	Country string `json:"country"`
	Company string `json:"company"`
	ID      string `json:"id"`
	When    string `json:"when"`
	Name    string `json:"name"`
	Text    string `json:"text"`
	On      bool   `json:"on"`
	Quiet   bool   `json:"quiet"`
}

// State is how the tunnel stands, as the page hears it.
type State struct {
	T       string `json:"t"`
	State   string `json:"state"`
	Country string `json:"country"`
	Since   int64  `json:"since,omitempty"`
	Err     string `json:"err,omitempty"`
}

type said struct {
	T    string `json:"t"`
	What string `json:"what"`
}

var country = regexp.MustCompile(`^[A-Z]{2}$`)

func company(c string) bool { return c == "mullvad" || c == "proton" || c == "own" }

// StateOf puts the brain's word into the page's.
func StateOf(s brain.Status) State {
	out := State{T: "state", State: string(s.State), Country: s.Country}
	if !s.Since.IsZero() {
		out.Since = s.Since.UnixMilli()
	}
	if s.Err != "" {
		out.Err = "err." + s.Err
	}
	return out
}

func (d *Desk) files() any {
	return map[string]any{"t": "files", "list": d.Keep.Files()}
}

// Wifi is the network the device is on, if it is a Wi-Fi one, and the person's own.
func (d *Desk) Wifi() any {
	name := ""
	if n := d.Brain.Net(); n.Wifi {
		name = n.Name
	}
	return map[string]any{"t": "wifi", "name": name, "own": d.Keep.Own()}
}

func (d *Desk) servers() any {
	l := d.Keep.Servers()
	return map[string]any{"t": "servers", "company": "mullvad", "date": l.Date, "codes": l.Codes()}
}

func (d *Desk) device() any {
	return map[string]any{"t": "device", "platform": d.Platform, "sealed": true, "seal": d.Keep.Sealed(), "when": d.Keep.When(), "can": d.Can}
}

// Hear takes one message from a window; answer speaks to that window alone.
func (d *Desk) Hear(raw []byte, answer func(any)) {
	var m message
	if json.Unmarshal(raw, &m) != nil {
		return
	}
	switch m.T {
	case "here": // the window's own word: it is there (quiet: opened by the device at sign in)
		if m.Quiet {
			d.Brain.SignIn()
		} else {
			d.Brain.Wake()
		}
		answer(StateOf(d.Brain.Status()))
	case "hello":
		answer(d.device())
		answer(d.files())
		answer(d.Wifi())
		answer(d.servers())
		answer(StateOf(d.Brain.Status()))
	case "connect":
		if company(m.Company) && country.MatchString(m.Country) {
			d.Brain.Connect(m.Company, m.Country)
		}
	case "off", "unblock":
		d.Brain.Off()
	case "quit":
		d.Brain.Leave()
		d.All(d.files())
	case "load":
		answer(said{"said", d.load(m)})
		d.All(d.files())
	case "remove":
		if d.Keep.Remove(m.ID) {
			answer(said{"said", "removed"})
		}
		d.All(d.files())
	case "list":
		if m.Company == "mullvad" {
			go func() {
				l, err := d.Read()
				d.Later(func() {
					if err != nil || d.Keep.SetServers(l) != nil {
						answer(said{"said", "nolist"})
						return
					}
					d.All(d.servers())
				})
			}()
		}
	case "when":
		if m.When == "press" || m.When == "signin" || m.When == "wifi" {
			d.Brain.When(m.When)
			d.All(d.device())
		}
	case "wifi-add":
		if n := d.Brain.Net(); n.Wifi && n.Name != "" {
			d.Brain.Own(n.Name, true)
		}
		d.All(d.Wifi())
	case "wifi-drop":
		d.Brain.Own(m.Name, false)
		d.All(d.Wifi())
	case "seal":
		_ = d.Keep.SetSealed(m.On)
		d.All(d.device())
	case "forget":
		_ = d.Keep.Forget()
	}
	d.Changed()
}

// load checks a file and keeps it, and says how that went.
func (d *Desk) load(m message) string {
	if !company(m.Company) || (m.Company != "mullvad" && !country.MatchString(m.Country)) {
		return "bad"
	}
	raw, err := base64.StdEncoding.DecodeString(m.Text)
	if err != nil {
		return "bad"
	}
	f, err := wgfile.Read(raw)
	switch {
	case errors.Is(err, wgfile.ErrNoDNS):
		return "nodns"
	case err != nil:
		return "bad"
	case m.Company == "mullvad" && !relays.Mullvad(f):
		return "other"
	case d.Keep.Add(m.Company, m.Country, f) != nil:
		return "bad"
	}
	return "loaded"
}
