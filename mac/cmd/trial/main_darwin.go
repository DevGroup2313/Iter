// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// trial proves, on a Mac where Iter was just installed, that Iter does what its page promises there. It is never shipped.
//
//	trial keys FOLDER ADDRESS     makes the keys of the two made-up servers, and writes the files a person would load
//	trial peer @FILE              is the made-up server (core/internal/world), run apart
//	trial run FOLDER INSTALLER    the checks, one after another; FOLDER also holds reach, which speaks as Safari does (mac/trial/reach.swift)
//	trial say WORDS SECONDS       says one message to the helper, and prints what it answers
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"iter/internal/world"
	"iter/mac/internal/sock"
)

const (
	own    = "/Library/Application Support/Iter"
	anchor = "com.apple/000.Iter"
	far    = "192.0.2.1"     // beyond the router, and nobody is there: whatever is sent to it goes the whole way out of the Mac
	far6   = "2001:db8:9::1" // the same, beyond the router of the made-up network with IPv6
	agent  = "/Library/LaunchAgents/app.iter.window.plist"
	fast   = "net.link.generic.system.enable_netagent"
)

func main() {
	a := os.Args[1:]
	switch {
	case len(a) >= 3 && a[0] == "keys":
		if err := world.Keys(a[1], a[2]); err != nil {
			panic(err)
		}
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
	case len(a) == 3 && a[0] == "say":
		n, _ := strconv.Atoi(a[2])
		t := &trial{t0: time.Now()}
		t.join()
		t.raw([]byte(a[1]))
		time.Sleep(time.Duration(n) * time.Second)
	case len(a) == 3 && a[0] == "run":
		os.Exit(run(a[1], a[2]))
	default:
		os.Exit(2)
	}
}

// ---------- what it knows, and how it says it ----------

type trial struct {
	t0    time.Time
	c     net.Conn
	mu    sync.Mutex
	state string
	said  []map[string]any
	quit  bool
	right int
	wrong []string

	sealed int // sealed packets that the last watch saw on their way to a server beyond the router
}

func (t *trial) print(a ...any) {
	fmt.Printf("%6.1f  %s\n", time.Since(t.t0).Seconds(), strings.TrimSuffix(fmt.Sprintln(a...), "\n"))
}

func (t *trial) ok(v bool, what string, more ...any) bool {
	if v {
		t.right++
		t.print("right:", what)
	} else {
		t.wrong = append(t.wrong, what)
		t.print(append([]any{"WRONG:", what}, more...)...)
	}
	return v
}

func (t *trial) raw(b []byte) {
	t.mu.Lock()
	c := t.c
	t.mu.Unlock()
	if c == nil {
		return
	}
	if _, err := c.Write(append(b, '\n')); err != nil {
		t.print("the socket:", err)
	}
}

func (t *trial) say(x map[string]any) {
	b, _ := json.Marshal(x)
	t.raw(b)
}

func (t *trial) connect(country string) {
	t.say(map[string]any{"t": "connect", "company": "own", "country": country})
}

// join opens the way to the helper, and opens it again whenever it breaks (the helper is started anew in some of the checks).
func (t *trial) join() {
	dial := func() bool {
		for i := 0; i < 400; i++ {
			c, err := sock.Dial()
			if err == nil {
				t.mu.Lock()
				t.c = c
				t.mu.Unlock()
				return true
			}
			t.mu.Lock()
			quit := t.quit
			t.mu.Unlock()
			if quit {
				return false
			}
			time.Sleep(150 * time.Millisecond)
		}
		return false
	}
	if !dial() {
		t.print("no way to the helper")
		os.Exit(1)
	}
	go func() {
		for {
			t.mu.Lock()
			c := t.c
			t.mu.Unlock()
			t.say(map[string]any{"t": "here"})
			r := bufio.NewReader(c)
			for {
				l, err := r.ReadBytes('\n')
				if err != nil {
					break
				}
				var m map[string]any
				if json.Unmarshal(l, &m) != nil {
					continue
				}
				t.mu.Lock()
				t.said = append(t.said, m)
				if m["t"] == "state" {
					s, _ := m["state"].(string)
					if s != t.state {
						t.state = s
						fmt.Printf("%6.1f  state: %s %v %v\n", time.Since(t.t0).Seconds(), s, m["country"], m["err"])
					}
				}
				t.mu.Unlock()
			}
			t.print("the helper has gone; knocking again")
			if !dial() {
				return
			}
		}
	}()
}

