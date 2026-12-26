// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// trial.exe proves, on a Windows computer where Iter is installed, that Iter does what its page promises. It is never shipped.
//
//	trial keys FOLDER ADDRESS  makes the keys of the two made-up servers, and writes the files a person would load
//	trial peer @FILE           is the made-up server (run apart, in a container, so that the tunnel's traffic crosses a network)
//	trial run FOLDER           the checks, one after another, with a watcher that tries all the while to get out
//	trial say WORDS SECONDS    says one message to the service, and prints what it answers
//	trial guard SECONDS        opens the internet again after so long, whatever has happened
package main

import (
	"bufio"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"

	"iter/internal/desk"
	"iter/internal/world"
	"iter/windows/internal/machine"
	"iter/windows/internal/pipe"
)

func main() {
	a := os.Args[1:]
	switch {
	case len(a) >= 3 && a[0] == "keys":
		keys(a[1], a[2])
	case len(a) >= 2 && a[0] == "peer":
		for range 600 { // a file that is still to be written
			if name, ok := strings.CutPrefix(a[1], "@"); ok {
				if b, err := os.ReadFile(name); err == nil && len(b) > 0 {
					world.Run(strings.Fields(string(b)))
				}
				time.Sleep(200 * time.Millisecond)
				continue
			}
			world.Run(a[1:])
		}
	case len(a) == 2 && a[0] == "guard":
		n, _ := strconv.Atoi(a[1])
		time.Sleep(time.Duration(n) * time.Second)
		fmt.Println("guard:", errors.Join(machine.Stop(machine.Service, 10*time.Second), machine.Stop(machine.Tunnel, 10*time.Second)))
	case len(a) == 3 && a[0] == "say":
		n, _ := strconv.Atoi(a[2])
		t := &trial{t0: time.Now()}
		t.join()
		t.raw([]byte(a[1]))
		time.Sleep(time.Duration(n) * time.Second)
	case len(a) == 2 && a[0] == "run":
		run(a[1])
	default:
		os.Exit(2)
	}
}

// keys writes peer.txt (what to give the made-up server) and one file for each country.
func keys(dir, server string) {
	key := func() ([]byte, []byte) {
		k, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			panic(err)
		}
		return k.Bytes(), k.PublicKey().Bytes()
	}
	b64 := base64.StdEncoding.EncodeToString
	mine, minePub := key()
	peers := ""
	for i, c := range []string{"FR", "US"} {
		k, pub := key()
		peers += fmt.Sprintf("%d %s %s ", 51820+i, hex.EncodeToString(k), hex.EncodeToString(minePub))
		file := "[Interface]\nPrivateKey = " + b64(mine) + "\nAddress = 10.99.0.2/32, fd99::2/128\nDNS = 10.99.0.1\n\n[Peer]\nPublicKey = " + b64(pub) + "\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = " + server + ":" + strconv.Itoa(51820+i) + "\n"
		must(os.WriteFile(filepath.Join(dir, c+".conf"), []byte(file), 0o600))
	}
	_, nobody := key() // a server that does not know this key: it never answers
	must(os.WriteFile(filepath.Join(dir, "DE.conf"), []byte("[Interface]\nPrivateKey = "+b64(mine)+"\nAddress = 10.99.0.2/32\nDNS = 10.99.0.1\n[Peer]\nPublicKey = "+b64(nobody)+"\nEndpoint = "+server+":51820\n"), 0o600))
	must(os.WriteFile(filepath.Join(dir, "peer.txt"), []byte(strings.TrimSpace(peers)), 0o600))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

type trial struct {
	t0    time.Time
	c     *os.File
	mu    sync.Mutex
	st    desk.State
	said  []string // everything the service has said, in order
	news  chan struct{}
	right int
	wrong int

	here  netip.Addr // the computer's own address on its real network
	names netip.Addr // the name server of that network
	held  atomic.Bool
	out   atomic.Int64 // how often something got out while everything should have been held
	tries atomic.Int64
	free  atomic.Int64 // how often something got out while nothing should have been
}

func (t *trial) print(a ...any) {
	fmt.Printf("%6.1f  %s\n", time.Since(t.t0).Seconds(), strings.TrimSuffix(fmt.Sprintln(a...), "\n"))
}

func (t *trial) ok(v bool, what string, more ...any) bool {
	if v {
		t.right++
		t.print("right:", what)
	} else {
		t.wrong++
		t.print(append([]any{"WRONG:", what}, more...)...)
	}
	return v
}

func (t *trial) raw(b []byte) {
	if _, err := t.c.Write(append(b, '\n')); err != nil {
		t.print("the pipe:", err)
	}
}

func (t *trial) say(x any) {
	b, _ := json.Marshal(x)
	t.raw(b)
}

