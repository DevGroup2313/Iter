// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package hold keeps the internet for the tunnel alone: from the moment it begins until it ends, nothing leaves the Mac beside the tunnel but
// what goes to the home network, and what keeps the Mac on that network. It is done with the Mac's own packet filter; by switching off
// the fast road that Apple's own network library takes past the packet filter; and, for as long as a connection that was opened there
// before is still alive, by having the Mac's ordinary ways out lead nowhere.
package hold

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"iter/internal/front"
)

// rules is the block, in the words of the Mac's packet filter. mine is Iter's own network card; server is where the sealed packets go, if
// a tunnel is open; asks are name servers that Iter itself is asking at this moment for the address of a server. Nothing is remembered
// between two packets ("no state"), so nothing that was allowed once stays allowed.
func rules(mine string, server netip.AddrPort, asks []netip.Addr) string {
	var w strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&w, f+"\n", a...) }
	line("pass quick on lo0 all no state")
	line("pass quick on %s all no state", mine)
	both := func(a netip.AddrPort) { // to and from one place, for programs of the system's own (Iter's part that holds the tunnel is one)
		line("pass out quick proto udp from any to %s port = %d user = 0 no state", a.Addr().WithZone(""), a.Port())
		line("pass in quick proto udp from %s port = %d to any no state", a.Addr().WithZone(""), a.Port())
	}
	if server.IsValid() {
		both(server)
	}
	for _, a := range asks {
		both(netip.AddrPortFrom(a, 53))
	}
	line("block return out quick proto { tcp, udp } from any to any port { 53, 853 }") // names are asked in the tunnel, and nowhere else
	line("pass quick inet proto udp from any port { 67, 68 } to any port { 67, 68 } no state")
	line("pass quick inet6 proto udp from any port { 546, 547 } to any port { 546, 547 } no state")
	line("pass quick inet6 proto ipv6-icmp all icmp6-type { 133, 134, 135, 136, 137 } no state allow-opts")
	for _, p := range front.Home {
		line("pass out quick from any to %s no state allow-opts", p)
		line("pass in quick from %s to any no state allow-opts", p)
	}
	line("block return out quick all")
	line("block drop in quick all")
	return w.String()
}

// old counts, in what "skywalkctl flow -n" says, the connections that still take the fast road to places on the internet: those that were
// opened before it was switched off. An ordinary connection stands in the same list, but at the first port. A list that is not in the order
// known here is no answer.
func old(said string) (int, error) {
	n := 0
	head, _, _ := strings.Cut(said, "\n")
	if strings.Join(strings.Fields(head)[:min(13, len(strings.Fields(head)))], " ") != "Proto Local Address Remote Address InBytes OutBytes InPkts/InSPkts OutPkts/OutSPkts SvC NetIf Port Adv" {
		return 0, errors.New("a list of connections of another kind")
	}
	for _, l := range strings.Split(said, "\n") {
		f := strings.Fields(l)
		if len(f) < 10 || !strings.HasSuffix(f[0], "4") && !strings.HasSuffix(f[0], "6") || f[8] == "lo0" || strings.HasPrefix(f[8], "utun") {
			continue
		}
		if f[9] == "0" || f[9] == "1" || strings.Count(l, "CLOSED") > 1 {
			continue
		}
		i := strings.LastIndex(f[2], ".")
		if i < 0 {
			continue
		}
		a, err := netip.ParseAddr(f[2][:i])
		if err != nil {
			n++ // one that cannot be read is counted
			continue
		}
		home := false
		for _, p := range front.Home {
			home = home || p.Contains(a.WithZone("").Unmap())
		}
		if !home && !a.IsUnspecified() || f[2][i:] == ".53" || f[2][i:] == ".853" {
			n++
		}
	}
	return n, nil
}