func (t *trial) now() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

// until waits for something, so long at most.
func until(d time.Duration, there func() bool) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if there() {
			return true
		}
	}
	return false
}

func (t *trial) until(state string, d time.Duration) bool {
	return until(d, func() bool { return t.now() == state })
}

// heard says whether the helper has said something of that kind (and that word) since the mark.
func (t *trial) heard(mark int, kind, what string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, m := range t.said[min(mark, len(t.said)):] {
		if m["t"] == kind && (what == "" || m["what"] == what || m["platform"] == what) {
			return true
		}
	}
	return false
}

func (t *trial) mark() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.said)
}

func out(name string, args ...string) (string, error) {
	b, err := exec.Command(name, args...).CombinedOutput()
	return string(b), err
}

func one(name string, args ...string) string {
	s, _ := out(name, args...)
	return strings.Join(strings.Fields(s), " ")
}

func first(l []string, n int) string { return strings.Join(l[:min(n, len(l))], "\n") }

// ---------- the person at the screen ----------

type person struct{ name, id string }

func screen() person {
	id := strings.TrimSpace(one("/usr/bin/stat", "-f", "%u", "/dev/console"))
	u, err := user.LookupId(id)
	if err != nil {
		return person{}
	}
	return person{u.Username, id}
}

func (p person) cmd(name string, args ...string) *exec.Cmd {
	return exec.Command("/bin/launchctl", append([]string{"asuser", p.id, "/usr/bin/sudo", "-u", p.name, name}, args...)...)
}

func (p person) run(name string, args ...string) (string, error) {
	b, err := p.cmd(name, args...).CombinedOutput()
	return string(b), err
}

// window says whether Iter's window runs; the word is one it was started with.
func window(word string) bool {
	s, err := out("/usr/bin/pgrep", "-lf", "^/Applications/Iter.app/Contents/MacOS/Iter")
	return err == nil && strings.Contains(s, word)
}

func (p person) picture(folder, name string) {
	if s, err := p.run("/usr/sbin/screencapture", "-x", "-t", "png", filepath.Join(folder, name+".png")); err != nil {
		fmt.Println("no picture:", strings.TrimSpace(s), err)
	}
}

// ---------- how the Mac stands ----------

// card is the Mac's own card and router, before anything is held.
func card() (string, string) {
	s, _ := out("/sbin/route", "-n", "get", "default")
	var c, g string
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && f[0] == "interface:" {
			c = f[1]
		}
		if len(f) == 2 && f[0] == "gateway:" {
			g = f[1]
		}
	}
	return c, g
}

// six makes a network with IPv6, since GitHub's Macs have none: two cards of the Mac's own that are joined to one another, with a router at
// the far end of the first. What is sent beyond that router ends there.
func six() string {
	for _, l := range []string{"feth0 create", "feth1 create", "feth0 peer feth1", "feth0 up", "feth1 up", "feth0 inet6 2001:db8:1::5 prefixlen 64", "feth1 inet6 fe80::99%feth1 prefixlen 64"} {
		if s, err := out("/sbin/ifconfig", strings.Fields(l)...); err != nil {
			fmt.Println("the made-up network:", l, strings.TrimSpace(s), err)
		}
	}
	time.Sleep(3 * time.Second) // each address is first asked for on the network
	if s, err := out("/sbin/route", "-n", "add", "-inet6", "default", "fe80::99%feth0"); err != nil {
		fmt.Println("the made-up network:", strings.TrimSpace(s), err)
	}
	return "feth0"
}

