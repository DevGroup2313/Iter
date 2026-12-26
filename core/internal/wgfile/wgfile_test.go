// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package wgfile

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf16"
)

// Keys made up for the tests: 32 bytes of one letter each.
const (
	kA = "QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE="
	kB = "QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI="
	kC = "Q0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0M="
)

const good = "[Interface]\n# Device: Quiet Heron\nPrivateKey = " + kA + "\nAddress = 10.64.9.8/32,fc00:bbbb:bbbb:bb01::1:907/128\nDNS = 10.64.0.1\n\n[Peer]\nPublicKey = " + kB + "\nAllowedIPs = 0.0.0.0/0,::0/0\nEndpoint = 198.51.100.7:51820\n"

func TestReadsAndKeeps(t *testing.T) {
	f, err := Read([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if f.PrivateKey != kA || f.Server.Key != kB || f.Server.Host != "198.51.100.7" || f.Server.Port != 51820 || len(f.Addresses) != 2 || len(f.DNS) != 1 {
		t.Fatalf("read wrongly: %+v", f)
	}
	g, err := Read([]byte(f.Text()))
	if err != nil || g.Text() != f.Text() {
		t.Fatalf("what is kept is not read back: %v", err)
	}
}

func TestSavedOtherWays(t *testing.T) {
	want, _ := Read([]byte(good))
	u := utf16.Encode([]rune(good))
	le, be := []byte{0xff, 0xfe}, []byte{0xfe, 0xff}
	for _, x := range u {
		le = append(le, byte(x), byte(x>>8))
		be = append(be, byte(x>>8), byte(x))
	}
	for name, raw := range map[string][]byte{"utf-8 with a mark": []byte("\ufeff" + good), "Windows line ends": []byte(strings.ReplaceAll(good, "\n", "\r\n")), "utf-16 little": le, "utf-16 big": be} {
		f, err := Read(raw)
		if err != nil || f.Text() != want.Text() {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCommandsAreNeverKept(t *testing.T) {
	f, err := Read([]byte(strings.Replace(good, "DNS =", "PostUp = calc.exe\nPreDown = del *\nTable = off\nDNS =", 1)))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{f.Text(), f.Tunnel(f.Server)} {
		if l := strings.ToLower(s); strings.Contains(l, "calc") || strings.Contains(l, "up") || strings.Contains(l, "down") || strings.Contains(l, "table") {
			t.Fatal("a command was kept")
		}
	}
}

func TestTunnelTakesEverything(t *testing.T) {
	f, _ := Read([]byte(strings.Replace(strings.Replace(good, "0.0.0.0/0,::0/0", "10.0.0.0/8", 1), "Endpoint", "PresharedKey = "+kC+"\nEndpoint", 1)))
	s := f.Tunnel(f.Server)
	if !strings.Contains(s, "AllowedIPs = 0.0.0.0/0, ::/0, 10.64.0.1/32\n") || !strings.Contains(s, "PersistentKeepalive = 25") || !strings.Contains(s, "PresharedKey = "+kC) {
		t.Fatal(s)
	}
	s = f.Tunnel(Server{Key: kC, Host: "2001:db8::5", Port: 53})
	if !strings.Contains(s, "Endpoint = [2001:db8::5]:53\n") || strings.Contains(s, "PresharedKey") {
		t.Fatal("another server must not be given the first one's shared key: " + s)
	}
}

func TestRefuses(t *testing.T) {
	swap := func(a, b string) string { return strings.Replace(good, a, b, 1) }
	for name, s := range map[string]string{
		"nothing": "", "a picture": "\x89PNG\r\n\x1a\n\x00\x00", "other words": "Dear reader,\nhello = there",
		"no private key": swap("PrivateKey = "+kA+"\n", ""), "a short key": swap(kA, "QUFB"), "an empty key": swap(kA, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="),
		"no server": swap("Endpoint = 198.51.100.7:51820\n", ""), "no port": swap(":51820", ""), "a strange port": swap(":51820", ":99999"),
		"a strange server": swap("198.51.100.7", "a b;c"), "an address that is not one": swap("10.64.9.8/32", "10.64.9.888/32"), "a loopback DNS": swap("DNS = 10.64.0.1", "DNS = 127.0.0.1"),
		"two servers": good + "\n[Peer]\nPublicKey = " + kC + "\nEndpoint = 198.51.100.8:51820\n", "another program's lines": swap("DNS =", "Jc = 4\nDNS ="),
		"too long": good + strings.Repeat("# a long remark\n", 9000),
	} {
		if _, err := Read([]byte(s)); !errors.Is(err, ErrBad) {
			t.Errorf("%s: should be refused, got %v", name, err)
		}
	}
	if _, err := Read([]byte(swap("DNS = 10.64.0.1\n", ""))); !errors.Is(err, ErrNoDNS) {
		t.Errorf("a file without DNS must say so, got %v", err)
	}
}

func TestServersByName(t *testing.T) {
	for in, host := range map[string]string{"vpn.example.org:51820": "vpn.example.org", "[2001:db8::1]:443": "2001:db8::1"} {
		if h, _, err := Endpoint(in); err != nil || h != host {
			t.Errorf("%s: %q %v", in, h, err)
		}
	}
	for _, in := range []string{"2001:db8::1:51820", "-bad.example:1", "[::1%eth0]:5", "x:0", ":5"} {
		if _, _, err := Endpoint(in); err == nil {
			t.Errorf("%s should be refused", in)
		}
	}
}
