// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"iter/windows/internal/machine"
)

const (
	anywhere  = "198.51.100.7" // addresses kept for examples: nobody is there, so only the made-up server can answer for them
	anywhere6 = "2001:db8::7"
	madeUp    = "203.0.113.77"
)

// look finds this computer's own address on its real network, and the name server of that network.
func (t *trial) look() error {
	c, err := net.Dial("udp4", "1.1.1.1:443") // nothing is sent
	if err != nil {
		return err
	}
	t.here = c.LocalAddr().(*net.UDPAddr).AddrPort().Addr().Unmap()
	_ = c.Close()
	all, err := winipcfg.GetAdaptersAddresses(windows.AF_UNSPEC, winipcfg.GAAFlagDefault)
	if err != nil {
		return err
	}
	for _, a := range all {
		for u := a.FirstUnicastAddress; u != nil; u = u.Next {
			if ip, ok := netip.AddrFromSlice(u.Address.IP()); ok && ip.Unmap() == t.here {
				for d := a.FirstDNSServerAddress; d != nil; d = d.Next {
					if ip, ok := netip.AddrFromSlice(d.Address.IP()); ok && ip.Unmap().Is4() {
						t.names = ip.Unmap()
						return nil
					}
				}
			}
		}
	}
	return errors.New("no name server")
}

func lookUp(name string) []string {
	ctx, done := context.WithTimeout(context.Background(), 8*time.Second)
	defer done()
	a, err := net.DefaultResolver.LookupHost(ctx, name)
	if err != nil {
		return []string{err.Error()}
	}
	return a
}

// end ends a service's process without warning, as a crash would.
func end(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(name)
	if err != nil {
		return err
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		return err
	}
	if st.ProcessId == 0 {
		return errors.New(name + " is not running")
	}
	out, err := exec.Command("taskkill", "/f", "/pid", strconv.Itoa(int(st.ProcessId))).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }

