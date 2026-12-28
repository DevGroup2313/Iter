// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package block is what holds a Mac's internet outside Iter's tunnel, and what tells the Mac's programs to ask Iter's names.
//
// Two things hold it, together. The packet filter's rules, in an anchor of Iter's own; and the road to the router taken away for as long as
// the block stands: the Mac's default route, and the router's own entry in the table of neighbours. The trials of 26 December 2026
// (mac/trial/reach.sh) found that the rules alone let what Apple's own network library had open go on answering, on macOS 15: its
// connections run on a fast road of their own that never asks the packet filter. With the road to the router away as well, nothing passed,
// on macOS 15 and 26, Apple silicon and Intel. The servers of the tunnel are reached by roads of their own to the router, one for each.
//
// Names: a resolver of Iter's own, for every name ("SupplementalMatchDomains" holds an empty word), stands first in the Mac's list of
// resolvers while the block stands (seen on 26 December 2026: order 101400, before the network's own at 200000).
package block

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"regexp"
	"strings"
)

// Anchor is the packet filter's place for Iter's rules: within Apple's own anchor, which macOS's main rules name (/etc/pf.conf).
const Anchor = "com.apple/000.Iter"

// Service is the key of Iter's resolver in the Mac's dynamic store.
const Service = "State:/Network/Service/app.iter.tunnel/DNS"

// Home is what stays reachable outside the tunnel: the networks of a home or an office, and their IPv6 kin. Names (port 53) are not let
// through to them: names go only through the tunnel.
var Home = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "224.0.0.0/4", "255.255.255.255",
	"fe80::/10", "fc00::/7", "ff00::/8"}

// Rules are the packet filter's rules: whatever goes through the tunnel's card, the tunnel's own sealed packets to its servers (the table
// "ends"), the computer's talk with itself, the addresses a network gives (DHCP), neighbours, and the home networks; nothing else, in or out.
func Rules(card string) string {
	home := strings.Join(Home, ", ")
	var b strings.Builder
	b.WriteString("table <ends> persist\n")
	b.WriteString("pass quick on lo0 all no state\n")
	if card != "" {
		fmt.Fprintf(&b, "pass quick on %s all no state\n", card)
	}
	b.WriteString("pass out quick proto udp from any to <ends> no state\n")
	b.WriteString("pass in quick proto udp from <ends> to any no state\n")
	b.WriteString("block return out quick proto { tcp, udp } from any to any port { 53, 853 }\n")
	b.WriteString("pass quick inet proto udp from any port { 67, 68 } to any port { 67, 68 } no state\n")
	b.WriteString("pass quick inet6 proto udp from any port { 546, 547 } to any port { 546, 547 } no state\n")
	b.WriteString("pass quick inet6 proto ipv6-icmp all icmp6-type { 133, 134, 135, 136, 137 } no state allow-opts\n")
	fmt.Fprintf(&b, "pass out quick from any to { %s } no state allow-opts\n", home)
	fmt.Fprintf(&b, "pass in quick from { %s } to any no state allow-opts\n", home)
	b.WriteString("block return out quick all\n")
	b.WriteString("block drop in quick all\n")
	return b.String()
}

var card = regexp.MustCompile(`^utun[0-9]{1,4}$`)

// run runs one of the Mac's own tools, with what it is given to read.
func run(in string, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	if in != "" {
		c.Stdin = strings.NewReader(in)
	}
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	err := c.Run()
	return out.String(), err
}

// Up loads the rules for the tunnel's card and turns the packet filter on, with a token of Iter's own: the filter stays on while anyone
// holds a token, and Iter's rules are only Iter's.
func Up(tunnelCard string) (token string, err error) {
	if tunnelCard != "" && !card.MatchString(tunnelCard) {
		return "", errors.New("not a tunnel's card: " + tunnelCard)
	}
	if out, err := run(Rules(tunnelCard), "/sbin/pfctl", "-a", Anchor, "-f", "-"); err != nil {
		return "", fmt.Errorf("the rules: %v: %s", err, strings.TrimSpace(out))
	}
	out, err := run("", "/sbin/pfctl", "-E")
	if err != nil {
		return "", fmt.Errorf("the filter: %v: %s", err, strings.TrimSpace(out))
	}
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[0] == "Token" && f[1] == ":" {
			return f[2], nil
		}
	}
	return "", errors.New("the filter gave no token: " + strings.TrimSpace(out))
}

// Reload puts the rules again, for another card, without touching the token.
func Reload(tunnelCard string) error {
	if tunnelCard != "" && !card.MatchString(tunnelCard) {
		return errors.New("not a tunnel's card: " + tunnelCard)
	}
	if out, err := run(Rules(tunnelCard), "/sbin/pfctl", "-a", Anchor, "-f", "-"); err != nil {
		return fmt.Errorf("the rules: %v: %s", err, strings.TrimSpace(out))
	}
	return nil
}

// Ends puts the servers' addresses in the table of those the tunnel's sealed packets may go to.
func Ends(ends []netip.Addr) error {
	args := []string{"-a", Anchor, "-t", "ends", "-T", "replace"}
	for _, a := range ends {
		args = append(args, a.Unmap().String())
	}
	if len(ends) == 0 {
		args = []string{"-a", Anchor, "-t", "ends", "-T", "flush"}
	}
	if out, err := run("", "/sbin/pfctl", args...); err != nil {
		return fmt.Errorf("the servers: %v: %s", err, strings.TrimSpace(out))
	}
	return nil
}

// Down takes Iter's rules away and gives the token back (and any token an earlier Iter left).
func Down(tokens ...string) error {
	var errs []error
	if out, err := run("", "/sbin/pfctl", "-a", Anchor, "-F", "all"); err != nil {
		errs = append(errs, fmt.Errorf("the rules: %v: %s", err, strings.TrimSpace(out)))
	}
	for _, t := range tokens {
		if t == "" {
			continue
		}
		if out, err := run("", "/sbin/pfctl", "-X", t); err != nil && !strings.Contains(out, "not found") {
			errs = append(errs, fmt.Errorf("the token %s: %v: %s", t, err, strings.TrimSpace(out)))
		}
	}
	return errors.Join(errs...)
}

// Held says whether Iter's rules stand in the filter now.
func Held() bool {
	out, err := run("", "/sbin/pfctl", "-a", Anchor, "-s", "rules")
	return err == nil && strings.Contains(out, "block return out quick all")
}

// Names makes Iter's resolver the first for every name.
func Names(servers []netip.Addr) error {
	var list []string
	for _, a := range servers {
		list = append(list, a.String())
	}
	in := "d.init\nd.add ServerAddresses * " + strings.Join(list, " ") + "\nd.add SupplementalMatchDomains * \"\"\nset " + Service + "\n"
	if out, err := run(in, "/usr/sbin/scutil"); err != nil || strings.TrimSpace(out) != "" {
		return fmt.Errorf("the names: %v: %s", err, strings.TrimSpace(out))
	}
	return Forget()
}

// Unnamed takes Iter's resolver away again.
func Unnamed() error {
	out, err := run("remove "+Service+"\n", "/usr/sbin/scutil")
	if err != nil {
		return fmt.Errorf("the names: %v: %s", err, strings.TrimSpace(out))
	}
	return Forget()
}

// Forget has the Mac forget the names it found before: they were found outside the tunnel.
func Forget() error {
	_, err := run("", "/usr/bin/dscacheutil", "-flushcache")
	_, _ = run("", "/usr/bin/killall", "-HUP", "mDNSResponder")
	return err
}
