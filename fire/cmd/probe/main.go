//go:build linux

// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// The probe is an ordinary app as far as Android can tell: it runs inside the emulator with an app's number, not Iter's, and tries all
// the while to get out. It is told by the trial (fire/trial/trial.py), line by line, what should be so, and says what it has seen.
// It is never shipped.
//
//	held / gap / free      from now on nothing may get out / something may, and is counted apart / everything may
//	counts                 what has been counted
//	word ADDRESS WORDS     sends words to a port (UDP) and gives the answer
//	call ADDRESS [CARD]    calls a port (TCP), if need be from one network card, and gives what was said there
//	name SERVER NAME       asks a name server for a name
//	run COMMAND            runs one of Android's own commands, as the same app
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	far   = "1.1.1.1:443" // a real site: the made-up server refuses it, the internet answers
	names = "8.8.8.8:53"  // a real name server: the made-up one answers in its place, and always with the same address
	made  = "203.0.113.77"
)

type count struct {
	Tries int      `json:"tries"`
	Out   int      `json:"out"`
	First int64    `json:"first"` // when something got out, in milliseconds from the moment this count began
	Last  int64    `json:"last"`
	How   []string `json:"how,omitempty"`
}

type watch struct {
	mu   sync.Mutex
	mode string
	from time.Time
	all  map[string]*count
	n    int
}

func (w *watch) set(mode string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.mode, w.from = mode, time.Now()
	if mode == "gap" || w.all[mode] == nil {
		w.all[mode] = &count{}
	}
}

func (w *watch) now() (string, time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.mode, w.from
}

// try counts one try, if the same thing should have been so from its beginning to its end.
func (w *watch) try(what string, f func() bool) {
	mode, from := w.now()
	at := time.Now()
	out := f()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.mode != mode || w.from != from {
		return
	}
	c := w.all[mode]
	c.Tries++
	if out {
		c.Out++
		ms := time.Since(from).Milliseconds()
		if c.Out == 1 {
			c.First = ms
		}
		c.Last = ms
		if len(c.How) < 12 {
			c.How = append(c.How, fmt.Sprintf("%s, begun at %d ms", what, at.Sub(from).Milliseconds()))
		}
	}
}

func (w *watch) run() {
	for {
		w.mu.Lock()
		w.n++
		n := w.n
		w.mu.Unlock()
		go w.try("a call", func() bool { _, err := call(far, "", 900*time.Millisecond); return err == nil })
		go w.try("a name", func() bool {
			a, err := name(names, fmt.Sprintf("n%d.iter-trial.example", n), 900*time.Millisecond)
			return err == nil && a != made
		})
		if mode, _ := w.now(); mode == "free" {
			time.Sleep(time.Second)
		} else {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func call(to, card string, limit time.Duration) (string, error) {
	d := net.Dialer{Timeout: limit}
	if card != "" {
		d.Control = func(_, _ string, c syscall.RawConn) error {
			var err error
			if e := c.Control(func(fd uintptr) {
				err = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, card)
			}); e != nil {
				return e
			}
			return err
		}
	}
	c, err := d.DialContext(context.Background(), "tcp", to)
	if err != nil {
		return "", err
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	b := make([]byte, 64)
	n, _ := c.Read(b)
	return "reached " + string(b[:n]), nil
}

func tell(to string, b []byte, limit time.Duration) ([]byte, error) {
	c, err := net.Dial("udp", to)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	buf := make([]byte, 4096)
	for end := time.Now().Add(limit); ; {
		if _, err = c.Write(b); err == nil {
			_ = c.SetReadDeadline(time.Now().Add(min(limit, 700*time.Millisecond)))
			var n int
			if n, err = c.Read(buf); err == nil {
				return buf[:n], nil
			}
		}
		if time.Now().After(end) {
			return nil, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// name asks one server for one name, and gives the first address of the answer.
func name(server, host string, limit time.Duration) (string, error) {
	q := []byte{0x17, 0x2a, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, p := range strings.Split(host, ".") {
		q = append(append(q, byte(len(p))), p...)
	}
	q = append(q, 0, 0, 1, 0, 1)
	a, err := tell(server, q, limit)
	if err != nil {
		return "", err
	}
	if len(a) >= len(q)+16 && a[7] > 0 && a[len(q)+3] == 1 {
		return netip.AddrFrom4([4]byte(a[len(q)+12:])).String(), nil
	}
	return fmt.Sprintf("answer %d, no address", a[3]&15), nil
}

func main() {
	if len(os.Args) == 2 && syscall.Getuid() == 0 { // the number of an app, and the group that may use the network
		var n int
		if _, err := fmt.Sscan(os.Args[1], &n); err != nil {
			panic(err)
		}
		for _, err := range []error{syscall.Setgroups([]int{3003}), syscall.Setgid(n), syscall.Setuid(n)} {
			if err != nil {
				panic(err)
			}
		}
	}
	w := &watch{mode: "free", from: time.Now(), all: map[string]*count{"free": {}}}
	go w.run()
	say := func(x any) { b, _ := json.Marshal(x); fmt.Println(string(b)) }
	say(map[string]any{"uid": syscall.Getuid()})
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		f := strings.SplitN(in.Text(), " ", 3)
		f = append(f, "", "")
		var a string
		var err error
		switch f[0] {
		case "held", "gap", "free":
			w.set(f[0])
			say("so")
			continue
		case "counts":
			w.mu.Lock()
			say(w.all)
			w.mu.Unlock()
			continue
		case "word":
			var b []byte
			b, err = tell(f[1], []byte(f[2]), 3*time.Second)
			a = string(b)
		case "call":
			a, err = call(f[1], f[2], 3*time.Second)
		case "name":
			a, err = name(f[1], f[2], 3*time.Second)
		case "run":
			var b []byte
			b, _ = exec.Command("/system/bin/sh", "-c", strings.TrimSpace(f[1]+" "+f[2])).CombinedOutput()
			a = string(b)
		}
		if err != nil {
			say(map[string]any{"err": err.Error()})
		} else {
			say(map[string]any{"answer": a})
		}
	}
}