func run(dir string) {
	t := &trial{t0: time.Now()}
	defer func() {
		_, _ = monitor("stop")
		_ = machine.Stop(machine.Service, 10*time.Second)
		fmt.Printf("\n%d right, %d wrong\n", t.right, t.wrong)
		if t.wrong > 0 {
			os.Exit(1)
		}
	}()
	if err := t.look(); !t.ok(err == nil, "this computer is found on its network", err) {
		return
	}
	t.print("this computer is", t.here, "and asks names of", t.names)
	_, err := t.opened(20 * time.Second)
	if !t.ok(err == nil, "the internet is open before Iter begins", err) {
		return
	}
	fr, err := os.ReadFile(filepath.Join(dir, "FR.conf"))
	if !t.ok(err == nil, "the file for France is there", err) {
		return
	}
	server := regexp.MustCompile(`Endpoint = ([0-9.]+):`).FindSubmatch(fr)
	home := string(server[1]) + ":8007"

	t.join()
	go t.watch()

	// ---------- what the service says to a window that opens ----------
	m := t.mark()
	t.say(map[string]any{"t": "hello"})
	for _, x := range [][]string{{"device", `"platform":"win"`, `"sealed":true`, `"when":"press"`}, {"files", `"list":[]`}, {"wifi", `"own":[]`}, {"servers", `"company":"mullvad"`, `"US"`}, {"state", `"state":"off"`}} {
		s, _, ok := t.after(m, x[0], 4*time.Second, x[1:]...)
		t.ok(ok, "the service says how things are: "+x[0], s)
	}

	// ---------- files ----------
	load := func(company, country string, b []byte, want string) {
		m := t.mark()
		t.say(map[string]any{"t": "load", "company": company, "country": country, "text": base64.StdEncoding.EncodeToString(b)})
		s, _, ok := t.after(m, "said", 4*time.Second, `"what":"`+want+`"`)
		t.ok(ok, "a file for "+country+" ("+company+"): "+want, s)
	}
	for _, c := range []string{"FR", "US", "DE"} {
		b, _ := os.ReadFile(filepath.Join(dir, c+".conf"))
		load("own", c, b, "loaded")
	}
	load("own", "ES", []byte("this is not such a file"), "bad")
	load("own", "ES", []byte(strings.Replace(string(fr), "DNS = 10.99.0.1\n", "", 1)), "nodns")
	load("mullvad", "ES", fr, "other")

	// ---------- opening ----------
	connect := func(c string) int {
		m := t.mark()
		t.say(map[string]any{"t": "connect", "company": "own", "country": c})
		return m
	}
	arrive := func(m int, c string, limit time.Duration, what string) bool {
		s, took, ok := t.after(m, "state", limit, `"state":"on"`, `"country":"`+c+`"`)
		return t.ok(ok, what+", in "+seconds(took), s)
	}
	m = t.mark()
	t.say(map[string]any{"t": "connect", "company": "own", "country": "IT"})
	s, _, ok := t.after(m, "state", 4*time.Second, `"err":"err.nofile"`)
	t.ok(ok, "a country without a file: the service says so", s)

	before := t.gather(60)
	if !t.ok(len(before.many) > 40, fmt.Sprintf("%d connections to sites are open before Iter is", len(before.many))) {
		return
	}
	t.remember()
	m = connect("FR")
	_, _, ok = t.after(m, "state", 4*time.Second, `"state":"opening"`)
	t.ok(ok, "opening is said")
	err = t.blocked(8 * time.Second)
	if !t.ok(err == nil, "the internet is held while the tunnel opens", err) {
		return
	}
	t.held.Store(true)
	card := t.listen(dir)
	before.speak(40 * time.Second)
	if !arrive(m, "FR", 25*time.Second, "the tunnel to the first server is open") {
		return
	}

	// ---------- open: everything goes through it ----------
	through := func(port, what string) {
		s, err := word(anywhere+":7", "?", 6*time.Second)
		t.ok(s == "server "+port+" heard 10.99.0.2", what+" (IPv4)", s, err)
		s, err = word("["+anywhere6+"]:7", "?", 6*time.Second)
		t.ok(s == "server "+port+" heard fd99::2", what+" (IPv6)", s, err)
	}
	through("51820", "what this computer sends goes through the tunnel")
	names := lookUp("one.iter-trial.example")
	t.ok(slices.Contains(names, madeUp), "names are looked up through the tunnel", names)
	c, err := net.DialTimeout("tcp4", "1.1.1.1:443", 4*time.Second)
	if err == nil {
		_ = c.Close()
	}
	t.ok(errors.Is(err, windows.WSAECONNREFUSED), "a site is asked for through the tunnel, and the made-up server refuses it", err)
	heard, err := word(anywhere+":9", "?", 4*time.Second)
	t.ok(strings.Contains(heard, "one.iter-trial.example") && strings.Contains(heard, "1.1.1.1 port 443"), "the server has heard both", heard, err)
	err = t.call(3 * time.Second)
	t.ok(refused(err), "around the tunnel, a site is refused by this computer itself", err)
	_, err = ask(t.here, netip.AddrPortFrom(t.names, 53), "example.com", 2*time.Second)
	t.ok(err != nil, "around the tunnel, a question for a name has no answer (whether it left at all, the network card says below)", err)
	t.print("said to it:", err)
	atHome := func() error {
		c, err := net.DialTimeout("tcp", home, 3*time.Second)
		if err != nil {
			return err
		}
		defer c.Close()
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		b, _ := io.ReadAll(c)
		if string(b) != "at home" {
			return errors.New("it said: " + string(b))
		}
		return nil
	}
	err = atHome()
	t.ok(err == nil, "a device of the same network is reached beside the tunnel", err)

	// ---------- another country, and one that does not answer ----------
	arrive(connect("US"), "US", 25*time.Second, "moved to another country")
	through("51821", "and what is sent goes through the new one")
	m = connect("DE")
	s, took, ok := t.after(m, "state", 32*time.Second, `"state":"lost"`, `"err":"err.noanswer"`)
	t.ok(ok, "a country that does not answer: said after "+seconds(took)+", and the internet stays held", s)
	err = t.call(2 * time.Second)
	t.ok(refused(err), "nothing gets out meanwhile", err)
	arrive(connect("FR"), "FR", 25*time.Second, "back to the first")

	// ---------- the server goes silent ----------
	m = t.mark()
	s, err = word(anywhere+":8", "silent 27", 4*time.Second)
	t.ok(s == "yes", "the server is told to go silent", s, err)
	var asking atomic.Bool
	asking.Store(true)
	go func() {
		for asking.Load() {
			_, _ = word(anywhere+":7", "is somebody there, at the other end of this?", 300*time.Millisecond)
		}
	}()
	s, took, ok = t.after(m, "state", 40*time.Second, `"state":"lost"`)
	t.ok(ok, "a server that no longer answers is noticed in "+seconds(took), s)
	err = t.call(2 * time.Second)
	t.ok(refused(err), "and the internet is held", err)
	err = atHome()
	t.ok(err == nil, "the devices of the same network are still there", err)
	arrive(m, "FR", 45*time.Second, "it comes back by itself")
	asking.Store(false)

	// ---------- the programs end without warning ----------
	m = t.mark()
	err = end(machine.Tunnel)
	t.ok(err == nil, "the tunnel's process is ended by force", err)
	s, took, ok = t.after(m, "state", 6*time.Second, `"state":"lost"`)
	t.ok(ok, "it is noticed in "+seconds(took), s)
	arrive(m, "FR", 25*time.Second, "and opened again by itself")
	through("51820", "what is sent goes through it again")
	m = t.mark()
	err = end(machine.Service)
	t.ok(err == nil, "the service itself is ended by force", err)
	arrive(m, "FR", 30*time.Second, "Windows starts it again, and it finds its tunnel")
	through("51820", "which was there all the while")

	// ---------- off ----------
	before.said.Wait()
	t.print("of the", len(before.many), "connections from before, Windows itself ended", before.cut.Load())
	t.left(card)
	out, tries := t.out.Load(), t.tries.Load()
	t.ok(out == 0 && tries > 500, fmt.Sprintf("in all this time %d tries to get around the tunnel, and %d that did", tries, out))
	off := func(what string) {
		t.held.Store(false)
		m := t.mark()
		t.say(map[string]any{"t": "off"})
		s, _, ok := t.after(m, "state", 15*time.Second, `"state":"off"`)
		took, err := t.opened(12 * time.Second)
		t.ok(ok && err == nil, what+": the internet is there again "+seconds(took)+" later", s, err)
	}
	off("turned off")
	names = lookUp("one.one.one.one")
	t.ok(slices.Contains(names, "1.1.1.1"), "names are looked up as before", names)

	// ---------- a first opening that finds nobody lets go by itself ----------
	m = connect("DE")
	s, took, ok = t.after(m, "state", 32*time.Second, `"state":"off"`, `"err":"err.noanswer"`)
	t.ok(ok, "a first opening that finds nobody is given up after "+seconds(took), s)
	_, err = t.opened(8 * time.Second)
	t.ok(err == nil, "and the internet is there again", err)

	// ---------- by itself, at sign-in ----------
	m = t.mark()
	t.say(map[string]any{"t": "when", "when": "signin"})
	_, _, ok = t.after(m, "device", 4*time.Second, `"when":"signin"`)
	t.ok(ok, "the wish to connect at sign-in is kept")
	m = t.mark()
	t.say(map[string]any{"t": "here", "quiet": true})
	arrive(m, "FR", 25*time.Second, "at sign-in it connects by itself to the last country")
	t.held.Store(t.blocked(4*time.Second) == nil)
	t.held.Store(false)
	m = t.mark()
	t.say(map[string]any{"t": "quit"})
	s, _, ok = t.after(m, "state", 15*time.Second, `"state":"off"`)
	_, err = t.opened(12 * time.Second)
	t.ok(ok && err == nil, "quitting Iter closes the tunnel", s, err)

	// ---------- what is kept ----------
	data := filepath.Join(os.Getenv("ProgramFiles"), "Iter", "Data")
	kept, err := os.ReadDir(data)
	var list []string
	for _, e := range kept {
		b, _ := os.ReadFile(filepath.Join(data, e.Name()))
		list = append(list, fmt.Sprintf("%s (%d bytes)", e.Name(), len(b)))
		for _, line := range strings.Split(string(fr), "\n") {
			if k, v, ok := strings.Cut(line, " = "); ok && k == "PrivateKey" {
				t.ok(!strings.Contains(string(b), v), "the key is not to be read in "+e.Name())
			}
		}
	}
	t.print("kept:", strings.Join(list, ", "), err)
	m = t.mark()
	t.say(map[string]any{"t": "forget"})
	t.say(map[string]any{"t": "hello"})
	time.Sleep(time.Second)
}
