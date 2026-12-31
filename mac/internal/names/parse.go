// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package names is the Mac's name servers: those of the network it is on, and Iter's own, which take their place while Iter protects it.
package names

import (
	"net/netip"
	"strconv"
	"strings"
)

// of finds, in what "scutil --dns" says, the name servers a network card has from its own network.
func of(said string, card int) []netip.Addr {
	var own, all []netip.Addr
	for _, part := range strings.Split(said, "\nresolver #")[1:] {
		var list []netip.Addr
		mine, narrow, scoped := false, false, false
		for _, l := range strings.Split(part, "\n") {
			k, v, ok := strings.Cut(l, " : ")
			if !ok {
				continue
			}
			switch k = strings.TrimSpace(k); {
			case strings.HasPrefix(k, "nameserver["):
				if a, err := netip.ParseAddr(strings.TrimSpace(v)); err == nil {
					list = append(list, a)
				}
			case k == "if_index":
				n, _, _ := strings.Cut(strings.TrimSpace(v), " ")
				i, _ := strconv.Atoi(n)
				mine = i == card
			case k == "domain", k == "options":
				narrow = true
			case k == "flags":
				scoped = strings.Contains(v, "Scoped")
				narrow = narrow || strings.Contains(v, "Supplemental")
			}
		}
		if mine && !narrow {
			if scoped {
				own = append(own, list...)
			} else {
				all = append(all, list...)
			}
		}
	}
	if len(own) == 0 {
		return all
	}
	return own
}
