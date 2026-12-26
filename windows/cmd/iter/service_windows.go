// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/windows"

	"iter/internal/desk"
	"iter/windows/internal/machine"
	"iter/windows/internal/pipe"
	"iter/windows/internal/win"
)

// line is the way to the service. What is said on it is written in order, away from the window's thread.
type line struct {
	c    *os.File
	out  chan []byte
	done chan struct{}
	once sync.Once
}

func (l *line) raw(b []byte) {
	defer func() { _ = recover() }() // it was just closed: the service will be met again
	select {
	case l.out <- append(append([]byte{}, b...), '\n'):
	default:
	}
}

func (l *line) say(x any) {
	if b, err := json.Marshal(x); err == nil {
		l.raw(b)
	}
}

// finish waits, a moment, until everything said has been written.
func (l *line) finish() {
	l.once.Do(func() { close(l.out) })
	select {
	case <-l.done:
	case <-time.After(1500 * time.Millisecond):
	}
}

func (l *line) write() {
	defer close(l.done)
	for b := range l.out {
		if _, err := l.c.Write(b); err != nil {
			_ = l.c.Close()
			return
		}
	}
}

// speak keeps the way to the service open for as long as the window lives.
func (a *app) speak() {
	const soon, late = 80 * time.Millisecond, 3 * time.Second
	for wait := soon; ; {
		c, err := pipe.Dial()
		if err != nil {
			if !errors.Is(err, windows.ERROR_PIPE_BUSY) {
				err = machine.Wake(machine.Service)
				a.later(func() { a.missing = errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) })
			}
			time.Sleep(wait)
			wait = min(2*wait, late)
			continue
		}
		wait = soon
		l := &line{c: c, out: make(chan []byte, 64), done: make(chan struct{})}
		go l.write()
		a.later(func() { a.met(l) })
		in := bufio.NewScanner(c)
		in.Buffer(make([]byte, 4096), 1<<20)
		for in.Scan() {
			s := in.Text()
			a.later(func() { a.fromService(s) })
		}
		_ = c.Close()
		a.later(func() { a.parted(l) })
	}
}

func (a *app) met(l *line) {
	a.line, a.missing = l, false
	l.say(map[string]any{"t": "here", "quiet": a.quiet})
	a.quiet = false
	if a.alive {
		l.say(map[string]string{"t": "hello"})
	}
	if a.asked != nil {
		l.raw(a.asked)
		a.asked = nil
	}
}

func (a *app) parted(l *line) {
	l.once.Do(func() { close(l.out) })
	if a.line == l {
		a.line = nil
		win.Timer(a.w, timeWait, 7000) // it starts again by itself in a second or two
	}
}

// mend is when the person presses Connect and there is no service to hear it: Windows is asked to put it back.
func (a *app) mend(what []byte) {
	fail := func(err string) {
		a.asked = nil
		a.st = desk.State{T: "state", State: "off", Err: err}
		a.toPage(a.st)
	}
	exe, err := os.Executable()
	if err != nil {
		fail("err.other")
		return
	}
	if !a.missing {
		a.asked = what // it is starting: it will hear this as soon as it is there
		time.AfterFunc(9*time.Second, func() {
			a.later(func() {
				if a.asked != nil && a.line == nil {
					fail("err.other")
				}
			})
		})
		return
	}
	p, err := win.AsAdministrator(a.w, filepath.Join(filepath.Dir(exe), "IterTunnel.exe"), "/install "+a.book.Lang)
	if err != nil {
		fail(map[bool]string{true: "err.win", false: "err.other"}[errors.Is(err, win.ErrNo)])
		return
	}
	a.asked = what
	go func() {
		_, _ = windows.WaitForSingleObject(p, 60000)
		_ = windows.CloseHandle(p)
		time.Sleep(6 * time.Second)
		a.later(func() {
			if a.asked != nil && a.line == nil {
				fail("err.other")
			}
		})
	}()
}
