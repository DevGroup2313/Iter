// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package serve is the service that owns the tunnel: one loop, in which everything happens in order.
package serve

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/windows/svc"

	"iter/internal/brain"
	"iter/internal/desk"
	"iter/internal/keep"
	"iter/internal/machine"
	"iter/internal/pipe"
	"iter/internal/relays"
	"iter/internal/wgfile"
)

const signedIn = 5 // WTS_SESSION_LOGON

// Service is Iter's service.
type Service struct {
	Dir string // the folder of the program

	do      chan func()
	windows map[*window]bool
	mu      sync.Mutex
}

type window struct {
	c    net.Conn
	out  chan []byte
	once sync.Once
}

func (w *window) end() { w.once.Do(func() { _ = w.c.Close() }) }

func (w *window) say(x any) {
	b, err := json.Marshal(x)
	if err != nil {
		return
	}
	select {
	case w.out <- append(b, '\n'):
	default:
		w.end() // it no longer listens
	}
}

// Execute runs until Windows says stop.
func (s *Service) Execute(_ []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	s.do, s.windows = make(chan func(), 32), map[*window]bool{}
	dir := filepath.Join(s.Dir, "Data")
	if err := machine.Folder(dir); err != nil {
		log.Println("folder:", err)
		return true, 1
	}
	m := &machine.Machine{}
	k := keep.Open(dir, machine.Seal{})
	b := brain.New(m, k, func(st brain.Status) {
		log.Println("state:", st.State, st.Country, st.Err)
		s.all(desk.StateOf(st))
	})
	d := &desk.Desk{Brain: b, Keep: k, Platform: "win", All: s.all, Later: func(f func()) { s.do <- f }, Read: read, Changed: func() {}}
	l, err := pipe.Listen()
	if err != nil {
		log.Println("pipe:", err)
		return true, 2
	}
	go s.accept(l, d)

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
			s.all(d.Wifi())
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
		case f := <-s.do:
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
				s.mu.Lock()
				for w := range s.windows {
					w.end()
				}
				s.mu.Unlock()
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

func (s *Service) all(x any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for w := range s.windows {
		w.say(x)
	}
}

func (s *Service) accept(l net.Listener, d *desk.Desk) {
	for {
		c, err := l.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			log.Println("accept:", err)
			time.Sleep(200 * time.Millisecond)
			continue
		}
		go s.serve(c, d)
	}
}

func (s *Service) serve(c net.Conn, d *desk.Desk) {
	w := &window{c: c, out: make(chan []byte, 64)}
	defer w.end()
	if err := pipe.Caller(c); err != nil {
		log.Println("refused:", err)
		return
	}
	s.mu.Lock()
	if len(s.windows) >= 16 {
		s.mu.Unlock()
		return
	}
	s.windows[w] = true
	s.mu.Unlock()
	gone := make(chan struct{})
	go func() {
		for {
			select {
			case b := <-w.out:
				if _, err := c.Write(b); err != nil {
					w.end()
					return
				}
			case <-gone:
				return
			}
		}
	}()
	in := bufio.NewScanner(c)
	in.Buffer(make([]byte, 4096), 2*wgfile.Limit)
	for in.Scan() {
		line := append([]byte{}, in.Bytes()...)
		s.do <- func() { d.Hear(line, w.say) }
	}
	close(gone)
	s.mu.Lock()
	delete(s.windows, w)
	s.mu.Unlock()
}

// read asks Mullvad for its public list of servers. Nothing about the person or this computer goes with the question.
func read() (relays.List, error) {
	ctx, done := context.WithTimeout(context.Background(), 25*time.Second)
	defer done()
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, relays.Address, nil)
	if err != nil {
		return relays.List{}, err
	}
	q.Header.Set("User-Agent", "Iter")
	a, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(q)
	if err != nil {
		return relays.List{}, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return relays.List{}, errors.New(a.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(a.Body, 8<<20))
	if err != nil {
		return relays.List{}, err
	}
	return relays.Published(raw, time.Now().Format("2006-01-02"))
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
