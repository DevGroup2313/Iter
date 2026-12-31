// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package names

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"

	"iter/mac/internal/pair"
	"iter/mac/internal/tool"
)

const (
	scutil = "/usr/sbin/scutil"
	place  = "State:/Network/Service/app.iter.tunnel/DNS"
)

// Of is the name servers a network card has from its own network.
func Of(card int) []netip.Addr {
	s, _ := tool.Run("", scutil, "--dns")
	return of(s, card)
}

// Tell has the Mac ask these servers for every name ("SupplementalMatchDomains" holds an empty word), until Untell. What is said here outlives
// Iter's own process, as the rest of the block does, and is forgotten when the Mac starts anew.
func Tell(servers []netip.Addr) error {
	list := make([]string, len(servers))
	for i, a := range servers {
		list[i] = a.String()
	}
	return say("d.init\nd.add ServerAddresses * " + strings.Join(list, " ") + "\nd.add SupplementalMatchDomains * \"\"\nset " + place + "\n")
}

// Untell takes that word back. It may not have been said at all.
func Untell() {
	if Stands() {
		_ = say("remove " + place + "\n")
	}
}

func say(what string) error {
	said, err := tool.Run(what, scutil)
	if err == nil && strings.TrimSpace(said) != "" { // it says nothing when all is well
		err = errors.New("the names: " + strings.TrimSpace(said))
	}
	return err
}

// Stands says whether the word is still said.
func Stands() bool {
	said, err := tool.Run("show "+place+"\n", scutil)
	return err == nil && strings.Contains(said, "ServerAddresses")
}

// Fresh has the Mac forget the names it has found.
func Fresh() {
	_, _ = tool.Run("", "/usr/bin/dscacheutil", "-flushcache")
	_, _ = tool.Run("", "/usr/bin/killall", "-HUP", "mDNSResponder")
}

// Ask looks up a name with a server of the network itself, by one network card.
func Ask(card int, server netip.Addr, host string, six bool) (netip.Addr, error) {
	r := net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		return pair.Dial(card, netip.AddrPortFrom(server, 53))
	}}
	c, stop := context.WithTimeout(context.Background(), 4*time.Second)
	defer stop()
	return Find(c, &r, host, six)
}

// Find looks a name up; an address of the older kind is preferred, unless the Mac has none of its own.
func Find(c context.Context, r *net.Resolver, host string, six bool) (netip.Addr, error) {
	list, err := r.LookupNetIP(c, "ip", strings.TrimSuffix(host, ".")+".")
	if err != nil {
		return netip.Addr{}, err
	}
	var second netip.Addr
	for _, a := range list {
		if a = a.Unmap(); a.Is4() != six {
			return a, nil
		}
		second = a
	}
	if !second.IsValid() || six {
		return second, errors.New("no address for the server")
	}
	return second, nil
}
