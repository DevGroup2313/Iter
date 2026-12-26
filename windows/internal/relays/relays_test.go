// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package relays

import (
	"net/netip"
	"testing"

	"iter/internal/wgfile"
)

func TestCarried(t *testing.T) {
	l := Carried()
	if len(l.Codes()) < 40 || len(l.Relays) < 400 {
		t.Fatalf("%d countries, %d servers", len(l.Codes()), len(l.Relays))
	}
	for _, c := range []string{"US", "CA", "FR", "GB", "ES", "DE"} {
		s := l.Pick(c, 4, false)
		if len(s) != 4 {
			t.Fatalf("%s: %d servers to try", c, len(s))
		}
		if s[0].Port != 51820 || s[1].Port != 53 || s[2].Port != 123 {
			t.Fatalf("%s: ports %v", c, s)
		}
	}
	if len(l.Pick("HT", 4, false)) != 0 {
		t.Fatal("no server is in Haiti")
	}
	again, err := Kept(l.Bytes())
	if err != nil || len(again.Relays) != len(l.Relays) {
		t.Fatal("what is kept is not read back")
	}
}

func TestRefusesOtherThings(t *testing.T) {
	for _, s := range []string{"", "{}", "[]", "<html>", `[{"hostname":"x","active":true,"type":"wireguard","country_code":"us","ipv4_addr_in":"127.0.0.1","pubkey":"no"}]`} {
		if _, err := Published([]byte(s), "2026-12-26"); err == nil {
			t.Errorf("%q was taken for a list", s)
		}
	}
}

func TestWhoseFile(t *testing.T) {
	p := func(s ...string) (f wgfile.File) {
		for _, x := range s {
			f.Addresses = append(f.Addresses, netip.MustParsePrefix(x))
		}
		return
	}
	if !Mullvad(p("10.64.9.8/32", "fc00:bbbb:bbbb:bb01::1:907/128")) || Mullvad(p("10.2.0.2/32")) || Mullvad(p("192.168.7.2/32")) || Mullvad(p()) {
		t.Fatal("Mullvad's files are told apart wrongly")
	}
}