// stands is everything on the Mac that Iter touches while it is on, in lines that can be compared.
func stands(cards ...string) []string {
	var got []string
	for _, kind := range []string{"inet", "inet6"} {
		s, _ := out("/usr/sbin/netstat", "-rn", "-f", kind)
		for _, l := range strings.Split(s, "\n") {
			if f := strings.Fields(l); len(f) > 3 && (f[0] == "default" || f[0] == "0/1" || f[0] == "128.0/1" || f[0] == "::/1" || strings.HasPrefix(f[0], far)) &&
				slices.ContainsFunc(cards, func(c string) bool { return slices.Contains(f, c) }) {
				got = append(got, "way "+strings.Join(f[:4], " "))
			}
		}
	}
	s, _ := out("/usr/sbin/scutil", "--dns")
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, "nameserver[") {
			got = append(got, "names "+strings.Join(strings.Fields(l), " "))
		}
	}
	rules, _ := out("/sbin/pfctl", "-a", anchor, "-s", "rules")
	for _, l := range strings.Split(rules, "\n") {
		if strings.HasPrefix(l, "pass") || strings.HasPrefix(l, "block") {
			got = append(got, "rule "+l)
		}
	}
	tokens, _ := out("/sbin/pfctl", "-s", "References")
	got = append(got, "holders of the packet filter: "+strconv.Itoa(strings.Count(tokens, "pfctl")), "fast road "+one("/usr/sbin/sysctl", "-n", fast))
	slices.Sort(got)
	return slices.Compact(got)
}

func roads() string {
	var d []string
	for _, kind := range []string{"inet", "inet6"} {
		s, _ := out("/usr/sbin/netstat", "-rn", "-f", kind)
		for _, l := range strings.Split(s, "\n") {
			f := strings.Fields(l)
			if len(f) > 3 && (f[0] == "default" || strings.HasSuffix(f[0], "/1") || strings.HasPrefix(f[0], far) || strings.HasPrefix(f[0], far6) ||
				strings.Contains(f[0], "240.73.116.101") || strings.Contains(f[0], "fe80::4974:6572")) {
				d = append(d, strings.Join(f, " "))
			}
		}
	}
	return strings.Join(d, " | ")
}

// flows is how many connections Apple's own library has on its fast road, past the packet filter.
func flows() string {
	s, _ := out("/usr/sbin/skywalkctl", "flow", "-n")
	n, l := 0, strings.Split(s, "\n")
	for _, x := range l {
		if f := strings.Fields(x); len(f) > 9 && f[9] != "0" && f[9] != "1" && f[8] != "lo0" && !strings.HasPrefix(f[8], "utun") && strings.Count(x, "CLOSED") < 2 && f[0] != "Proto" {
			n++
		}
	}
	return fmt.Sprint(n, " of ", len(l), " in the list")
}

// ---------- the watch on the Mac's own card ----------

// watch writes down everything that leaves the Mac by its own card for the internet, and every question for a name, wherever it goes: what
// is for a home network, or keeps the Mac on it, is left out.
type watch struct {
	file string
	cmd  *exec.Cmd
	died bool // it had ended by itself before it was stopped: then it proves nothing
}

func begin(dir, c string) *watch {
	hw := ""
	if i, err := net.InterfaceByName(c); err == nil {
		hw = i.HardwareAddr.String()
	}
	w := &watch{file: filepath.Join(dir, fmt.Sprintf("wire-%d.pcap", time.Now().UnixNano()))}
	w.cmd = exec.Command("/usr/sbin/tcpdump", "-n", "-i", c, "-w", w.file, "-U", "ether src "+hw+" and (ip or ip6) and (port 53 or port 853 or not ("+
		"dst net 10.0.0.0/8 or dst net 172.16.0.0/12 or dst net 192.168.0.0/16 or dst net 169.254.0.0/16 or dst net 224.0.0.0/4 or dst host 255.255.255.255 or "+
		"dst net fe80::/10 or dst net ff00::/8 or dst net fc00::/7 or (udp and (port 67 or port 68 or port 546 or port 547))))")
	_ = w.cmd.Start()
	time.Sleep(1500 * time.Millisecond)
	return w
}

type packet struct {
	at   time.Time
	text string
}

func (w *watch) stop() []packet {
	time.Sleep(800 * time.Millisecond)
	w.died = w.cmd.Process == nil || w.cmd.Process.Signal(syscall.Signal(0)) != nil
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Signal(os.Interrupt)
		_ = w.cmd.Wait()
	}
	s, _ := out("/usr/sbin/tcpdump", "-n", "-tt", "-r", w.file)
	var got []packet
	for _, l := range strings.Split(s, "\n") {
		if at, err := strconv.ParseFloat(strings.SplitN(l, " ", 2)[0], 64); err == nil {
			got = append(got, packet{time.Unix(0, int64(at*1e9)), l})
		}
	}
	return got
}

