// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package desk

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"iter/internal/brain"
	"iter/internal/keep"
	"iter/internal/relays"
)

type plain struct{}

func (plain) Seal(t []byte, _ string) ([]byte, error) { return t, nil }
func (plain) Open(t []byte, _ string) ([]byte, error) { return t, nil }

// here is a computer where every tunnel opens at once.
type here struct{ open bool }

func (h *here) Now() time.Time              { return time.Now() }
func (h *here) Online() bool                { return true }
func (h *here) OnlyV6() bool                { return false }
func (h *here) OtherVPN() bool              { return false }
func (h *here) Find(string) (string, error) { return "203.0.113.9", nil }
func (h *here) Hold(bool) error             { return nil }
func (h *here) Open(string) error           { h.open = true; return nil }
func (h *here) Close()                      { h.open = false }
func (h *here) Arrived()                    {}
func (h *here) Pulse() (brain.Pulse, error) {
	if !h.open {
		return brain.Pulse{}, errors.New("no")
	}
	return brain.Pulse{Answered: time.Now(), In: 1}, nil
}

const file = "[Interface]\nPrivateKey = QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=\nAddress = 10.64.9.8/32\nDNS = 10.64.0.1\n[Peer]\nPublicKey = QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI=\nEndpoint = 198.51.100.7:51820\n"

func TestADay(t *testing.T) {
	k := keep.Open(t.TempDir(), plain{})
	var heard []string
	hear := func(x any) { b, _ := json.Marshal(x); heard = append(heard, string(b)) }
	d := &Desk{Keep: k, Platform: "win", All: hear, Changed: func() {}, Read: func() (relays.List, error) { return relays.List{}, errors.New("no") }}
	later := make(chan func(), 1) // as in the programs: what another thread has found is told on the brain's own
	d.Later = func(f func()) { later <- f }
	d.Brain = brain.New(&here{}, k, func(s brain.Status) { hear(StateOf(s)) })
	say := func(m map[string]any) string {
		heard = nil
		b, _ := json.Marshal(m)
		d.Hear(b, hear)
		return strings.Join(heard, "\n")
	}
	has := func(got string, want ...string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Fatalf("no %s in %s", w, got)
			}
		}
		if strings.Contains(got, "QUFB") || strings.Contains(got, "PrivateKey") {
			t.Fatal("a key was said")
		}
	}
	has(say(map[string]any{"t": "hello"}), `"platform":"win"`, `"seal":true`, `"when":"press"`, `{"list":[],"t":"files"}`, `"name":""`, `"own":[]`, `"codes":["AL",`, `{"t":"state","state":"off","country":""}`)
	has(say(map[string]any{"t": "connect", "company": "mullvad", "country": "FR"}), `"err":"err.nofile"`)
	text := base64.StdEncoding.EncodeToString([]byte(file))
	has(say(map[string]any{"t": "load", "company": "proton", "text": text}), `"what":"bad"`) // no country was given
	has(say(map[string]any{"t": "load", "company": "mullvad", "text": base64.StdEncoding.EncodeToString([]byte("a letter"))}), `"what":"bad"`)
	has(say(map[string]any{"t": "load", "company": "mullvad", "text": base64.StdEncoding.EncodeToString([]byte(strings.Replace(file, "DNS = 10.64.0.1\n", "", 1)))}), `"what":"nodns"`)
	has(say(map[string]any{"t": "load", "company": "mullvad", "text": base64.StdEncoding.EncodeToString([]byte(strings.Replace(file, "10.64.9.8", "10.2.0.2", 1)))}), `"what":"other"`)
	has(say(map[string]any{"t": "load", "company": "mullvad", "text": text}), `"what":"loaded"`, `"company":"mullvad"`)
	has(say(map[string]any{"t": "connect", "company": "mullvad", "country": "FR"}), `{"t":"state","state":"opening","country":"FR"}`)
	heard = nil
	d.Brain.Tick()
	has(strings.Join(heard, "\n"), `"state":"on","country":"FR","since":1`)
	for _, m := range []map[string]any{{"t": "connect", "company": "mullvad", "country": "France"}, {"t": "connect", "company": "acme", "country": "FR"}, {"t": "when", "when": "always"}, {"t": "dance"}} {
		if got := say(m); got != "" {
			t.Fatalf("%v should do nothing: %s", m, got)
		}
	}
	d.Hear([]byte("not json"), hear)
	has(say(map[string]any{"t": "when", "when": "wifi"}), `"when":"wifi"`)
	has(say(map[string]any{"t": "seal", "on": false}), `"seal":false`)
	say(map[string]any{"t": "list", "company": "mullvad"})
	(<-later)()
	has(strings.Join(heard, "\n"), `"what":"nolist"`)
	has(say(map[string]any{"t": "quit"}), `"state":"closing"`, `"state":"off"`, `{"list":[],"t":"files"}`) // it was held in memory only
}
