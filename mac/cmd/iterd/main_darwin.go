// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// iterd is Iter's helper on a Mac: the program that owns the tunnel, run by the Mac itself as its administrator (launchd), from the moment
// the Mac starts. One loop, in which everything happens in order. Iter's window speaks with it through a socket (internal/sock), in the
// messages of docs/HOST.md.
package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"golang.zx2c4.com/wireguard/device"

	"iter/internal/brain"
	"iter/internal/desk"
	"iter/internal/hall"
	"iter/internal/keep"
	"iter/internal/relays"
	"iter/mac/internal/machine"
	"iter/mac/internal/seal"
	"iter/mac/internal/sock"
)

// Dir is Iter's own folder, which only the administrator reads.
const Dir = "/Library/Application Support/Iter"

func main() {
	if err := machine.Folder(Dir); err != nil {
		os.Exit(1)
	}
	loud := quiet(Dir)
	m := &machine.Machine{Dir: Dir}
	if loud {
		m.Log = device.NewLogger(device.LogLevelVerbose, "tunnel: ")
	}
	do := make(chan func(), 64)
	h := &hall.Hall{Caller: sock.Caller}
	s := &seal.Seal{Dir: Dir}
	if err := os.MkdirAll(filepath.Join(Dir, "Data"), 0o700); err != nil {
		log.Println("folder:", err)
	}
	k := keep.Open(filepath.Join(Dir, "Data"), s)
	b := brain.New(m, k, func(st brain.Status) {
		log.Println("state:", st.State, st.Country, st.Err)
		h.All(desk.StateOf(st))
	})
	changed := make(chan struct{}, 1)
	poke := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	d := &desk.Desk{Brain: b, Keep: k, Platform: "mac", Can: map[string]bool{"tray": true}, All: h.All, Later: func(f func()) { do <- f },
		Read: relays.Read, Changed: poke}
	h.Hear = func(line []byte, answer func(any)) { do <- func() { d.Hear(line, answer) } }
	l, err := sock.Listen()
	if err != nil {
		log.Println("socket:", err)
		os.Exit(2)
	}
	go h.Serve(l)
	if err := machine.Watch(poke); err != nil {
		log.Println("watch:", err)
	}
	look := func() {
		if m.Keep() {
			log.Println("the way out has moved")
		}
		if n := m.Networks(); n != b.Net() {
			log.Printf("network: wifi %v, internet %v", n.Wifi, n.Internet)
			b.Network(n)
			h.All(d.Wifi())
		}
	}
	look()
	if m.Running() {
		log.Println("an earlier Iter held the Mac: taken over")
		b.Adopt()
	}
	log.Println("key:", s.File(), s.Ready())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	tick := time.NewTimer(time.Second)
	again, wait := time.NewTimer(3*time.Second), 3*time.Second
	for {
		select {
		case f := <-do:
			f()
		case <-tick.C:
		case <-changed:
			look()
			wait = 700 * time.Millisecond
			again.Reset(wait)
		case <-again.C:
			look()
			if wait *= 2; wait < 45*time.Second {
				again.Reset(wait)
			}
		case <-stop:
			_ = l.Close()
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
	}
}

// quiet says whether the helper should write down what it does: only where a test has put a file named "diagnose" in Iter's folder. No
// released copy has it, and without it nothing is written.
func quiet(dir string) bool {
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
