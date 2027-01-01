// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// trial proves, on a Mac where Iter was just installed, that Iter does what its page promises there. It is never shipped.
//
//	trial keys FOLDER ADDRESS     makes the keys of the two made-up servers, and writes the files a person would load
//	trial peer @FILE              is the made-up server (core/internal/world), run apart
//	trial turn                    has the Mac's ways out lead nowhere, and back, with nothing else of Iter's: what a hold rests upon
//	trial hand FOLDER INSTALLER   the checks while a person opens and closes the tunnel by hand
//	trial signin FOLDER           the checks while Iter connects as the person signs in, until it is taken off; for both of them FOLDER
//	                              also holds reach, which speaks as Safari does (mac/trial/reach.swift)
//	trial say WORDS SECONDS       says one message to the helper, and prints what it answers
package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/route"
	"golang.org/x/sys/unix"

	"iter/internal/world"
	"iter/mac/internal/road"
	"iter/mac/internal/sock"
)

const (
	own    = "/Library/Application Support/Iter"
	anchor = "com.apple/000.Iter"
	far    = "192.0.2.1"     // beyond the router, and nobody is there: whatever is sent to it goes the whole way out of the Mac
	far6   = "2001:db8:9::1" // the same, beyond the router of the made-up network with IPv6
	agent  = "/Library/LaunchAgents/app.iter.window.plist"
	fast   = "net.link.generic.system.enable_netagent"
	port   = 41820 // the first of the made-up server's: a Mac lends those from 49152 on to whatever program asks for one
)

