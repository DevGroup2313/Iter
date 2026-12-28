// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// trial proves, on a Mac where Iter is installed, that Iter does what its page promises there. It is never shipped.
//
//	trial keys FOLDER ADDRESS  makes the keys of the two made-up servers, and writes the files a person would load
//	trial peer @FILE           is the made-up server (core/internal/world), run apart
//	trial run FOLDER           the checks, one after another, with a watcher on the Mac's own card all the while
//	trial say WORDS SECONDS    says one message to the helper, and prints what it answers
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"sync"
	"time"

	"iter/internal/world"
	"iter/mac/internal/sock"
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
	case len(a) == 2 && a[0] == "run":
		os.Exit(run(a[1]))
	default:
		os.Exit(2)
	}
}

type trial struct {
	t0    time.Time
	c     net.Conn
	mu    sync.Mutex
	state string
	said  []map[string]any
	right int
	wrong int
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

func (t *trial) say(x any) {
	b, _ := json.Marshal(x)
	t.raw(b)
}

// join opens the way to the helper, and opens it again whenever it breaks (the helper is started anew in one of the checks).
func (t *trial) join() {
	dial := func() bool {
		for i := 0; i < 200; i++ {
			c, err := sock.Dial()
			if err == nil {
				t.mu.Lock()
				t.c = c
				t.mu.Unlock()
				return true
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

// until waits for a state, so long at most.
func (t *trial) until(state string, d time.Duration) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if t.now() == state {
			return true
		}
	}
	return false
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

// the Mac's own card and router, before anything is held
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

// watcher listens on the Mac's own card for anything that leaves it for the internet: what is not for a home network, not the computer's
// own, and not a tunnel's server.
type watcher struct {
	file string
	cmd  *exec.Cmd
	died bool // the watch had ended by itself before it was stopped (a watch that saw nothing then proves nothing)
}

func watch(dir, c string) *watcher {
	w := &watcher{file: filepath.Join(dir, fmt.Sprintf("wire-%d.pcap", time.Now().UnixNano()))}
	filter := "(ip or ip6) and not dst net 10.0.0.0/8 and not dst net 172.16.0.0/12 and not dst net 192.168.0.0/16 and not dst net 169.254.0.0/16 " +
		"and not dst net 224.0.0.0/4 and not dst host 255.255.255.255 and not dst net fe80::/10 and not dst net ff00::/8 and not dst net fc00::/7 " +
		"and not (udp and (port 67 or port 68 or port 546 or port 547))"
	w.cmd = exec.Command("/usr/sbin/tcpdump", "-n", "-i", c, "-w", w.file, "-U", filter)
	_ = w.cmd.Start()
	time.Sleep(1500 * time.Millisecond)
	return w
}

// stop ends the watch and says what left, one line a packet.
func (w *watcher) stop() []string {
	time.Sleep(800 * time.Millisecond)
	w.died = w.cmd.Process == nil || w.cmd.Process.Signal(syscall.Signal(0)) != nil
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Signal(os.Interrupt)
		_ = w.cmd.Wait()
	}
	s, _ := out("/usr/sbin/tcpdump", "-n", "-tt", "-r", w.file)
	var got []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" && !strings.Contains(l, "reading from file") {
			got = append(got, l)
		}
	}
	return got
}

// tries tries all the while to get out: a site, a name asked of a public name server, and a greeting; until stopped.
func tries(stop chan struct{}) {
	for i := 0; ; i++ {
		select {
		case <-stop:
			return
		default:
		}
		_, _ = out("/usr/bin/curl", "-s", "-m", "2", "-o", "/dev/null", "http://1.1.1.1/")
		_, _ = out("/usr/bin/dig", "+time=1", "+tries=1", "@8.8.8.8", fmt.Sprintf("x%d.example.com", i))
		_, _ = out("/sbin/ping", "-c", "1", "-t", "1", "9.9.9.9")
	}
}

func run(dir string) int {
	t := &trial{t0: time.Now()}
	c, g := card()
	t.print("the Mac's card:", c, "router:", g)
	t.ok(c != "" && g != "", "the Mac has a way out before Iter")
	t.join()
	m := t.mark()
	t.say(map[string]any{"t": "hello"})
	time.Sleep(2 * time.Second)
	t.ok(t.heard(m, "device", "mac"), "the helper answers, as a Mac")

	// the files a person loads
	for _, cn := range []string{"FR", "US", "DE"} {
		b, err := os.ReadFile(filepath.Join(dir, cn+".conf"))
		if err != nil {
			t.ok(false, "the file "+cn, err)
			continue
		}
		m := t.mark()
		t.say(map[string]any{"t": "load", "company": "own", "country": cn, "text": base64.StdEncoding.EncodeToString(b)})
		time.Sleep(1500 * time.Millisecond)
		t.ok(t.heard(m, "said", "loaded"), "the file of "+cn+" is loaded and sealed")
	}
	// the key that seals the files: in Iter's own folder, the administrator's alone (the folder 0700, the file 0600), and not in the keychain,
	// where the trials of 28 December found any program could read it
	if fi, err := os.Stat("/Library/Application Support/Iter/seal.key"); err == nil {
		di, _ := os.Stat("/Library/Application Support/Iter")
		st, _ := fi.Sys().(*syscall.Stat_t)
		dst, _ := di.Sys().(*syscall.Stat_t)
		t.ok(fi.Size() == 32 && fi.Mode().Perm() == 0o600 && st != nil && st.Uid == 0 && di != nil && di.Mode().Perm() == 0o700 && dst != nil && dst.Uid == 0,
			"the key that seals the files is in Iter's own folder, the administrator's alone", fmt.Sprintf("%v %v", fi.Mode(), di.Mode()))
	} else {
		t.ok(false, "the key that seals the files is in Iter's own folder", err.Error())
	}
	_, kerr := out("/usr/bin/security", "find-generic-password", "-a", "seal", "-s", "app.iter.tunnel", "/Library/Keychains/System.keychain")
	t.ok(kerr != nil, "no copy of the key is in the keychain")

	// on: a tunnel to France, and the watch on the Mac's own card; and what the Mac's table of roads says every half second
	w := watch(dir, c)
	stop := make(chan struct{})
	go tries(stop)
	go func() {
		last := ""
		for {
			select {
			case <-stop:
				return
			default:
			}
			r, _ := out("/usr/sbin/netstat", "-rn", "-f", "inet")
			var d []string
			for _, l := range strings.Split(r, "\n") {
				if strings.HasPrefix(l, "default") || strings.HasPrefix(l, "0/1") || strings.HasPrefix(l, "128.0/1") {
					d = append(d, strings.Join(strings.Fields(l), " "))
				}
			}
			if now := strings.Join(d, " | "); now != last {
				t.print("roads:", now)
				last = now
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
	asked := time.Now()
	t.say(map[string]any{"t": "connect", "company": "own", "country": "FR"})
	t.ok(t.until("on", 40*time.Second), "Iter is on, to France", t.now())
	time.Sleep(2 * time.Second)
	names, _ := out("/usr/bin/dscacheutil", "-q", "host", "-a", "name", "www.example.com")
	t.ok(strings.Contains(names, "203.0.113.77"), "names are asked through the tunnel (the made-up server answers every name)", strings.TrimSpace(names))
	_, perr := out("/sbin/ping", "-c", "2", "-t", "4", "9.9.9.9")
	t.ok(perr == nil, "a greeting to the internet is answered through the tunnel")
	dns, _ := out("/usr/sbin/scutil", "--dns")
	t.ok(strings.Contains(dns, "198.18.0.2"), "the Mac's first resolver is Iter's")
	route, _ := out("/sbin/route", "-n", "get", "default")
	t.ok(!strings.Contains(route, "gateway: "+g), "the road to the router is taken away while Iter holds the Mac")
	scopedRoute, _ := out("/sbin/route", "-n", "get", "-ifscope", c, "default")
	t.print("the road bound to", c+":", strings.Join(strings.Fields(scopedRoute), " "))

	// to the United States, and back
	t.say(map[string]any{"t": "connect", "company": "own", "country": "US"})
	time.Sleep(1 * time.Second)
	t.ok(t.until("on", 40*time.Second), "Iter has moved to the United States", t.now())

	// the server falls silent: the internet stays held
	_, _ = out("/usr/bin/pkill", "-f", "trial peer")
	t.ok(t.until("lost", 90*time.Second), "the server falls silent: Iter says the connection is lost", t.now())
	time.Sleep(5 * time.Second)
	got := w.stop()
	// Each packet is placed against the moment Iter was asked to take hold. Before it, the Mac is not held yet. In the first second,
	// connections macOS had already opened (Apple's own, through its quicker way past the packet filter) can still send what they had
	// on the road the moment before; the trials of 28 December found up to 11 such packets, all within the first second, and none after. That
	// limit is written down here, packet by packet, and in what Iter tells the person; past the first second nothing may leave.
	var before, settling, after []string
	for _, l := range got {
		f := strings.Fields(l)
		at, err := strconv.ParseFloat(f[0], 64)
		switch {
		case err != nil:
			after = append(after, l)
		case at < float64(asked.UnixNano())/1e9:
			before = append(before, l)
		case at < float64(asked.UnixNano())/1e9+1:
			settling = append(settling, l)
		default:
			after = append(after, l)
		}
	}
	t.print(fmt.Sprintf("before Iter was asked to take hold, %d packets (the Mac was not held yet)", len(before)))
	t.print(fmt.Sprintf("in the first second of the hold, %d packets of connections already open", len(settling)), first(settling, 12))
	t.ok(!w.died, "the watch on the Mac's card stood throughout the hold")
	// The owner's word (28 December 2026), told that some of Apple's connections opened before the hold can go on sending a few
	// packets outside the tunnel: "Publish with the limit". So they are listed, as the limit Iter tells of; anything that would be a
	// new connection, or another kind of packet altogether, is wrong.
	opened, open := split(after)
	t.print(fmt.Sprintf("past the first second, %d packets of connections opened before Iter took hold (the limit Iter tells of)", len(open)), first(open, 12))
	t.ok(len(opened) == 0, fmt.Sprintf("no new connection, and nothing else, left the Mac's card beside the tunnel while it was held (%d packets)", len(opened)), first(opened, 12))

	// the helper ends without warning while it holds the Mac (as if it had failed): the block stands throughout, and the Mac starts the
	// helper again, which takes the Mac over (a helper that is asked to stop gives the Mac back, as Windows' service does)
	w = watch(dir, c)
	_, _ = out("/bin/launchctl", "kill", "SIGKILL", "system/app.iter.tunnel")
	time.Sleep(8 * time.Second)
	held, _ := out("/sbin/pfctl", "-a", "com.apple/000.Iter", "-s", "rules")
	t.ok(strings.Contains(held, "block return out quick all"), "the block stands after the helper was started anew")
	got = w.stop()
	t.ok(!w.died, "the watch on the Mac's card stood while the helper started anew")
	opened2, open2 := split(got)
	t.print(fmt.Sprintf("while the helper started anew, %d packets of connections opened before Iter took hold", len(open2)), first(open2, 12))
	t.ok(len(opened2) == 0, fmt.Sprintf("no new connection, and nothing else, left the Mac's card while the helper started anew (%d packets)", len(opened2)), first(opened2, 12))

	// off: the Mac has its own road again
	close(stop)
	t.say(map[string]any{"t": "off"})
	t.ok(t.until("off", 20*time.Second), "Iter is off", t.now())
	time.Sleep(3 * time.Second)
	route, _ = out("/sbin/route", "-n", "get", "default")
	t.ok(strings.Contains(route, "interface: "+c), "the road to the router is back", strings.TrimSpace(route))
	dns, _ = out("/usr/sbin/scutil", "--dns")
	t.ok(!strings.Contains(dns, "198.18.0.2"), "Iter's resolver is gone")
	rules, _ := out("/sbin/pfctl", "-a", "com.apple/000.Iter", "-s", "rules")
	t.ok(!strings.Contains(rules, "block") && !strings.Contains(rules, "pass"), "Iter's rules are gone", strings.TrimSpace(rules))
	_, cerr := out("/usr/bin/curl", "-sS", "-m", "15", "-o", "/dev/null", "https://www.apple.com/")
	t.ok(cerr == nil, "the internet is reached again without the tunnel")

	t.print(fmt.Sprintf("%d right, %d wrong", t.right, t.wrong))
	if t.wrong > 0 {
		return 1
	}
	return 0
}

// split tells the packets of connections opened before Iter took hold (a TCP packet that opens nothing, that is with no SYN; QUIC
// with its short header, which tcpdump calls protected) from all else: a SYN or a QUIC handshake, which would open a new connection,
// a name asked, a greeting, any other packet.
func split(lines []string) (opened, open []string) {
	for _, l := range lines {
		tcp, syn := strings.Contains(l, "Flags ["), strings.Contains(l, "Flags [S")
		if (tcp && !syn) || strings.Contains(l, ": quic, protected") {
			open = append(open, l)
		} else {
			opened = append(opened, l)
		}
	}
	return opened, open
}

func first(l []string, n int) string { return strings.Join(l[:min(n, len(l))], "\n") }