var diary = own + "/iterd.log" // what the helper writes down, only where a trial asks for it

// held is when the helper said, after a moment, that the internet is held.
func held(since time.Time) (time.Time, string) {
	b, _ := os.ReadFile(diary)
	for _, l := range strings.Split(string(b), "\n") {
		if at, rest, ok := strings.Cut(l, " "); ok && strings.HasPrefix(rest, "held after") {
			if x, err := time.ParseInLocation("2006-01-02 15:04:05.000000", since.Format("2006-01-02 ")+at, time.Local); err == nil && x.After(since) {
				return x, rest
			}
		}
	}
	return time.Time{}, ""
}

// judge reads what the watch saw. Before Iter was asked, and after it was turned off, the Mac is free. While the block goes up, what is on
// its way still leaves, and is counted. From the moment the internet is held, nothing at all may leave but the tunnel's own sealed packets.
func (t *trial) judge(w *watch, card string, asked, off time.Time) {
	got := w.stop()
	stood, how := held(asked)
	t.ok(!stood.IsZero(), "the helper says when the internet is held: "+how)
	var before, rising, sealed, after int
	var beside []string
	for _, p := range got {
		switch {
		case strings.Contains(p.text, "> "+far+".51820:"), strings.Contains(p.text, "> "+far6+".51820:"):
			sealed++
		case p.at.Before(asked):
			before++
		case p.at.Before(stood):
			rising++
		case p.at.After(off):
			after++
		default:
			beside = append(beside, fmt.Sprintf("%.3f s after it stood: %s", p.at.Sub(stood).Seconds(), p.text))
		}
	}
	t.print(fmt.Sprintf("the watch on %s: %d packets left before Iter was asked, %d in the %d ms in which the block went up, %d sealed ones to a server beyond the router, %d after Iter was off",
		card, before, rising, stood.Sub(asked).Milliseconds(), sealed, after))
	t.ok(!w.died && before+after > 0, "the watch on "+card+" stood all the while, and saw what leaves when nothing is held")
	t.ok(len(beside) == 0, fmt.Sprintf("nothing left the Mac by %s beside the tunnel in %.0f s (%d packets)", card, off.Sub(stood).Seconds(), len(beside)), "\n"+first(beside, 40))
	t.sealed = sealed
}

// tries tries all the while to get out: a site, a site by the card itself, names asked of public servers and of the network's own, a greeting.
func tries(stop chan struct{}, c string, names []string) {
	for i := 0; ; i++ {
		select {
		case <-stop:
			return
		default:
		}
		_, _ = out("/usr/bin/curl", "-s", "-m", "1", "-o", "/dev/null", "http://1.1.1.1/")
		_, _ = out("/usr/bin/curl", "-s", "-m", "1", "--interface", c, "-o", "/dev/null", "http://1.0.0.1/")
		_, _ = out("/usr/bin/dig", "+time=1", "+tries=1", "@8.8.8.8", fmt.Sprintf("x%d.example.com", i))
		for _, s := range names {
			_, _ = out("/usr/bin/dig", "+time=1", "+tries=1", "@"+s, fmt.Sprintf("y%d.example.com", i))
		}
		_, _ = out("/sbin/ping", "-c", "1", "-t", "1", "9.9.9.9")
	}
}

// tries6 does the same by the made-up network.
func tries6(stop chan struct{}, c string) {
	for {
		select {
		case <-stop:
			return
		case <-time.After(400 * time.Millisecond):
		}
		if u, err := net.Dial("udp6", net.JoinHostPort(far6, "9")); err == nil {
			_, _ = u.Write([]byte("who"))
			_ = u.Close()
		}
		_, _ = out("/usr/bin/curl", "-s", "-6", "-m", "1", "--interface", c, "-o", "/dev/null", "http://["+far6+"]/")
	}
}

// ---------- the checks ----------

