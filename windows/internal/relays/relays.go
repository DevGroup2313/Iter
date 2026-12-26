// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package relays holds Mullvad's public list of servers: the one Iter carries, or a newer one the person asked it to read.
package relays

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/netip"
	"regexp"
	"sort"
	"strings"

	"iter/internal/wgfile"
)

// Address is where Mullvad publishes the list.
const Address = "https://api.mullvad.net/www/relays/wireguard/"

//go:embed relays.json
var carried []byte

// Relay is one server.
type Relay struct{ Country, Name, V4, V6, Key string }

// List is the servers and the day they were read.
type List struct {
	Date   string
	Relays []Relay
}

type kept struct {
	Date   string      `json:"date"`
	Relays [][5]string `json:"relays"`
}

var (
	code = regexp.MustCompile(`^[A-Z]{2}$`)
	name = regexp.MustCompile(`^[a-z0-9-]{3,40}$`)
	day  = regexp.MustCompile(`^\d{4}-\d\d-\d\d$`)
)

func (r Relay) ok() bool {
	k, err := base64.StdEncoding.DecodeString(r.Key)
	if err != nil || len(k) != 32 || !code.MatchString(r.Country) || !name.MatchString(r.Name) {
		return false
	}
	a, err := netip.ParseAddr(r.V4)
	if err != nil || !a.Is4() || a.IsPrivate() || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() {
		return false
	}
	if r.V6 != "" {
		if a, err := netip.ParseAddr(r.V6); err != nil || !a.Is6() {
			return false
		}
	}
	return true
}

// Carried is the list this copy of Iter came with.
func Carried() List {
	l, err := Kept(carried)
	if err != nil {
		panic("the carried list cannot be read: " + err.Error())
	}
	return l
}

// Kept reads a list as Iter writes it.
func Kept(raw []byte) (List, error) {
	var k kept
	if err := json.Unmarshal(raw, &k); err != nil {
		return List{}, err
	}
	l := List{Date: k.Date}
	for _, r := range k.Relays {
		if x := (Relay{r[0], r[1], r[2], r[3], r[4]}); x.ok() {
			l.Relays = append(l.Relays, x)
		}
	}
	return l, l.check()
}

// Published reads the list as Mullvad publishes it, on a given day.
func Published(raw []byte, date string) (List, error) {
	var web []struct {
		Hostname string `json:"hostname"`
		Country  string `json:"country_code"`
		Active   bool   `json:"active"`
		V4       string `json:"ipv4_addr_in"`
		V6       string `json:"ipv6_addr_in"`
		Type     string `json:"type"`
		Key      string `json:"pubkey"`
	}
	if err := json.Unmarshal(raw, &web); err != nil {
		return List{}, err
	}
	l := List{Date: date}
	for _, w := range web {
		if r := (Relay{strings.ToUpper(w.Country), w.Hostname, w.V4, w.V6, w.Key}); w.Active && w.Type == "wireguard" && r.ok() {
			l.Relays = append(l.Relays, r)
		}
	}
	return l, l.check()
}

func (l List) check() error {
	if !day.MatchString(l.Date) || len(l.Relays) < 20 || len(l.Codes()) < 5 {
		return errors.New("not a list of servers")
	}
	return nil
}

// Bytes is the list as Iter keeps it.
func (l List) Bytes() []byte {
	k := kept{Date: l.Date}
	for _, r := range l.Relays {
		k.Relays = append(k.Relays, [5]string{r.Country, r.Name, r.V4, r.V6, r.Key})
	}
	b, _ := json.Marshal(k)
	return b
}

// Codes is every country with a server.
func (l List) Codes() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range l.Relays {
		if !seen[r.Country] {
			seen[r.Country] = true
			out = append(out, r.Country)
		}
	}
	sort.Strings(out)
	return out
}

// Ports Mullvad answers on, besides the usual one: the first two pass in most hotels and cafés that close the rest (read from
// https://api.mullvad.net/app/v1/relays on 26 December 2026: 53, 123, 4000 to 33433, 33565 to 51820 and 52001 to 60000).
var ports = []int{51820, 53, 123, 4500}

// Pick chooses up to n servers of a country, none twice, each to be tried on another port than the one before.
func (l List) Pick(country string, n int, v6 bool) []wgfile.Server {
	var here []Relay
	for _, r := range l.Relays {
		if r.Country == country && (!v6 || r.V6 != "") {
			here = append(here, r)
		}
	}
	rand.Shuffle(len(here), func(i, j int) { here[i], here[j] = here[j], here[i] })
	var out []wgfile.Server
	for i := 0; i < n && len(here) > 0; i++ {
		r := here[i%len(here)]
		host := r.V4
		if v6 {
			host = r.V6
		}
		out = append(out, wgfile.Server{Key: r.Key, Host: host, Port: ports[i%len(ports)]})
	}
	return out
}

var (
	mine4 = netip.MustParsePrefix("10.64.0.0/10")
	mine6 = netip.MustParsePrefix("fc00:bbbb:bbbb:bb01::/64")
)

// Mullvad says whether a file is one of Mullvad's: its addresses are in the ranges Mullvad gives its members.
func Mullvad(f wgfile.File) bool {
	for _, a := range f.Addresses {
		if !mine4.Contains(a.Addr()) && !mine6.Contains(a.Addr()) {
			return false
		}
	}
	return len(f.Addresses) > 0
}
