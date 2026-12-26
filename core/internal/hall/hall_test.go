// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package hall

import (
	"bufio"
	"errors"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestWindows(t *testing.T) {
	at := filepath.Join(t.TempDir(), "h")
	l, err := net.Listen("unix", at)
	if err != nil {
		t.Fatal(err)
	}
	var refuse atomic.Bool
	left := make(chan bool, 4)
	h := &Hall{Caller: func(net.Conn) error {
		if refuse.Load() {
			return errors.New("not today")
		}
		return nil
	}, Hear: func(line []byte, answer func(any)) { answer(map[string]string{"heard": string(line)}) }, Left: func() { left <- true }}
	done := make(chan bool)
	go func() { h.Serve(l); done <- true }()

	dial := func() (net.Conn, *bufio.Reader) {
		c, err := net.Dial("unix", at)
		if err != nil {
			t.Fatal(err)
		}
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		return c, bufio.NewReader(c)
	}
	a, ra := dial()
	b, rb := dial()
	_, _ = a.Write([]byte("one\n"))
	if s, err := ra.ReadString('\n'); s != `{"heard":"one"}`+"\n" {
		t.Fatal(s, err)
	}
	_, _ = b.Write([]byte("two\n"))
	if s, err := rb.ReadString('\n'); s != `{"heard":"two"}`+"\n" {
		t.Fatal(s, err)
	}
	if h.Open() != 2 {
		t.Fatal(h.Open())
	}
	h.All(1)
	for _, r := range []*bufio.Reader{ra, rb} {
		if s, err := r.ReadString('\n'); s != "1\n" {
			t.Fatal(s, err)
		}
	}
	_ = a.Close()
	<-left
	if h.Open() != 1 {
		t.Fatal(h.Open())
	}
	refuse.Store(true) // the next one who calls
	c, rc := dial()
	if s, err := rc.ReadString('\n'); err == nil {
		t.Fatal("a stranger was answered:", s)
	}
	_ = c.Close()
	h.Close()
	if s, err := rb.ReadString('\n'); err == nil {
		t.Fatal("still open:", s)
	}
	_ = l.Close()
	<-done
}