func main() {
	a := os.Args[1:]
	switch {
	case len(a) >= 3 && a[0] == "keys":
		world.First = port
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
	case len(a) == 1 && a[0] == "turn":
		os.Exit(turn())
	case len(a) == 3 && a[0] == "hand":
		t := begun(a[1])
		t.hand(a[2])
		os.Exit(t.end())
	case len(a) == 2 && a[0] == "signin":
		t := begun(a[1])
		t.signin()
		os.Exit(t.end())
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

	dir, looks string    // the folder of the trial, and that of its pictures
	me         person    // at the screen
	card, gate string    // the Mac's own card and router
	number     string    // and the router's hardware's own number
	card6      string    // the made-up one with IPv6
	names      []string  // the network's own name servers
	was        []string  // how the Mac stood before Iter was on
	server     *exec.Cmd // the made-up server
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

func (t *trial) end() int {
	t.print(fmt.Sprintf("%d right, %d wrong", t.right, len(t.wrong)))
	for _, x := range t.wrong {
		fmt.Println("   wrong:", x)
	}
	if len(t.wrong) > 0 {
		return 1
	}
	return 0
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
		if m["t"] == kind && (what == "" || m["what"] == what || m["platform"] == what || m["state"] == what) {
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
	c, stop := context.WithTimeout(context.Background(), 2*time.Minute)
	defer stop()
	b, err := exec.CommandContext(c, name, args...).CombinedOutput()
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

// script lets the person's own Mac do something that only a hand does: change from Day to Night, type.
func (p person) script(words string) bool {
	s, err := p.run("/usr/bin/osascript", "-e", `tell application "System Events" to `+words)
	if err != nil {
		fmt.Println("this Mac does not let a program do that:", words, "|", strings.TrimSpace(s))
	}
	return err == nil
}

// paper opens an empty page of TextEdit in front; typed writes on it, and says whether the words arrived.
func (p person) paper(folder string) string {
	f := filepath.Join(folder, "typed.txt")
	_ = os.WriteFile(f, nil, 0o666)
	_ = os.Chmod(f, 0o666)
	_, _ = p.run("/usr/bin/open", "-a", "TextEdit", f)
	return f
}

func (p person) typed(f string) string {
	if !p.script(`keystroke "via"`) || !p.script(`keystroke "s" using command down`) {
		return "not tried"
	}
	time.Sleep(time.Second)
	b, err := os.ReadFile(f)
	return fmt.Sprintf("%q %v", b, err)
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
	if _, err := net.InterfaceByName("feth0"); err == nil {
		return "feth0"
	}
	for _, l := range []string{"feth0 create", "feth1 create", "feth0 peer feth1", "feth0 up", "feth1 up", "feth0 inet6 2001:db8:1::5 prefixlen 64", "feth1 inet6 fe80::99%feth1 prefixlen 64"} {
		if s, err := out("/sbin/ifconfig", strings.Fields(l)...); err != nil {
			fmt.Println("the made-up network:", l, strings.TrimSpace(s), err)
		}
	}
	time.Sleep(3 * time.Second)                                                             // each address is first asked for on the network
	if s, err := out("/usr/sbin/ndp", "-s", "fe80::99%feth0", "2:0:0:0:0:99"); err != nil { // the router is this very Mac, which does not answer itself
		fmt.Println("the made-up network:", strings.TrimSpace(s), err)
	}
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

// nobody says whether the machine that is not there is written down without a number. With one, connections of the fast road go on.
func nobody(ways string) bool {
	seen := false
	for _, l := range strings.Split(ways, " | ") {
		if f := strings.Fields(l); len(f) > 3 && (strings.HasPrefix(f[0], "240.73.116.101") || strings.HasPrefix(f[0], "fe80::4974:6572")) {
			seen = true
			if !strings.HasPrefix(f[1], "link#") {
				return false
			}
		}
	}
	return seen
}

// turn has the Mac's ways out lead nowhere for some seconds, and back, with nothing else of Iter's.
func turn() int {
	t := &trial{t0: time.Now()}
	c, g := card()
	v6 := six()
	time.Sleep(5 * time.Second) // so that GitHub hears that this has begun: should the Mac itself fail here, that is all there will be
	was, list := stands(c, v6), road.Whole()
	t.print("the Mac's ways out:", roads(), list)
	asks := func() bool {
		s, err := out("/usr/bin/dig", "+time=2", "+tries=1", "+short", "@1.1.1.1", "example.com")
		return err == nil && strings.TrimSpace(s) != ""
	}
	t.ok(asks(), "a question to the internet is answered")
	before := fixed()
	at, talk := index(c), listen()
	knew := road.Neighbour(at, address(g))
	road.Turn(list)
	ways, knows := roads(), road.Neighbour(at, address(g))
	time.Sleep(300 * time.Millisecond)
	said := talk.end()
	t.print("turned:", ways)
	t.print("what the Mac's table was told:\n" + first(said.between(time.Time{}, time.Now()), 40))
	t.ok(knew != "" && slices.ContainsFunc(said, func(w word) bool { return w.gone && w.by == os.Getpid() && w.place == g }), "the Mac was told to forget its router's number", knew, knows)
	t.ok(road.Neighbour(index(v6), address("fe80::99")) == "02:00:00:00:00:99", "and a router that was written down by hand stands as it did", road.Neighbour(index(v6), address("fe80::99")))
	t.ok(len(list) == 2 && len(road.Away()) == 2 && len(road.Whole()) == 0, "both ways out, one for each kind of address, lead nowhere")
	t.ok(nobody(ways), "to a machine without a number")
	t.ok(!asks(), "a question to the internet is not answered")
	time.Sleep(4 * time.Second)
	road.Return(list)
	ways = roads()
	t.print("back:", ways)
	t.ok(!strings.Contains(ways, "240.73.116.101") && !strings.Contains(ways, "4974:6572"), "the machine that is not there is forgotten")
	after := fixed()
	t.ok(slices.Equal(before, after), "every fixed way of the Mac, and every machine written down by hand, is as it was", "\nbefore:\n"+strings.Join(before, "\n")+"\nafter:\n"+strings.Join(after, "\n"))
	is := stands(c, v6)
	t.ok(slices.Equal(is, was), "the Mac stands as it did before", "\n"+strings.Join(is, "\n"))
	t.ok(asks(), "and a question to the internet is answered again, by "+g)
	return t.end()
}

// fixed is all that stands in the Mac's table until it is taken out, the machines written down by hand among it.
func fixed() []string {
	var got []string
	for _, kind := range []string{"inet", "inet6"} {
		s, _ := out("/usr/sbin/netstat", "-rn", "-f", kind)
		for _, l := range strings.Split(s, "\n") {
			if f := strings.Fields(l); len(f) > 3 && f[0] != "Destination" && strings.Contains(f[2], "S") {
				f[2] = strings.NewReplacer("r", "", "i", "", "g", "").Replace(f[2]) // what is only said of its use
				got = append(got, strings.Join(f[:4], " "))
			}
		}
	}
	slices.Sort(got)
	return got
}

func index(card string) int {
	c, err := net.InterfaceByName(card)
	if err != nil {
		return 0
	}
	return c.Index
}

func address(a string) netip.Addr {
	x, _ := netip.ParseAddr(a)
	return x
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
	errs strings.Builder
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
	w.cmd.Stderr = &w.errs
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
	s, _ := out("/usr/sbin/tcpdump", "-n", "-tt", "-e", "-r", w.file) // with the hardware's own numbers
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

// to is the place to which a packet was sent.
func (p packet) to() string {
	_, l, _ := strings.Cut(p.text, ": ")
	_, l, _ = strings.Cut(l, " > ")
	l, _, _ = strings.Cut(l, ": ")
	if i := strings.LastIndex(l, "."); i > 0 && strings.Count(l, ".") != 3 { // what follows the last point is the port, but not where there is none
		l = l[:i]
	}
	return l
}

// word is one word of the Mac's table of ways: when it was said, by which program, and about which place.
type word struct {
	at    time.Time
	by    int
	gone  bool // the place was taken out
	place string
	text  string
}

type words []word

func (l words) between(from, to time.Time) []string {
	var got []string
	for _, w := range l {
		if w.at.After(from) && w.at.Before(to) {
			got = append(got, w.at.Format("15:04:05.000000 ")+w.text)
		}
	}
	return got
}

// table hears every word of the Mac's table of ways until it is told to end.
type table struct {
	mu   sync.Mutex
	said words
	quit chan struct{}
}

func listen() *table {
	l := &table{quit: make(chan struct{})}
	s, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		fmt.Println("the table is not heard:", err)
		return l
	}
	_ = unix.SetsockoptInt(s, unix.SOL_SOCKET, unix.SO_RCVBUF, 1<<19)
	wait := unix.NsecToTimeval(int64(300 * time.Millisecond))
	_ = unix.SetsockoptTimeval(s, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &wait)
	go func() {
		defer unix.Close(s)
		b := make([]byte, 8192)
		for {
			select {
			case <-l.quit:
				return
			default:
			}
			if n, err := unix.Read(s, b); err == nil && n >= 4 {
				if w := heard(b[:n]); w.text != "" {
					l.mu.Lock()
					l.said = append(l.said, w)
					l.mu.Unlock()
				}
			}
		}
	}()
	return l
}

func (l *table) end() words {
	close(l.quit)
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.said
}

// heard puts one word of the table into ours.
func heard(b []byte) word {
	w := word{at: time.Now()}
	kind := map[byte]string{unix.RTM_ADD: "add", unix.RTM_DELETE: "delete", unix.RTM_CHANGE: "change", unix.RTM_REDIRECT: "redirect", unix.RTM_LOSING: "losing", unix.RTM_MISS: "miss"}[b[3]]
	if kind == "" {
		if b[3] == unix.RTM_NEWADDR || b[3] == unix.RTM_DELADDR || b[3] == unix.RTM_IFINFO {
			w.text = map[byte]string{unix.RTM_NEWADDR: "a new address", unix.RTM_DELADDR: "an address is gone", unix.RTM_IFINFO: "a card has changed"}[b[3]]
		}
		return w
	}
	list, err := route.ParseRIB(route.RIBTypeRoute, b)
	if err != nil || len(list) != 1 || len(b) < unix.SizeofRtMsghdr {
		return w
	}
	m, ok := list[0].(*route.RouteMessage)
	if !ok {
		return w
	}
	says := func(i int) string {
		if i >= len(m.Addrs) {
			return "-"
		}
		switch a := m.Addrs[i].(type) {
		case *route.Inet4Addr:
			return netip.AddrFrom4(a.IP).String()
		case *route.Inet6Addr:
			return netip.AddrFrom16(a.IP).String()
		case *route.LinkAddr:
			return fmt.Sprintf("link#%d[%v]", a.Index, net.HardwareAddr(a.Addr))
		}
		return "-"
	}
	marks := ""
	for _, f := range []struct {
		bit  int
		mark string
	}{{unix.RTF_UP, "U"}, {unix.RTF_GATEWAY, "G"}, {unix.RTF_HOST, "H"}, {unix.RTF_REJECT, "R"}, {unix.RTF_STATIC, "S"}, {unix.RTF_LLINFO, "L"}, {unix.RTF_WASCLONED, "W"},
		{unix.RTF_IFSCOPE, "I"}, {unix.RTF_ROUTER, "r"}, {unix.RTF_CONDEMNED, "x"}} {
		if m.Flags&f.bit != 0 {
			marks += f.mark
		}
	}
	w.by, w.place = int(int32(binary.NativeEndian.Uint32(b[16:]))), says(unix.RTAX_DST)
	no := binary.NativeEndian.Uint32(b[24:])
	w.gone = kind == "delete" && no == 0
	w.text = fmt.Sprintf("%s by %d (error %d) %s card %d: %s / %s by %s", kind, w.by, no, marks, m.Index, w.place, says(unix.RTAX_NETMASK), says(unix.RTAX_GATEWAY))
	return w
}

// sight is what the Mac had in mind at one moment: its connections, what its fast road remembers of each place, and all its ways.
type sight struct {
	at    time.Time
	lines []string
}

func see() sight {
	n := sight{at: time.Now()}
	for _, x := range [][]string{{"connection", "/usr/sbin/skywalkctl", "flow", "-n"}, {"remembered", "/usr/sbin/skywalkctl", "flow-route", "-n"}, {"way", "/usr/sbin/netstat", "-rna", "-f", "inet"}} {
		s, _ := out(x[1], x[2:]...)
		for _, l := range strings.Split(s, "\n") {
			n.lines = append(n.lines, x[0]+": "+strings.Join(strings.Fields(l), " "))
		}
	}
	return n
}

// ---------- a stretch of time in which the internet is held ----------

// spell is such a stretch, with a watch on both cards from before it begins until after it has ended.
type spell struct {
	t      *trial
	w, w6  *watch
	table  *table
	sights []sight
	stop   chan struct{}
	seen   sync.WaitGroup
	asked  time.Time
}

func (t *trial) spell() *spell {
	s := &spell{t: t, stop: make(chan struct{}), w: begin(t.dir, t.card), w6: begin(t.dir, t.card6), table: listen()}
	t.breathe()
	go tries(s.stop, t.card, t.names)
	go tries6(s.stop, t.card6)
	s.sights = append(s.sights, see())
	s.seen.Go(func() {
		for {
			select {
			case <-s.stop:
				return
			case <-time.After(1500 * time.Millisecond):
				s.sights = append(s.sights, see())
			}
		}
	})
	time.Sleep(time.Second)
	s.asked = time.Now()
	return s
}

// breathe waits until GitHub has just heard its own program on this Mac. That speaks once a minute, and when five tries in a row have failed,
// the last of them 20 seconds after the first or later, GitHub takes the Mac for lost and ends the trial (actions/runner: JobDispatcher.cs,
// RunnerService.cs). So what begins now may hold the internet for 75 seconds. On another Mac there is nothing to wait for.
func (t *trial) breathe() {
	s, _ := out("/bin/ps", "-axo", "command")
	f := regexp.MustCompile(`(/\S+)/bin/Runner\.(Listener|Worker)`).FindStringSubmatch(s)
	if f == nil {
		return
	}
	count := func() int {
		n := 0
		list, _ := filepath.Glob(f[1] + "/_diag/Runner_*.log")
		for _, x := range list {
			b, _ := os.ReadFile(x)
			n += strings.Count(string(b), "Successfully renew job")
		}
		return n
	}
	was, since := count(), time.Now()
	for count() == was && time.Since(since) < 100*time.Second {
		time.Sleep(500 * time.Millisecond)
	}
	t.print(fmt.Sprintf("GitHub heard this Mac after %.0f s (%d times before)", time.Since(since).Seconds(), was))
}

// over is told when Iter was turned off, and reads what the watches saw. It gives how many sealed packets went to servers beyond the routers.
func (s *spell) over(off time.Time, when string) (int, int) {
	t := s.t
	time.Sleep(3 * time.Second)
	_, err := out("/usr/bin/curl", "-sS", "-m", "15", "-o", "/dev/null", "https://www.apple.com/")
	t.ok(err == nil, "the internet is reached again without the tunnel")
	close(s.stop)
	s.seen.Wait()
	said := s.table.end()
	n, n6 := t.judge(s, said, s.w, t.card, off), t.judge(s, said, s.w6, t.card6, off)
	t.same(when)
	return n, n6
}

// off is a person who turns Iter off.
func (s *spell) off() (int, int) {
	t, at := s.t, time.Now()
	t.say(map[string]any{"t": "off"})
	t.ok(t.until("off", 20*time.Second), "Iter is off", t.now())
	n, n6 := s.over(at, "was on")
	_, err := os.Stat(own + "/held.json")
	t.ok(err != nil, "and nothing is written down any more")
	return n, n6
}

// judge reads what a watch saw. Before Iter was asked, and after it was turned off, the Mac is free. While the block goes up, what is on
// its way still leaves, and is counted. From the moment the internet is held, nothing at all may leave but the tunnel's own sealed packets.
func (t *trial) judge(s *spell, said words, w *watch, card string, off time.Time) int {
	got := w.stop()
	stood, how := held(s.asked)
	if !t.ok(!stood.IsZero(), "the helper says when the internet is held: "+how) {
		return 0
	}
	var before, rising, sealed, after int
	var beside []packet
	for _, p := range got {
		switch {
		case strings.Contains(p.text, fmt.Sprint("> ", far, ".", port, ":")), strings.Contains(p.text, fmt.Sprint("> ", far6, ".", port, ":")):
			sealed++
		case p.at.Before(s.asked):
			before++
		case p.at.Before(stood):
			rising++
		case p.at.After(off):
			after++
		default:
			beside = append(beside, p)
		}
	}
	t.print(fmt.Sprintf("the watch on %s: %d packets left before Iter was asked, %d in the %d ms in which the block went up, %d sealed ones to a server beyond the router, %d after Iter was off",
		card, before, rising, stood.Sub(s.asked).Milliseconds(), sealed, after))
	t.ok(!w.died && before+after > 0, "the watch on "+card+" stood all the while, and saw what leaves when nothing is held", w.died, strings.TrimSpace(w.errs.String()))
	if !t.ok(len(beside) == 0, fmt.Sprintf("nothing left the Mac by %s beside the tunnel in %.0f s (%d packets)", card, off.Sub(stood).Seconds(), len(beside))) {
		s.explain(beside, stood, said)
	}
	return sealed
}

// explain prints what is known of packets that should not have left: to which hardware they went, what the Mac's table was told just before,
// and what the Mac remembered of that place before and after.
func (s *spell) explain(list []packet, stood time.Time, said words) {
	fmt.Println("the router's own number:", s.t.number)
	places := map[string]bool{}
	for i, p := range list {
		if i == 40 {
			break
		}
		fmt.Printf("%9.3f s after it stood: %s %s\n", p.at.Sub(stood).Seconds(), p.at.Format("15:04:05.000000"), p.text)
		if to := p.to(); !places[to] && len(places) < 8 {
			places[to] = true
			fmt.Println("      the table:\n        " + strings.Join(said.between(p.at.Add(-1500*time.Millisecond), p.at.Add(200*time.Millisecond)), "\n        "))
			var last, next sight
			for _, x := range s.sights {
				if x.at.Before(p.at) {
					last = x
				} else if next.at.IsZero() {
					next = x
				}
			}
			for _, x := range []sight{last, next} {
				for _, l := range x.lines {
					if strings.Contains(l, to) {
						fmt.Println("      "+x.at.Format("15:04:05.000"), l)
					}
				}
			}
		}
	}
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
		if u, err := net.ListenPacket("udp6", "[::]:0"); err == nil { // not by a call to write: when the packet filter refuses it, macOS says how much was written, and wrongly
			_, _ = u.WriteTo([]byte("who"), &net.UDPAddr{IP: net.ParseIP(far6), Port: 9})
			_ = u.Close()
		}
		_, _ = out("/usr/bin/curl", "-s", "-6", "-m", "1", "--interface", c, "-o", "/dev/null", "http://["+far6+"]/")
	}
}

// ---------- the checks ----------

// begun is what both halves of the checks begin with.
func begun(dir string) *trial {
	time.AfterFunc(13*time.Minute, func() { // whatever it still waits for will not come
		_ = pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
		os.Exit(3)
	})
	t := &trial{t0: time.Now(), dir: dir, looks: filepath.Join(dir, "looks"), me: screen()}
	t.hush() // what the first half may have left, if it ended badly
	t.gone()
	t.join()
	t.say(map[string]any{"t": "off"})
	t.until("off", 20*time.Second)
	t.card, t.gate = card()
	t.card6 = six()
	t.number = road.Neighbour(index(t.card), address(t.gate))
	if s, err := out("/usr/sbin/ipconfig", "getoption", t.card, "domain_name_server"); err == nil {
		t.names = strings.Fields(s)
	}
	t.was = stands(t.card, t.card6)
	t.print("the Mac's card:", t.card, "router:", t.gate, t.number, "name servers:", t.names, "at the screen:", t.me.name)
	t.print("before Iter:\n" + strings.Join(t.was, "\n"))
	t.ok(t.card != "" && t.gate != "", "the Mac has a way out before Iter")
	_ = os.Mkdir(t.looks, 0o777)
	_ = os.Chmod(t.looks, 0o777)
	return t
}

// peer starts the made-up server, and waits until it is there; what it says is written to a file. gone ends it, and any that was left before.
func (t *trial) peer() {
	t.gone()
	me, _ := os.Executable()
	said := filepath.Join(t.dir, "peer.log")
	t.server = exec.Command(me, "peer", "@"+filepath.Join(t.dir, "peer.txt"))
	if f, err := os.Create(said); err == nil {
		t.server.Stdout, t.server.Stderr = f, f
	}
	err := t.server.Start()
	there := until(6*time.Second, func() bool {
		c, err := net.DialTimeout("tcp", "127.0.0.1:8007", time.Second)
		if err != nil {
			return false
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(time.Second))
		b, _ := io.ReadAll(c)
		return string(b) == "at home"
	})
	if !t.ok(there, "the made-up server is there", err) {
		b, _ := os.ReadFile(said)
		s, _ := out("/usr/sbin/lsof", "-nP", fmt.Sprintf("-iUDP:%d", port), fmt.Sprintf("-iUDP:%d", port+1), "-iTCP:8007")
		fmt.Println("it says:\n" + first(strings.Split(string(b), "\n"), 20) + "\nwho has its ports:\n" + s)
	}
}

func (t *trial) gone() {
	if t.server != nil && t.server.Process != nil {
		_ = t.server.Process.Kill()
		_ = t.server.Wait()
		t.server = nil
	}
	_ = exec.Command("/usr/bin/pkill", "-9", "-f", "trial peer @").Run()
}

// speak starts what speaks as Safari does, and hush ends it. What it says is written to the file.
func (t *trial) speak(file string) {
	reach := t.me.cmd(filepath.Join(t.dir, "reach"), "900")
	if f, err := os.Create(file); err == nil {
		reach.Stdout, reach.Stderr = f, f
		_ = reach.Start()
	}
	time.Sleep(8 * time.Second)
}

func (t *trial) hush() { _ = exec.Command("/usr/bin/pkill", "-f", filepath.Join(t.dir, "reach")).Run() }

// same checks that nothing of Iter is left in how the Mac stands.
func (t *trial) same(when string) {
	is := stands(t.card, t.card6)
	t.ok(slices.Equal(is, t.was), "the Mac stands as it did before Iter "+when, "\n"+strings.Join(is, "\n"))
}

// hand: a person loads the files of their servers, and opens and closes the tunnel by hand.
func (t *trial) hand(pkg string) {
	_, err := out("/sbin/ping", "-c", "1", "-t", "2", t.gate)
	home := err == nil // the router answers greetings
	t.print("the router answers a greeting:", home)

	m := t.mark()
	t.say(map[string]any{"t": "hello"})
	t.ok(until(5*time.Second, func() bool { return t.heard(m, "device", "mac") }), "the helper answers, as a Mac")
	t.ok(until(15*time.Second, func() bool { return window("") }), "the installer opened Iter's window for the person at the screen")
	time.Sleep(6 * time.Second)
	t.me.picture(t.looks, "1-window")
	s, err := t.me.run("/usr/bin/open", "iter:jp") // as a key in another app would
	t.ok(err == nil && until(10*time.Second, func() bool {
		s, _ = t.me.run("/usr/bin/defaults", "read", "app.iter.mac", "country")
		return strings.TrimSpace(s) == "JP"
	}), "a link of another app shows the country it names", strings.TrimSpace(s), err)
	m = t.mark()
	t.say(map[string]any{"t": "here"})
	t.ok(until(5*time.Second, func() bool { return t.heard(m, "state", "off") }), "and does not connect", t.now())

	// the files a person loads: two servers that answer, and two that never do, far beyond the router: one of each kind of address
	for _, cn := range []string{"FR", "US", "DE", "CA"} {
		b, err := os.ReadFile(filepath.Join(t.dir, strings.Replace(cn, "CA", "DE", 1)+".conf"))
		if err != nil {
			t.ok(false, "the file "+cn, err)
			continue
		}
		switch cn {
		case "DE":
			b = []byte(strings.Replace(string(b), "127.0.0.1:", far+":", 1))
		case "CA":
			b = []byte(strings.Replace(string(b), "127.0.0.1:", "["+far6+"]:", 1))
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
	_, err = t.me.run("/bin/cat", own+"/seal.key")
	t.ok(err != nil, "a program of the person's cannot read that key")
	_, err = out("/usr/bin/security", "find-generic-password", "-a", "seal", "-s", "app.iter.tunnel", "/Library/Keychains/System.keychain")
	t.ok(err != nil, "no copy of the key is in the keychain")
	if n, err := net.Dial("unix", sock.Path); err == nil { // this program is the administrator's: it may speak. A program of the person's may not.
		_ = n.Close()
		s, _ := t.me.run("/usr/bin/perl", "-MIO::Socket::UNIX", "-e", `my $s = IO::Socket::UNIX->new(Peer => "`+sock.Path+`") or exit; syswrite $s, "{\"t\":\"hello\"}\n"; my $r = ""; sysread $s, $r, 4096; print $r`)
		t.ok(s == "", "another program of the person's is not answered by the helper", s)
	}

	t.peer()
	said := filepath.Join(t.dir, "said")
	t.speak(said + "1") // it has connections open before Iter, and goes on
	s2, _ := out("/usr/sbin/skywalkctl", "flow-route", "-n")
	t.print("connections on Apple's fast road before Iter:", flows(), "\nand what it remembers of their ways:\n"+first(strings.Split(s2, "\n"), 6))

	// ---------- on, by hand; then to other countries ----------
	x := t.spell()
	t.connect("FR")
	t.ok(t.until("on", 40*time.Second), "Iter is on, to France", t.now())
	ways := roads()
	t.print("ways out while it is on:", ways)
	t.ok(nobody(ways), "the Mac's ordinary ways out lead to a machine without a number")
	t.print("connections on Apple's fast road now:", flows())
	time.Sleep(6 * time.Second)
	t.me.picture(t.looks, "2-on")
	s, _ = out("/usr/bin/dscacheutil", "-q", "host", "-a", "name", "www.example.com")
	t.ok(strings.Contains(s, "203.0.113.77"), "names are asked through the tunnel (the made-up server answers every name)", strings.TrimSpace(s))
	_, err = out("/sbin/ping", "-c", "2", "-t", "4", "9.9.9.9")
	t.ok(err == nil, "a greeting to the internet is answered through the tunnel")
	for _, n := range t.names {
		s, _ := out("/usr/bin/dig", "+time=1", "+tries=1", "+short", "@"+n, "example.com")
		t.ok(!strings.Contains(s, "."), "the network's own name server "+n+" is not reached", strings.TrimSpace(s))
	}
	if home {
		_, err = out("/sbin/ping", "-c", "1", "-t", "2", t.gate)
		t.ok(err == nil, "the router, a machine at home, is still reached directly")
	}
	s, _ = out("/usr/sbin/scutil", "--dns")
	t.ok(strings.Contains(s, "198.18.0.2"), "the Mac's first resolver is Iter's")
	stood, _ := held(x.asked)
	safari(t, said+"1", stood, time.Now())

	t.connect("US")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("on", 40*time.Second), "Iter has moved to the United States", t.now())
	t.connect("DE")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("lost", 40*time.Second), "a server that never answers: the internet stays blocked", t.now())
	t.print("ways out while the sealed packets go by the router:", roads(), "the router's entry:", one("/usr/sbin/arp", "-n", t.gate))
	t.connect("CA")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("lost", 40*time.Second), "a server that is reached by IPv6 alone, and never answers: the internet stays blocked", t.now())
	t.print("ways out while the sealed packets go by the other router:", roads())
	t.connect("FR")
	time.Sleep(300 * time.Millisecond)
	t.ok(t.until("on", 40*time.Second), "and back to France", t.now())
	n, n6 := x.off()
	t.ok(n > 0, "the sealed packets left by the Mac's own router", n)
	t.ok(n6 > 0, "the sealed packets left by the router of the network with IPv6", n6)
	t.hush()

	// ---------- the helper fails: the block stands, and the Mac starts the helper again, which goes on from there ----------
	t.speak(said + "2")
	x = t.spell()
	t.connect("FR")
	t.ok(t.until("on", 40*time.Second), "Iter is on again", t.now())
	time.Sleep(2 * time.Second)
	_, _ = out("/bin/launchctl", "kill", "SIGKILL", "system/app.iter.tunnel")
	time.Sleep(300 * time.Millisecond)
	rules, _ := out("/sbin/pfctl", "-a", anchor, "-s", "rules")
	t.ok(strings.Contains(rules, "block return out quick all"), "the block stands while there is no helper")
	time.Sleep(2 * time.Second)
	t.ok(t.until("on", 30*time.Second), "after the helper failed, the tunnel is open again by itself", t.now())

	// ---------- once no old connection is left, the Mac has its ordinary ways again, and still nothing leaves ----------
	t.hush()
	back := until(40*time.Second, func() bool { return strings.Contains(roads(), "default "+t.gate) })
	t.print("the Mac's ordinary ways are back while it is held:", back, "| connections on the fast road:", flows(), "|", roads())
	from := time.Now()
	t.speak(said + "3")
	safari(t, said+"3", from.Add(time.Second), time.Now())
	x.off()
	t.hush()

	// ---------- a newer Iter is installed while it is on; then the server falls silent ----------
	t.speak(said + "4")
	x = t.spell()
	t.connect("FR")
	t.ok(t.until("on", 40*time.Second), "Iter is on once more", t.now())
	time.Sleep(2 * time.Second)
	s, err = out("/usr/sbin/installer", "-pkg", pkg, "-target", "/")
	t.ok(err == nil, "Iter is installed over itself while it is on", s)
	time.Sleep(time.Second)
	t.ok(t.until("on", 30*time.Second), "the tunnel is open again after the installation, without being asked", t.now())
	t.ok(until(15*time.Second, func() bool { return window("") }), "and the window too")
	t.gone()
	_, _ = t.me.run("/usr/bin/open", "-a", "Finder") // Iter's window is not in front: the notice under the seal says it
	t.ok(t.until("lost", 40*time.Second), "the server falls silent: Iter says the connection is lost", t.now())
	time.Sleep(3500 * time.Millisecond)
	t.me.picture(t.looks, "3-lost")
	x.off()
	t.hush()
}

// signin: Iter connects as the person signs in, and is taken off in the end. The files were loaded in the first half.
func (t *trial) signin() {
	open := func(what string) {
		_ = exec.Command("/usr/bin/pkill", "-f", "^/Applications/Iter.app/Contents/MacOS/Iter").Run()
		time.Sleep(time.Second)
		if s, err := out("/bin/launchctl", "bootstrap", "gui/"+t.me.id, agent); err != nil {
			t.print("the sign in:", strings.TrimSpace(s))
		}
		t.print(what)
	}
	open("a person signs in who has not asked for Iter")
	time.Sleep(2500 * time.Millisecond)
	t.ok(!window(""), "Iter ends again at once")
	_, _ = out("/bin/launchctl", "bootout", "gui/"+t.me.id+"/app.iter.window")
	t.print("the Mac is set to Night:", t.me.script("tell appearance preferences to set dark mode to true"))
	_, _ = t.me.run("/usr/bin/open", "/Applications/Iter.app")
	time.Sleep(6 * time.Second)
	t.me.picture(t.looks, "4-night")
	t.say(map[string]any{"t": "when", "when": "signin"})
	time.Sleep(1500 * time.Millisecond)
	t.peer()
	s, err := out("/sbin/route", "-n", "add", "-ifscope", t.card, "default", t.gate) // now the card has a second way out, for programs that name it
	t.print("two ways out by one card:", strings.TrimSpace(s), err, roads())
	t.was = stands(t.card, t.card6)
	t.speak(filepath.Join(t.dir, "said5"))
	x := t.spell()
	open("a person signs in who has chosen that Iter connects then")
	t.ok(t.until("on", 40*time.Second), "Iter connects by itself", t.now())
	ways := roads()
	t.print("ways out while it is on:", ways)
	t.ok(nobody(ways) && !strings.Contains(ways, "default "+t.gate), "both ways out of the one card lead to a machine without a number")
	t.ok(window("--signed-in"), "with only its seal in the menu bar")
	page := t.me.paper(t.looks)
	t.gone()
	t.ok(t.until("lost", 40*time.Second), "the server falls silent again", t.now())
	time.Sleep(3500 * time.Millisecond)
	t.me.picture(t.looks, "5-notice")
	t.print("what a person types while the notice stands arrives where they were typing:", t.me.typed(page))
	t.peer()
	t.ok(t.until("on", 40*time.Second), "the server is there again, and so is the tunnel, by itself", t.now())
	x.off()
	t.hush()

	// ---------- Iter is taken off while it is on ----------
	t.speak(filepath.Join(t.dir, "said6"))
	x = t.spell()
	t.connect("FR")
	t.ok(t.until("on", 40*time.Second), "Iter is on a last time", t.now())
	book, _ := os.Open(diary)
	t.mu.Lock()
	t.quit = true
	t.mu.Unlock()
	off := time.Now()
	if arm := strings.Contains(one("/usr/bin/uname", "-m"), "arm"); arm {
		_ = exec.Command("/usr/bin/pkill", "-f", "^/Applications/Iter.app/Contents/MacOS/Iter").Run()
		time.Sleep(time.Second)
		s, err := out("/bin/mv", "/Applications/Iter.app", "/Users/"+t.me.name+"/.Trash/")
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
		"/Users/" + t.me.name + "/Library/WebKit/app.iter.mac", "/Users/" + t.me.name + "/Library/Preferences/app.iter.mac.plist"} {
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
	_ = os.WriteFile(filepath.Join(t.dir, "iterd.log"), b, 0o644)
	diary = filepath.Join(t.dir, "iterd.log") // the helper's own is gone with Iter
	x.over(off, "was there")
	t.hush()
	t.gone()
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