func run(dir, pkg string) int {
	t := &trial{t0: time.Now()}
	me := screen()
	c, g := card()
	v6 := six()
	was := stands(c, v6)
	t.print("the Mac's card:", c, "router:", g, "at the screen:", me.name)
	t.print("before Iter:\n" + strings.Join(was, "\n"))
	t.ok(c != "" && g != "", "the Mac has a way out before Iter")
	looks := filepath.Join(dir, "looks")
	_ = os.Mkdir(looks, 0o777)
	_ = os.Chmod(looks, 0o777)
	_, err := out("/sbin/ping", "-c", "1", "-t", "2", g)
	home := err == nil // the router answers greetings
	var names []string
	if s, err := out("/usr/sbin/ipconfig", "getoption", c, "domain_name_server"); err == nil {
		names = strings.Fields(s)
	}
	t.print("the network's own name servers:", names, "the router answers a greeting:", home)

	t.join()
	m := t.mark()
	t.say(map[string]any{"t": "hello"})
	t.ok(until(5*time.Second, func() bool { return t.heard(m, "device", "mac") }), "the helper answers, as a Mac")
	t.ok(until(15*time.Second, func() bool { return window("") }), "the installer opened Iter's window for the person at the screen")
	time.Sleep(6 * time.Second)
	me.picture(looks, "1-window")

	// the files a person loads: two servers that answer, and two that never do, far beyond the router: one of each kind of address
	for _, cn := range []string{"FR", "US", "DE", "CA"} {
		b, err := os.ReadFile(filepath.Join(dir, strings.Replace(cn, "CA", "DE", 1)+".conf"))
		if err != nil {
			t.ok(false, "the file "+cn, err)
			continue
		}
		switch cn {
		case "DE":
			b = []byte(strings.Replace(string(b), "127.0.0.1:51820", far+":51820", 1))
		case "CA":
			b = []byte(strings.Replace(string(b), "127.0.0.1:51820", "["+far6+"]:51820", 1))
		}
		m := t.mark()
		t.say(map[string]any{"t": "load", "company": "own", "country": cn, "text": base64.StdEncoding.EncodeToString(b)})
		t.ok(until(5*time.Second, func() bool { return t.heard(m, "said", "loaded") }), "the file of "+cn+" is loaded and sealed")
	}
	if fi, err := os.Stat(own + "/seal.key"); err == nil {
		di, _ := os.Stat(own)
		st, _ := fi.Sys().(*syscall.Stat_t)
		t.ok(fi.Size() == 32 && fi.Mode().Perm() == 0o600 && st != nil && st.Uid == 0 && di.Mode().Perm() == 0o700,
			"the key that seals the files is in Iter's own folder, the administrator's alone", fmt.Sprintf("%v %v", fi.Mode(), di.Mode()))
	} else {
		t.ok(false, "the key that seals the files is in Iter's own folder", err.Error())
	}
	_, err = me.run("/bin/cat", own+"/seal.key")
	t.ok(err != nil, "a program of the person's cannot read that key")
	_, err = out("/usr/bin/security", "find-generic-password", "-a", "seal", "-s", "app.iter.tunnel", "/Library/Keychains/System.keychain")
	t.ok(err != nil, "no copy of the key is in the keychain")
	if n, err := net.Dial("unix", sock.Path); err == nil { // this program is the administrator's: it may speak. A program of the person's may not.
		_ = n.Close()
		s, _ := me.run("/usr/bin/perl", "-MIO::Socket::UNIX", "-e", `my $s = IO::Socket::UNIX->new(Peer => "`+sock.Path+`") or exit; syswrite $s, "{\"t\":\"hello\"}\n"; my $r = ""; sysread $s, $r, 4096; print $r`)
		t.ok(s == "", "another program of the person's is not answered by the helper", s)
	}

	peer := func() *exec.Cmd {
		me, _ := os.Executable()
		p := exec.Command(me, "peer", "@"+filepath.Join(dir, "peer.txt"))
		_ = p.Start()
		time.Sleep(700 * time.Millisecond)
		return p
	}
	gone := func(p *exec.Cmd) { _ = p.Process.Kill(); _ = p.Wait() }
	server := peer()

	// what speaks as Safari does has connections open before Iter, and goes on
	said := filepath.Join(dir, "said.txt")
	speak := func(file string) {
		reach := me.cmd(filepath.Join(dir, "reach"), "900")
		if f, err := os.Create(file); err == nil {
			reach.Stdout, reach.Stderr = f, f
			_ = reach.Start()
		}
	}
	hush := func() { _ = exec.Command("/usr/bin/pkill", "-f", filepath.Join(dir, "reach")).Run() }
	speak(said)
	time.Sleep(8 * time.Second)
	t.print("connections on Apple's fast road before Iter:", flows())

	// ---------- on, by hand ----------
	w, w6 := begin(dir, c), begin(dir, v6)
	stop := make(chan struct{})
	go tries(stop, c, names)
	go tries6(stop, v6)
	time.Sleep(2 * time.Second)
	asked := time.Now()
	t.connect("FR")
	t.ok(t.until("on", 40*time.Second), "Iter is on, to France", t.now())
	t.print("ways out while it is on:", roads())
	t.print("connections on Apple's fast road now:", flows())
	time.Sleep(6 * time.Second)
	me.picture(looks, "2-on")
	s, _ := out("/usr/bin/dscacheutil", "-q", "host", "-a", "name", "www.example.com")
	t.ok(strings.Contains(s, "203.0.113.77"), "names are asked through the tunnel (the made-up server answers every name)", strings.TrimSpace(s))
	_, err = out("/sbin/ping", "-c", "2", "-t", "4", "9.9.9.9")
	t.ok(err == nil, "a greeting to the internet is answered through the tunnel")
	for _, n := range names {
		s, _ := out("/usr/bin/dig", "+time=1", "+tries=1", "+short", "@"+n, "example.com")
		t.ok(!strings.Contains(s, "."), "the network's own name server "+n+" is not reached", strings.TrimSpace(s))
	}
	if home {
		_, err = out("/sbin/ping", "-c", "1", "-t", "2", g)
		t.ok(err == nil, "the router, a machine at home, is still reached directly")
	}
	s, _ = out("/usr/sbin/scutil", "--dns")
	t.ok(strings.Contains(s, "198.18.0.2"), "the Mac's first resolver is Iter's")
	stood, _ := held(asked)
	safari(t, said, stood, time.Now())

	// ---------- to other countries ----------
	t.connect("US")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("on", 40*time.Second), "Iter has moved to the United States", t.now())
	t.connect("DE")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("lost", 40*time.Second), "a server that never answers: the internet stays blocked", t.now())
	t.print("ways out while the sealed packets go by the router:", roads(), "the router's entry:", one("/usr/sbin/arp", "-n", g))
	time.Sleep(8 * time.Second)
	t.connect("CA")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("lost", 40*time.Second), "a server that is reached by IPv6 alone, and never answers: the internet stays blocked", t.now())
	t.print("ways out while the sealed packets go by the other router:", roads())
	time.Sleep(4 * time.Second)
	t.connect("FR")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("on", 40*time.Second), "and back to France", t.now())

	// ---------- the helper fails: the block stands, and the Mac starts the helper again, which goes on from there ----------
	_, _ = out("/bin/launchctl", "kill", "SIGKILL", "system/app.iter.tunnel")
	time.Sleep(300 * time.Millisecond)
	rules, _ := out("/sbin/pfctl", "-a", anchor, "-s", "rules")
	t.ok(strings.Contains(rules, "block return out quick all"), "the block stands while there is no helper")
	time.Sleep(2 * time.Second)
	t.ok(t.until("on", 60*time.Second), "after the helper failed, the tunnel is open again by itself", t.now())

	// ---------- once no old connection is left, the Mac has its ordinary ways again, and still nothing leaves ----------
	hush()
	back := until(75*time.Second, func() bool { return strings.Contains(roads(), "default "+g) })
	t.print("the Mac's ordinary ways are back while it is held:", back, "| connections on the fast road:", flows(), "|", roads())
	speak(said + "2")
	from := time.Now()
	time.Sleep(8 * time.Second)
	safari(t, said+"2", from.Add(time.Second), time.Now())

	// ---------- a newer Iter is installed while it is on ----------
	s, err = out("/usr/sbin/installer", "-pkg", pkg, "-target", "/")
	t.ok(err == nil, "Iter is installed over itself while it is on", s)
	time.Sleep(time.Second)
	t.ok(t.until("on", 60*time.Second), "the tunnel is open again after the installation, without being asked", t.now())
	t.ok(until(15*time.Second, func() bool { return window("") }), "and the window too")

	// ---------- the server falls silent ----------
	gone(server)
	t.ok(t.until("lost", 90*time.Second), "the server falls silent: Iter says the connection is lost", t.now())
	time.Sleep(3 * time.Second)
	me.picture(looks, "3-lost")

	// ---------- off: everything is as it was ----------
	off := time.Now()
	t.say(map[string]any{"t": "off"})
	t.ok(t.until("off", 20*time.Second), "Iter is off", t.now())
	time.Sleep(3 * time.Second)
	_, err = out("/usr/bin/curl", "-sS", "-m", "15", "-o", "/dev/null", "https://www.apple.com/")
	t.ok(err == nil, "the internet is reached again without the tunnel")
	close(stop)
	t.judge(w, c, asked, off)
	t.ok(t.sealed > 0, "the sealed packets left by the Mac's own router")
	t.judge(w6, v6, asked, off)
	t.ok(t.sealed > 0, "the sealed packets left by the router of the network with IPv6")
	same := func(when string) {
		is := stands(c, v6)
		t.ok(slices.Equal(is, was), "the Mac stands as it did before Iter "+when, "\n"+strings.Join(is, "\n"))
	}
	same("was on")
	_, err = os.Stat(own + "/held.json")
	t.ok(err != nil, "and nothing is written down any more")
	hush()

	// ---------- as the person signs in ----------
	open := func(what string) {
		_ = exec.Command("/usr/bin/pkill", "-f", "^/Applications/Iter.app/Contents/MacOS/Iter").Run()
		time.Sleep(time.Second)
		if s, err := out("/bin/launchctl", "bootstrap", "gui/"+me.id, agent); err != nil {
			t.print("the sign in:", strings.TrimSpace(s))
		}
		t.print(what)
	}
	open("a person signs in who has not asked for Iter")
	time.Sleep(2500 * time.Millisecond)
	t.ok(!window(""), "Iter ends again at once")
	_, _ = out("/bin/launchctl", "bootout", "gui/"+me.id+"/app.iter.window")
	_, _ = me.run("/usr/bin/defaults", "write", "-g", "AppleInterfaceStyle", "Dark")
	_, _ = me.run("/usr/bin/open", "/Applications/Iter.app")
	time.Sleep(6 * time.Second)
	me.picture(looks, "4-night")
	t.say(map[string]any{"t": "when", "when": "signin"})
	time.Sleep(1500 * time.Millisecond)
	server = peer()
	s, err = out("/sbin/route", "-n", "add", "-ifscope", c, "default", g) // now the card has a second way out, for programs that name it
	t.print("two ways out by one card:", strings.TrimSpace(s), err, roads())
	was = stands(c, v6)
	speak(said + "3")
	time.Sleep(8 * time.Second)
	w, w6 = begin(dir, c), begin(dir, v6)
	stop = make(chan struct{})
	go tries6(stop, v6)
	time.Sleep(time.Second)
	asked = time.Now()
	open("a person signs in who has chosen that Iter connects then")
	t.ok(t.until("on", 40*time.Second), "Iter connects by itself", t.now())
	t.print("ways out while it is on:", roads())
	t.ok(window("--signed-in"), "with only its seal in the menu bar")
	gone(server)
	t.ok(t.until("lost", 90*time.Second), "the server falls silent again", t.now())
	time.Sleep(5 * time.Second)
	me.picture(looks, "5-notice")
	server = peer()
	t.ok(t.until("on", 90*time.Second), "the server is there again, and so is the tunnel, by itself", t.now())

	// ---------- Iter is taken off while it is on ----------
	book, _ := os.Open(diary)
	t.mu.Lock()
	t.quit = true
	t.mu.Unlock()
	off = time.Now()
	if arm := strings.Contains(one("/usr/bin/uname", "-m"), "arm"); arm {
		_ = exec.Command("/usr/bin/pkill", "-f", "^/Applications/Iter.app/Contents/MacOS/Iter").Run()
		time.Sleep(time.Second)
		s, err := out("/bin/mv", "/Applications/Iter.app", "/Users/"+me.name+"/.Trash/")
		t.ok(err == nil, "Iter is put in the Trash", s)
		off = time.Now()
		time.Sleep(3 * time.Second)
		rules, _ := out("/sbin/pfctl", "-a", anchor, "-s", "rules")
		t.ok(strings.Contains(rules, "block return out quick all"), "for a minute it stays as it is, in case a newer one is being put there")
		t.ok(until(90*time.Second, func() bool { _, err := os.Stat(own); return err != nil }), "a minute later its other parts take themselves off")
		off = off.Add(55 * time.Second)
	} else {
		s, err := out("/bin/sh", own+"/uninstall.sh")
		t.ok(err == nil && strings.Contains(s, "taken off"), "Iter is taken off by its own script", s)
	}
	time.Sleep(3 * time.Second)
	var left []string
	for _, p := range []string{own, sock.Path, agent, "/Applications/Iter.app", "/Library/PrivilegedHelperTools/app.iter.tunnel", "/Library/LaunchDaemons/app.iter.tunnel.plist",
		"/Users/" + me.name + "/Library/WebKit/app.iter.mac", "/Users/" + me.name + "/Library/Preferences/app.iter.mac.plist"} {
		if _, err := os.Lstat(p); err == nil {
			left = append(left, p)
		}
	}
	t.ok(len(left) == 0, "nothing of Iter is left on the Mac", left)
	_, err = out("/bin/launchctl", "print", "system/app.iter.tunnel")
	t.ok(err != nil, "the Mac no longer knows its helper")
	_, err = out("/usr/bin/curl", "-sS", "-m", "15", "-o", "/dev/null", "https://www.apple.com/")
	t.ok(err == nil, "the internet is reached without it")
	b, _ := io.ReadAll(book)
	_ = os.WriteFile(filepath.Join(dir, "iterd.log"), b, 0o644)
	diary = filepath.Join(dir, "iterd.log") // the helper's own is gone with Iter
	close(stop)
	t.judge(w, c, asked, off)
	t.judge(w6, v6, asked, off)
	same("was there")
	hush()
	gone(server)

	t.print(fmt.Sprintf("%d right, %d wrong", t.right, len(t.wrong)))
	for _, x := range t.wrong {
		fmt.Println("   wrong:", x)
	}
	if len(t.wrong) > 0 {
		return 1
	}
	return 0
}

