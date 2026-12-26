// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package serve is the service that owns the tunnel: one loop, in which everything happens in order.
package serve

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/svc"

	"iter/internal/brain"
	"iter/internal/desk"
	"iter/internal/hall"
	"iter/internal/keep"
	"iter/internal/relays"
	"iter/windows/internal/machine"
	"iter/windows/internal/pipe"
)

const signedIn = 5 // WTS_SESSION_LOGON

// Service is Iter's service.
type Service struct {
	Dir string // the folder of the program
}

// Execute runs until Windows says stop.
func (s *Service) Execute(_ []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	do := make(chan func(), 32)
	dir := filepath.Join(s.Dir, "Data")
	if err := machine.Folder(dir); err != nil {
		log.Println("folder:", err)
		return true, 1
	}
	h := &hall.Hall{Caller: pipe.Caller}
	m := &machine.Machine{}
	k := keep.Open(dir, machine.Seal{})
	b := brain.New(m, k, func(st brain.Status) {
		log.Println("state:", st.State, st.Country, st.Err)
		h.All(desk.StateOf(st))
	})
	d := &desk.Desk{Brain: b, Keep: k, Platform: "win", Can: map[string]bool{"tray": true, "dot": true}, All: h.All, Later: func(f func()) { do <- f }, Read: relays.Read, Changed: func() {}}
	h.Hear = func(line []byte, answer func(any)) { do <- func() { d.Hear(line, answer) } }
	l, err := pipe.Listen()
	if err != nil {
		log.Println("pipe:", err)
		return true, 2
	}
	go h.Serve(l)

	changed := make(chan struct{}, 1)
	if err := machine.Watch(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}); err != nil {
		log.Println("watch:", err)
	}
	look := func() {
		if n := machine.Networks(); n != b.Net() {
			log.Printf("network: wifi %v, internet %v", n.Wifi, n.Internet)
			b.Network(n)
			h.All(d.Wifi())
		}
	}
	look()
	if m.Running() {
		b.Adopt()
	}

	const accepts = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptSessionChange
	changes <- svc.Status{State: svc.Running, Accepts: accepts}
	tick := time.NewTimer(time.Second)
	again, wait := time.NewTimer(3*time.Second), 3*time.Second // Windows takes a while to know whether a new network reaches the internet
	for {
		select {
		case f := <-do:
			f()
		case <-tick.C:
		case <-changed:
			wait = 700 * time.Millisecond
			again.Reset(wait)
		case <-again.C:
			look()
			if wait *= 2; wait < 45*time.Second {
				again.Reset(wait)
			}
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.SessionChange:
				if c.EventType == signedIn {
					look()
					b.SignIn()
				}
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending, WaitHint: 20000}
				_ = l.Close()
				b.Leave()
				time.Sleep(50 * time.Millisecond)
				h.Close()
				return false, 0
			}
		}
		if next := b.Tick(); next > 0 {
			tick.Reset(next)
		} else {
			tick.Stop()
		}
	}
}

// Loud says whether the programs should write down what they do: only where a test has put a file named "diagnose" in the folder. No
// released copy has it, and without it nothing is written.
func Loud(dir, name string) bool {
	log.SetOutput(io.Discard)
	if _, err := os.Stat(filepath.Join(dir, "Data", "diagnose")); err != nil {
		return false
	}
	f, err := os.OpenFile(filepath.Join(dir, "Data", name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	log.SetOutput(f)
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	return true
}
