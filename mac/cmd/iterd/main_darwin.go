// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// iterd is Iter's helper on a Mac: the program that owns the tunnel, run by the Mac itself as its administrator (launchd), from the moment
// the Mac starts. One loop, in which everything happens in order. Iter's window speaks with it through a socket (internal/sock), in the
// messages of docs/HOST.md. While Iter is off, the helper sleeps, and nothing on the Mac is changed.
//
//	app.iter.tunnel            the helper
//	app.iter.tunnel uninstall  takes Iter off this Mac (pkg/uninstall.sh)
package main

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/device"

	"iter/internal/brain"
	"iter/internal/desk"
	"iter/internal/hall"
	"iter/internal/keep"
	"iter/internal/relays"
	"iter/mac/internal/machine"
	"iter/mac/internal/road"
	"iter/mac/internal/seal"
	"iter/mac/internal/setup"
	"iter/mac/internal/sock"
)

func main() {
	if os.Geteuid() != 0 {
		os.Exit(1)
	}
	held := filepath.Join(setup.Dir, "held.json")
	if len(os.Args) == 2 && os.Args[1] == "uninstall" {
		log.SetOutput(io.Discard)
		setup.Stop()
		machine.New(held).Block.End() // what a helper that failed may have left
		setup.Uninstall()
		return
	}
	if err := os.MkdirAll(filepath.Join(setup.Dir, "Data"), 0o700); err != nil {
		os.Exit(1)
	}
	if err := os.Chmod(setup.Dir, 0o700); err != nil {
		os.Exit(1)
	}
	setup.Begin()
	m := machine.New(held)
	if loud(setup.Dir) {
		m.Log = device.NewLogger(device.LogLevelVerbose, "tunnel: ")
		m.Log.Verbosef, m.Log.Errorf = log.Printf, log.Printf
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	do := make(chan func(), 64)
	h := &hall.Hall{Caller: sock.Caller}
	s := &seal.Seal{Dir: setup.Dir}
	k := keep.Open(filepath.Join(setup.Dir, "Data"), s)
	guard := time.NewTimer(time.Hour) // looks after the block for as long as it stands
	guard.Stop()
	b := brain.New(m, k, func(st brain.Status) {
		log.Println("state:", st.State, st.Country, st.Err)
		h.All(desk.StateOf(st))
	})
	ask := false // the Mac would tell the window the name of its Wi-Fi network if the person allowed it
	named := func(x any) any {
		if w, ok := x.(map[string]any); ok && w["t"] == "wifi" {
			w["ask"] = ask && w["name"] == "" && b.Net().Wifi
		}
		return x
	}
	all := func(x any) { h.All(named(x)) }
	d := &desk.Desk{Brain: b, Keep: k, Platform: "mac", Can: map[string]bool{"tray": true, "dot": false}, All: all, Later: func(f func()) { do <- f },
		Read: relays.Read, Changed: func() {}}
	asked, told, since := "", "", time.Time{} // the network whose name the window was asked for, the one it has answered for, and when that was
	look := func() {
		n := m.Look()
		if n.Wifi && n.Name == "" && told != n.ID { // Iter does not connect by itself on a person's own network, so it waits a little to hear which one this is
			if asked != n.ID {
				asked, since = n.ID, time.Now()
				h.All(map[string]any{"t": "ssid"})
			}
			n.Internet = time.Since(since) > 5*time.Second
		}
		if n != b.Net() {
			log.Printf("network %s: wifi %v, named %v, internet %v", n.ID, n.Wifi, n.Name != "", n.Internet)
			b.Network(n)
			all(d.Wifi())
		}
	}
	h.Hear = func(line []byte, answer func(any)) {
		do <- func() {
			var w struct {
				T    string `json:"t"`
				Name string `json:"name"`
				Ask  bool   `json:"ask"`
			}
			if json.Unmarshal(line, &w) == nil && w.T == "ssid" { // the window's own word about the network
				m.Named(w.Name)
				told = m.Look().ID
				if look(); w.Ask != ask {
					ask = w.Ask
					all(d.Wifi())
				}
				return
			}
			d.Hear(line, func(x any) { answer(named(x)) })
		}
	}
	look()
	if m.Running() {
		log.Println("an earlier Iter held the Mac: taken over")
		b.Adopt()
	}
	l, err := sock.Listen()
	if err != nil {
		log.Println("socket:", err)
		b.Leave()
		os.Exit(2)
	}
	go h.Serve(l)
	log.Println("key:", s.File(), s.Ready())

	changed, gone := make(chan struct{}, 1), make(chan struct{}, 1)
	if err := road.Watch(note(changed)); err != nil {
		log.Println("watch:", err)
	}
	if err := apps(note(gone)); err != nil {
		log.Println("watch:", err)
	}
	tick, again, wait := time.NewTimer(time.Second), time.NewTimer(3*time.Second), 3*time.Second // what a new network is, is known only little by little
	leave, guarded := time.NewTimer(time.Minute), false
	for {
		select {
		case f := <-do:
			f()
		case <-tick.C:
		case <-guard.C:
			guarded = false
		case <-changed:
			m.Changed()
			wait = 700 * time.Millisecond
			again.Reset(wait)
		case <-again.C:
			m.Changed()
			look()
			if wait *= 2; wait < 45*time.Second {
				again.Reset(wait)
			}
		case <-gone:
			leave.Reset(time.Minute) // an installer takes the older window away before it puts the newer one there
		case <-leave.C:
			if setup.Gone() {
				log.Println("Iter was taken off this Mac")
				b.Leave()
				h.Close()
				setup.Uninstall()
			}
		case <-stop:
			_ = l.Close()
			if m.Block.On() {
				if setup.Stays() {
					log.Println("a newer helper comes: the internet stays held")
					return
				}
				if !setup.Leaves() { // if the Mac is being shut down, what still runs is gone before the internet is let go
					time.Sleep(2 * time.Second)
				}
			}
			b.Leave()
			time.Sleep(50 * time.Millisecond)
			h.Close()
			return
		}
		if next := b.Tick(); next > 0 {
			tick.Reset(next)
		} else {
			tick.Stop()
		}
		if m.Block.On() && !guarded {
			if next := m.Block.Look(); next > 0 {
				guard.Reset(next)
				guarded = true
			}
		}
	}
}

// note gives a function that leaves a word where the loop finds it, however often it is called.
func note(c chan struct{}) func() {
	return func() {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// apps calls changed whenever something is put among the Mac's applications, or taken from them.
func apps(changed func()) error {
	dir, err := unix.Open("/Applications", unix.O_EVTONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	q, err := unix.Kqueue()
	if err != nil {
		_ = unix.Close(dir)
		return err
	}
	unix.CloseOnExec(q)
	want := []unix.Kevent_t{{Ident: uint64(dir), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE}}
	if _, err := unix.Kevent(q, want, nil, nil); err != nil {
		_ = unix.Close(q)
		_ = unix.Close(dir)
		return err
	}
	go func() {
		got := make([]unix.Kevent_t, 1)
		for {
			if n, err := unix.Kevent(q, nil, got, nil); err != nil && err != unix.EINTR {
				return
			} else if n > 0 {
				changed()
			}
		}
	}()
	return nil
}

// loud says whether the helper should write down what it does: only where a test has put a file named "diagnose" in Iter's folder. No
// released copy has it, and without it nothing is written.
func loud(dir string) bool {
	log.SetOutput(io.Discard)
	if _, err := os.Stat(filepath.Join(dir, "diagnose")); err != nil {
		return false
	}
	f, err := os.OpenFile(filepath.Join(dir, "iterd.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	log.SetOutput(f)
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	return true
}
