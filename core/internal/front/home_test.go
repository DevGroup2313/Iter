// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package front

import (
	"net/netip"
	"testing"
)

func TestWhatGoesIntoTheTunnel(t *testing.T) {
	list := Ways()
	in := func(a string) bool {
		for _, r := range list {
			if r.Contains(netip.MustParseAddr(a)) {
				return true
			}
		}
		return false
	}
	t.Log(len(list), "ranges")
	for _, a := range []string{"1.1.1.1", "8.8.8.8", "9.255.255.255", "11.0.0.0", "100.64.0.1", "172.15.255.255", "172.32.0.0", "192.167.255.255", "192.169.0.0", "169.253.255.255", "169.255.0.0", "223.255.255.255", "240.0.0.1", "0.0.0.1",
		"2606:4700::1111", "2a03::1", "::1:1", "fbff::1", "fec0::1", Names[0].String(), Names[1].String(), Names[2].String()} {
		if !in(a) {
			t.Error(a, "goes beside the tunnel")
		}
	}
	for _, a := range []string{"10.0.0.1", "10.2.0.3", "10.255.255.255", "172.16.0.1", "172.31.255.255", "192.168.1.1", "169.254.1.1", "224.0.0.251", "239.255.255.250", "255.255.255.255", "fe80::1", "fc00::1", "fd12::1", "ff02::fb"} {
		if in(a) {
			t.Error(a, "is at home, and goes into the tunnel")
		}
	}
}
