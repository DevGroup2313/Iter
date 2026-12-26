// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"bufio"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// What really leaves this computer: Windows' own packet monitor listens at the network card itself, below everything that could be
// mistaken about it.

// this computer's two addresses inside the made-up tunnel
var mine4, mine6 = netip.MustParseAddr("10.99.0.2"), netip.MustParseAddr("fd99::2")

func monitor(words ...string) (string, error) {
	b, err := exec.Command("pktmon", words...).CombinedOutput()
	return strings.TrimSpace(string(b)), err
}

// listen begins to write down the head of every packet that passes a network card.
func (t *trial) listen(dir string) string {
	file := filepath.Join(dir, "card.etl")
	_, _ = monitor("stop")
	_, _ = monitor("filter", "remove")
	_ = os.Remove(file)
	said, err := monitor("start", "--capture", "--comp", "nics", "--pkt-size", "96", "--file-name", file, "--file-size", "400")
	t.ok(err == nil, "Windows' own packet monitor listens at the network card", said, err)
	return file
}

// The addresses of a home network, written here a second time, so that a mistake in Iter's own list is seen.
var atHome = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("224.0.0.0/4"), netip.MustParsePrefix("255.255.255.255/32"),
	netip.MustParsePrefix("fe80::/10"), netip.MustParsePrefix("fc00::/7"), netip.MustParsePrefix("ff00::/8"), netip.MustParsePrefix("::/128"),
}

// one line of what it wrote down: "... length 71: 10.1.0.113.64500 > 168.63.129.16.53: 1+ A? example.com. (29)"
var packet = regexp.MustCompile(`length \d+: ([0-9a-f.:]+) > ([0-9a-f.:]+): (.{0,60})`)

// place reads an address, with or without its port behind one more full stop.
func place(s string) (netip.Addr, string) {
	if ip, err := netip.ParseAddr(s); err == nil {
		return ip.Unmap(), ""
	}
	if i := strings.LastIndexByte(s, '.'); i > 0 {
		if ip, err := netip.ParseAddr(s[:i]); err == nil {
			return ip.Unmap(), s[i+1:]
		}
	}
	return netip.Addr{}, ""
}

// left ends that, and says whether anything left this computer for anywhere but home, other than through the tunnel.
func (t *trial) left(file string) {
	said, err := monitor("stop")
	text := strings.TrimSuffix(file, ".etl") + ".txt"
	if err == nil {
		said, err = monitor("etl2txt", file, "--out", text)
	}
	f, e := os.Open(text)
	if !t.ok(err == nil && e == nil, "what it wrote down can be read", said, err, e) {
		return
	}
	defer f.Close()
	near := func(ip netip.Addr) bool {
		for _, p := range atHome {
			if p.Contains(ip) {
				return true
			}
		}
		return false
	}
	seen, tunnel, home, away := 0, 0, 0, map[string]int{}
	in := bufio.NewScanner(f)
	in.Buffer(nil, 1<<20)
	var first []string
	for in.Scan() {
		m := packet.FindStringSubmatch(in.Text())
		if m == nil {
			continue
		}
		seen++
		if len(first) < 3 {
			first = append(first, strings.TrimSpace(in.Text()))
		}
		from, _ := place(m[1])
		to, port := place(m[2])
		switch {
		case !from.IsValid() || !to.IsValid():
			away["not understood: "+strings.TrimSpace(in.Text())]++
		case from == mine4 || from == mine6: // this computer's address inside the tunnel: seen before it is sealed, never on a real card
			tunnel++
		case from.Is4() && from != t.here: // what others send here
		case near(to):
			home++
		case from.Is6() && !near(from): // the same, by IPv6: this computer has no address of its own on the internet there
		default:
			away[fmt.Sprintf("%s to %s port %s (%s)", from, to, port, m[3])]++
		}
	}
	for _, l := range first {
		t.print("the monitor:", l)
	}
	n := 0
	var list []string
	for to, k := range away {
		n += k
		list = append(list, fmt.Sprintf("%d x %s", k, to))
	}
	sort.Strings(list)
	t.ok(n == 0 && seen > 100, fmt.Sprintf("the monitor saw %d packets on every card while the internet was held: %d into the tunnel, %d from this computer to its own network, and %d past the tunnel to anywhere else", seen, tunnel, home, n), strings.Join(list[:min(len(list), 12)], "; "))
}
