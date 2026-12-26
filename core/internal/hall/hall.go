// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package hall is where Iter's windows speak with the program that owns the tunnel: JSON, one message a line, over whatever joins the two
// on this computer.
package hall

import (
	"bufio"
	"encoding/json"
	"errors"
	"log"
	"net"
	"sync"
	"time"

	"iter/internal/wgfile"
)

const most = 16 // windows at one time

// Hall holds the windows that are open.
type Hall struct {
	Caller func(net.Conn) error                // whether the one who calls may speak at all
	Hear   func(line []byte, answer func(any)) // called for each line, one after another for one window
	Left   func()                              // a window has gone (may be nil)

	mu   sync.Mutex
	open map[*window]bool
	done bool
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

// All says something to every window.
func (h *Hall) All(x any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for w := range h.open {
		w.say(x)
	}
}

// Open says how many windows are open.
func (h *Hall) Open() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.open)
}

// Close shows everyone out.
func (h *Hall) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.done = true
	for w := range h.open {
		w.end()
	}
}

// Serve lets windows in until the listener is closed.
func (h *Hall) Serve(l net.Listener) {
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
		go h.serve(c)
	}
}

func (h *Hall) serve(c net.Conn) {
	w := &window{c: c, out: make(chan []byte, 64)}
	defer w.end()
	if err := h.Caller(c); err != nil {
		log.Println("refused:", err)
		return
	}
	h.mu.Lock()
	if h.done || len(h.open) >= most {
		h.mu.Unlock()
		return
	}
	if h.open == nil {
		h.open = map[*window]bool{}
	}
	h.open[w] = true
	h.mu.Unlock()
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
		h.Hear(append([]byte{}, in.Bytes()...), w.say)
	}
	close(gone)
	h.mu.Lock()
	delete(h.open, w)
	h.mu.Unlock()
	if h.Left != nil {
		h.Left()
	}
}
