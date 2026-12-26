// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import "net/netip"

// The addresses of a home network: they are reached beside the tunnel. The same as on Windows (windows/internal/firewall/home.go).
var home = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("224.0.0.0/4"), netip.MustParsePrefix("255.255.255.255/32"),
	netip.MustParsePrefix("fe80::/10"), netip.MustParsePrefix("fc00::/7"), netip.MustParsePrefix("ff00::/8"),
}

// without is a range with holes in it, as the list of ranges that are left: Android's older versions cannot be told of a hole.
func without(all netip.Prefix, holes []netip.Prefix) []netip.Prefix {
	hit := false
	for _, h := range holes {
		if h.Addr().Is4() != all.Addr().Is4() || !h.Overlaps(all) {
			continue
		}
		if h.Bits() <= all.Bits() {
			return nil
		}
		hit = true
	}
	if !hit {
		return []netip.Prefix{all}
	}
	low := netip.PrefixFrom(all.Addr(), all.Bits()+1)
	b := all.Addr().AsSlice()
	b[all.Bits()/8] |= 0x80 >> (all.Bits() % 8)
	high, _ := netip.AddrFromSlice(b)
	return append(without(low, holes), without(netip.PrefixFrom(high, low.Bits()), holes)...)
}

// routes is what goes into the tunnel: everything but the home network, and the name servers whatever their address is.
func routes(names []netip.Addr) []netip.Prefix {
	out := append(without(netip.MustParsePrefix("0.0.0.0/0"), home), without(netip.MustParsePrefix("::/0"), home)...)
	for _, a := range names {
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out
}
