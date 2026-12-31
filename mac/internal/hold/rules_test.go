// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package hold

import (
	"net/netip"
	"strings"
	"testing"
)

func TestRules(t *testing.T) {
	bare := rules("utun7", netip.AddrPort{}, nil)
	lines := strings.Split(strings.TrimSpace(bare), "\n")
	if lines[0] != "pass quick on lo0 all no state" || lines[1] != "pass quick on utun7 all no state" || !strings.HasPrefix(lines[2], "block return out quick proto { tcp, udp } from any to any port { 53, 853 }") {
		t.Fatal(bare)
	}
	if n := len(lines); lines[n-2] != "block return out quick all" || lines[n-1] != "block drop in quick all" {
		t.Fatal(bare)
	}
	for _, l := range lines { // nothing is remembered, and the first rule that fits decides
		if !strings.Contains(l, " quick ") || strings.HasPrefix(l, "pass") && !strings.Contains(l, "no state") {
			t.Error(l)
		}
	}
	open := rules("utun7", netip.MustParseAddrPort("203.0.113.9:51820"), []netip.Addr{netip.MustParseAddr("192.168.1.1"), netip.MustParseAddr("fe80::1%en0")})
	for _, want := range []string{
		"pass out quick proto udp from any to 203.0.113.9 port = 51820 user = 0 no state\n", "pass in quick proto udp from 203.0.113.9 port = 51820 to any no state\n",
		"pass out quick proto udp from any to 192.168.1.1 port = 53 user = 0 no state\n", "pass out quick proto udp from any to fe80::1 port = 53 user = 0 no state\n",
	} {
		if i := strings.Index(open, want); i < 0 || i > strings.Index(open, "port { 53, 853 }") {
			t.Error("missing, or too late:", want)
		}
	}
	if strings.Contains(bare, "user") {
		t.Error("something is let out though there is no server:", bare)
	}
}

func TestOld(t *testing.T) {
	const head = "Proto Local Address                                 Remote Address                                InBytes      OutBytes     InPkts/InSPkts     OutPkts/OutSPkts   SvC NetIf    Port Adv Flags          Local State  Remote State\n"
	line := func(kind, from, to, card, port, flags, state string) string {
		return " " + kind + " " + from + "   " + to + "   7889         1672         11/7               11/0               BE  " + card + "      " + port + "    8   " + flags + "  " + state + "\n"
	}
	for _, c := range []struct {
		what, said string
		want       int
	}{
		{"nothing", head, 0},
		{"an ordinary connection", head + line("tcp4", "192.168.64.6.49155", "203.0.113.105.443", "en0", "1", "-c-q------------_", ""), 0},
		{"a fast one", head + line("tcp4", "192.168.64.5.60207", "203.0.113.145.443", "en0", "5", "tc-qwe----------", "ESTABLISHED  ESTABLISHED"), 1},
		{"a fast one, closed", head + line("tcp4", "192.168.64.5.60207", "203.0.113.145.443", "en0", "5", "tc-qwe----------", "CLOSED  CLOSED"), 0},
		{"one of a newer kind", head + line("quic4", "192.168.64.5.51107", "203.0.113.27.443", "en0", "28", "tc-q------------", "MULTIPLE"), 1},
		{"one to a printer", head + line("tcp4", "192.168.64.5.60207", "192.168.64.9.631", "en0", "5", "tc-qwe----------", "ESTABLISHED  ESTABLISHED"), 0},
		{"a question for a name, at home", head + line("udp4", "192.168.64.5.60207", "192.168.64.1.53", "en0", "5", "tc-q------------", "MULTIPLE"), 1},
		{"one in a tunnel", head + line("tcp4", "198.18.0.1.60207", "203.0.113.145.443", "utun7", "5", "tc-qwe----------", "ESTABLISHED  ESTABLISHED"), 0},
		{"IPv6", head + line("tcp6", "2001:db8::5.60207", "2001:db8:1::9.443", "en0", "4", "tc-qwe----------", "ESTABLISHED  ESTABLISHED"), 1},
		{"IPv6 at home", head + line("udp6", "fe80::5%en0.5353", "ff02::fb%en0.5353", "en0", "4", "tc-q------------", "MULTIPLE"), 0},
	} {
		if g, err := old(c.said); g != c.want || err != nil {
			t.Errorf("%s: %d (%v), not %d", c.what, g, err, c.want)
		}
	}
	for _, said := range []string{"", "\n", "Proto Remote Local\n", "skywalkctl: not found\n"} {
		if _, err := old(said); err == nil {
			t.Errorf("%q was taken for a list of connections", said)
		}
	}
}
