// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package wgfile reads the WireGuard file a VPN company gives a person, keeps only the parts Iter allows, and writes the file the
// tunnel uses. Commands a file may carry (PostUp and the like) are never kept and never run.
package wgfile

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Limit is the largest file Iter reads: a real one is about 400 bytes.
const Limit = 64 << 10

var (
	// ErrBad means it is not a WireGuard file Iter can use.
	ErrBad = errors.New("not a WireGuard file Iter can use")
	// ErrNoDNS means the file names no DNS server, so names of sites would be looked up outside the tunnel.
	ErrNoDNS = errors.New("the file names no DNS server")
)

// File is what Iter keeps of a WireGuard file.
type File struct {
	PrivateKey string
	Addresses  []netip.Prefix
	DNS        []netip.Addr
	MTU        int
	SharedKey  string
	Server     Server
}

// Server is one end a tunnel can lead to.
type Server struct {
	Key  string
	Host string // an address, or a name to look up before the tunnel opens
	Port int
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?)*\.?$`)

func bad(why string, a ...any) error { return fmt.Errorf("%w: %s", ErrBad, fmt.Sprintf(why, a...)) }

// words makes text of a file's bytes, whichever way it was saved.
func words(raw []byte) (string, error) {
	if len(raw) > Limit {
		return "", bad("too long")
	}
	little, big := len(raw) > 1 && raw[0] == 0xff && raw[1] == 0xfe, len(raw) > 1 && raw[0] == 0xfe && raw[1] == 0xff
	if little || big {
		raw = raw[2:]
		u := make([]uint16, len(raw)/2)
		for i := range u {
			if little {
				u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
			} else {
				u[i] = uint16(raw[2*i+1]) | uint16(raw[2*i])<<8
			}
		}
		return string(utf16.Decode(u)), nil
	}
	s := strings.TrimPrefix(string(raw), "\ufeff")
	if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
		return "", bad("not text")
	}
	return s, nil
}

func key(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != 32 {
		return "", bad("a key is not a key")
	}
	zero := true
	for _, x := range b {
		zero = zero && x == 0
	}
	if zero {
		return "", bad("a key is empty")
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func list(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// Read checks a file and keeps what Iter needs of it.
func Read(raw []byte) (File, error) {
	var f File
	text, err := words(raw)
	if err != nil {
		return f, err
	}
	section, seen := "", map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if low := strings.ToLower(line); low == "[interface]" || low == "[peer]" {
			section = low
			seen[low]++
			if seen[low] > 1 {
				return f, bad("more than one %s", low)
			}
			continue
		}
		name, val, ok := strings.Cut(line, "=")
		name, val = strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(val)
		if !ok || section == "" {
			return f, bad("a line that is not one")
		}
		switch section + name {
		case "[interface]preup", "[interface]postup", "[interface]predown", "[interface]postdown", "[interface]table", "[interface]fwmark",
			"[interface]saveconfig", "[interface]listenport", "[peer]allowedips", "[peer]persistentkeepalive":
			continue // Iter decides these itself: everything goes through, no command is run
		case "[interface]privatekey":
			if f.PrivateKey, err = key(val); err != nil {
				return f, err
			}
		case "[interface]address":
			for _, x := range list(val) {
				p, err := netip.ParsePrefix(x)
				if err != nil {
					a, err := netip.ParseAddr(x)
					if err != nil {
						return f, bad("an address is not one")
					}
					p = netip.PrefixFrom(a, a.BitLen())
				}
				if a := p.Addr(); a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || a.Zone() != "" {
					return f, bad("an address cannot be used")
				}
				f.Addresses = append(f.Addresses, p)
			}
		case "[interface]dns":
			for _, x := range list(val) {
				a, err := netip.ParseAddr(x)
				if err != nil {
					continue // a search name, not a server
				}
				if a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || a.IsLinkLocalUnicast() || a.Zone() != "" {
					return f, bad("a DNS server cannot be used")
				}
				f.DNS = append(f.DNS, a)
			}
		case "[interface]mtu":
			if f.MTU, err = strconv.Atoi(val); err != nil || f.MTU < 1280 || f.MTU > 9000 {
				return f, bad("an MTU that is not one")
			}
		case "[peer]publickey":
			if f.Server.Key, err = key(val); err != nil {
				return f, err
			}
		case "[peer]presharedkey":
			if f.SharedKey, err = key(val); err != nil {
				return f, err
			}
		case "[peer]endpoint":
			if f.Server.Host, f.Server.Port, err = Endpoint(val); err != nil {
				return f, err
			}
		default:
			return f, bad("a line WireGuard does not have: %q", name)
		}
	}
	switch {
	case f.PrivateKey == "", f.Server.Key == "", f.Server.Host == "", len(f.Addresses) == 0:
		return f, bad("a line is missing")
	case len(f.Addresses) > 16, len(f.DNS) > 16:
		return f, bad("too many addresses")
	case len(f.DNS) == 0:
		return f, ErrNoDNS
	}
	return f, nil
}

// Endpoint reads "host:port" or "[v6]:port".
func Endpoint(s string) (string, int, error) {
	i := strings.LastIndexByte(s, ':')
	if i < 1 {
		return "", 0, bad("a server without a port")
	}
	host, port := s[:i], s[i+1:]
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", 0, bad("a port that is not one")
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		a, err := netip.ParseAddr(host[1 : len(host)-1])
		if err != nil || !a.Is6() || a.Zone() != "" {
			return "", 0, bad("a server that is not one")
		}
		return a.String(), n, nil
	}
	if a, err := netip.ParseAddr(host); err == nil {
		if !a.Is4() {
			return "", 0, bad("a server that is not one")
		}
		return a.String(), n, nil
	}
	if len(host) > 253 || !hostName.MatchString(host) {
		return "", 0, bad("a server that is not one")
	}
	return host, n, nil
}

func (s Server) endpoint() string {
	if strings.Contains(s.Host, ":") {
		return "[" + s.Host + "]:" + strconv.Itoa(s.Port)
	}
	return s.Host + ":" + strconv.Itoa(s.Port)
}

func (f File) head(b *strings.Builder) {
	b.WriteString("[Interface]\nPrivateKey = " + f.PrivateKey + "\nAddress = ")
	for i, a := range f.Addresses {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(a.String())
	}
	b.WriteString("\nDNS = ")
	for i, a := range f.DNS {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(a.String())
	}
	if f.MTU > 0 {
		b.WriteString("\nMTU = " + strconv.Itoa(f.MTU))
	}
}

// Text is the file as Iter keeps it: Read reads it back.
func (f File) Text() string {
	var b strings.Builder
	f.head(&b)
	b.WriteString("\n\n[Peer]\nPublicKey = " + f.Server.Key)
	if f.SharedKey != "" {
		b.WriteString("\nPresharedKey = " + f.SharedKey)
	}
	b.WriteString("\nEndpoint = " + f.Server.endpoint() + "\n")
	return b.String()
}

// Tunnel is the file the tunnel uses to reach one server. Everything goes through it. Each DNS server is also named by itself, so
// that no network can stand in its place by claiming a wider range that holds its address.
func (f File) Tunnel(s Server) string {
	var b strings.Builder
	f.head(&b)
	b.WriteString("\n\n[Peer]\nPublicKey = " + s.Key)
	if f.SharedKey != "" && s.Key == f.Server.Key {
		b.WriteString("\nPresharedKey = " + f.SharedKey)
	}
	b.WriteString("\nAllowedIPs = 0.0.0.0/0, ::/0")
	for _, a := range f.DNS {
		b.WriteString(", " + netip.PrefixFrom(a, a.BitLen()).String())
	}
	b.WriteString("\nEndpoint = " + s.endpoint() + "\nPersistentKeepalive = 25\n")
	return b.String()
}