// safari judges what Apple's own library said between two moments, while the internet was held: it may find the made-up server at the
// other end of the tunnel, and no site at all beside it. A Mac that thinks it has no internet would tell a person so; that is wrong too.
func safari(t *trial, file string, from, to time.Time) {
	b, _ := os.ReadFile(file)
	count := map[string]int{}
	var paths []string
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.SplitN(l, " ", 3)
		if len(f) < 3 {
			continue
		}
		at, err := strconv.ParseFloat(f[0], 64)
		if f[1] == "path" {
			paths = append(paths, l)
		}
		if when := time.Unix(0, int64(at*1e9)); err != nil || when.Before(from) || when.After(to) {
			continue
		}
		count[f[1]+" "+strings.SplitN(f[2], " ", 2)[0]+map[bool]string{true: " " + strings.TrimPrefix(f[2], "nothing: ")}[strings.HasPrefix(f[2], "nothing: ")]]++
	}
	var next []string
	seen := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.SplitN(l, " ", 3)
		if len(f) < 3 || !strings.HasPrefix(f[1], "old-") && !strings.HasPrefix(f[1], "quiet-") {
			continue
		}
		if at, err := strconv.ParseFloat(f[0], 64); err == nil && !seen[f[1]+f[2]] {
			if when := time.Unix(0, int64(at*1e9)).Sub(from); when > 0 && when < 40*time.Second {
				seen[f[1]+f[2]] = true
				next = append(next, fmt.Sprintf("%.3f s: %s %s", when.Seconds(), f[1], f[2]))
			}
		}
	}
	t.print("what was open before, once the internet is held:\n" + first(next, 40))
	t.print("Apple's own library, while the internet is held:", count)
	t.print("its view of the network:\n" + first(paths, 12))
	var beside []string
	for k, n := range count {
		if who, what, _ := strings.Cut(k, " "); who != "echo" && who != "path" && what == "heard" {
			beside = append(beside, fmt.Sprint(k, " ", n))
		}
	}
	t.ok(len(beside) == 0, "Apple's own library reaches no site beside the tunnel", beside)
	t.ok(count["echo heard"] > 0, "it is answered through the tunnel")
	t.ok(count["new-web nothing: -1004"] > 0, "a page it asks for is asked for through the tunnel (the made-up server refuses it)")
	t.ok(count["new-web nothing: -1009"] == 0, "it does not think that the Mac has no internet")
}