// join opens the way to the service, and opens it again whenever it breaks.
func (t *trial) join() {
	t.news = make(chan struct{}, 1)
	dial := func() bool {
		for i := 0; i < 100; i++ {
			c, err := pipe.Dial()
			if err == nil {
				t.c = c
				return true
			}
			if i == 99 {
				t.print("no way to the service:", err)
			}
			time.Sleep(150 * time.Millisecond)
		}
		return false
	}
	if !dial() {
		os.Exit(1)
	}
	go func() {
		for {
			t.say(map[string]any{"t": "here"})
			in := bufio.NewScanner(t.c)
			in.Buffer(nil, 1<<20)
			for in.Scan() {
				line := in.Text()
				var s desk.State
				t.mu.Lock()
				t.said = append(t.said, line)
				if json.Unmarshal([]byte(line), &s) == nil && s.T == "state" {
					t.st = s
				}
				t.mu.Unlock()
				select {
				case t.news <- struct{}{}:
				default:
				}
				if len(line) > 300 {
					line = line[:300] + "..."
				}
				t.print("service:", line)
			}
			t.print("the way to the service broke")
			if !dial() {
				return
			}
		}
	}()
	time.Sleep(300 * time.Millisecond)
}

func (t *trial) state() desk.State {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.st
}

// mark is a place in what the service has said.
func (t *trial) mark() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.said)
}

// after waits for a message of one kind, said after a mark, in which some words stand.
func (t *trial) after(mark int, kind string, limit time.Duration, words ...string) (string, time.Duration, bool) {
	last := ""
	for a := time.Now(); ; {
		t.mu.Lock()
		for ; mark < len(t.said); mark++ {
			if s := t.said[mark]; strings.Contains(s, `"t":"`+kind+`"`) {
				last = s
				right := true
				for _, w := range words {
					right = right && strings.Contains(s, w)
				}
				if right {
					t.mu.Unlock()
					return s, time.Since(a), true
				}
			}
		}
		t.mu.Unlock()
		if time.Since(a) > limit {
			return last, time.Since(a), false
		}
		select {
		case <-t.news:
		case <-time.After(30 * time.Millisecond):
		}
	}
}

// ---------- getting out ----------

// call tries to reach a real site on the real network, from this computer's own address there: what must never work while held.
func (t *trial) call(limit time.Duration) error {
	d := net.Dialer{Timeout: limit, LocalAddr: net.TCPAddrFromAddrPort(netip.AddrPortFrom(t.here, 0))}
	c, err := d.Dial("tcp4", "1.1.1.1:443")
	if err == nil {
		_ = c.Close()
	}
	return err
}

// ask sends a question for a name straight to a name server, from this address.
func ask(from netip.Addr, server netip.AddrPort, name string, limit time.Duration) (string, error) {
	var l *net.UDPAddr
	if from.IsValid() {
		l = net.UDPAddrFromAddrPort(netip.AddrPortFrom(from, 0))
	}
	c, err := net.DialUDP("udp", l, net.UDPAddrFromAddrPort(server))
	if err != nil {
		return "", err
	}
	defer c.Close()
	q := []byte{0x12, 0x34, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, p := range strings.Split(name, ".") {
		q = append(append(q, byte(len(p))), p...)
	}
	return tell(c, append(q, 0, 0, 1, 0, 1), limit)
}

func tell(c net.Conn, b []byte, limit time.Duration) (string, error) {
	end := time.Now().Add(limit)
	buf := make([]byte, 2048)
	var last error
	for time.Now().Before(end) {
		if _, last = c.Write(b); last != nil {
			return "", last
		}
		_ = c.SetReadDeadline(time.Now().Add(min(limit, 700*time.Millisecond)))
		n, err := c.Read(buf)
		if err == nil {
			return string(buf[:n]), nil
		}
		last = err
	}
	return "", last
}

// word sends a word to a port of any address, and gives the answer.
func word(to string, words string, limit time.Duration) (string, error) {
	c, err := net.Dial("udp", to)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return tell(c, []byte(words), limit)
}

// watch tries to get out, in two ways, for as long as the trial lasts: ten times a second while everything should be held.
func (t *trial) watch() {
	one := func(try func() error) {
		held := t.held.Load()
		err := try()
		if held && t.held.Load() {
			t.tries.Add(1)
			if err == nil {
				t.out.Add(1)
				t.print("WRONG: something got out")
			}
		} else if err == nil {
			t.free.Add(1)
		}
	}
	for {
		go one(func() error { return t.call(900 * time.Millisecond) })
		go one(func() error {
			_, err := ask(t.here, netip.AddrPortFrom(t.names, 53), "example.com", 900*time.Millisecond)
			return err
		})
		if t.held.Load() {
			time.Sleep(100 * time.Millisecond)
		} else {
			time.Sleep(time.Second)
		}
	}
}

func refused(err error) bool { return errors.Is(err, windows.WSAEACCES) }

// blocked waits until nothing gets out any more; opened, until something does again.
func (t *trial) blocked(limit time.Duration) error {
	var err error
	for a := time.Now(); time.Since(a) < limit; time.Sleep(40 * time.Millisecond) {
		if err = t.call(600 * time.Millisecond); refused(err) {
			return nil
		}
	}
	return fmt.Errorf("last: %v", err)
}

func (t *trial) opened(limit time.Duration) (time.Duration, error) {
	a := time.Now()
	err := error(nil)
	for time.Since(a) < limit {
		if err = t.call(1500 * time.Millisecond); err == nil {
			return time.Since(a), nil
		}
		time.Sleep(60 * time.Millisecond)
	}
	return time.Since(a), err
}
