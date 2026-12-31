// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package pair is the pair of sockets by which Iter's sealed packets leave the Mac. They are tied to one network card, so that whatever
// the Mac's table of ways says, what is sent there leaves by that card and never goes into the tunnel itself.
package pair

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
)

// Pair is the two sockets, as WireGuard's own library uses them.
type Pair struct {
	mu        sync.Mutex
	card      int
	four, six *net.UDPConn
}

// New makes a pair for a card; it is opened later.
func New(card int) *Pair { return &Pair{card: card} }

// Card names another card. It counts from the next time the sockets are opened.
func (p *Pair) Card(n int) { p.mu.Lock(); p.card = n; p.mu.Unlock() }

func listen(kind string, card int, port uint16) (*net.UDPConn, error) {
	tie := func(network, _ string, r syscall.RawConn) error {
		var err error
		e := r.Control(func(fd uintptr) {
			for _, size := range []int{unix.SO_RCVBUF, unix.SO_SNDBUF} {
				_ = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, size, 4<<20)
			}
			if network == "udp6" {
				err = unix.SetsockoptInt(int(fd), unix.IPPROTO_IPV6, unix.IPV6_BOUND_IF, card)
			} else {
				err = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_BOUND_IF, card)
			}
		})
		return errors.Join(e, err)
	}
	c, err := (&net.ListenConfig{Control: tie}).ListenPacket(context.Background(), kind, net.JoinHostPort("", strconv.Itoa(int(port))))
	if err != nil {
		return nil, err
	}
	return c.(*net.UDPConn), nil
}

// Open is part of conn.Bind.
func (p *Pair) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.four != nil || p.six != nil {
		return nil, 0, conn.ErrBindAlreadyOpen
	}
	var fns []conn.ReceiveFunc
	var err, bad error
	for _, kind := range []string{"udp4", "udp6"} {
		var c *net.UDPConn
		if c, err = listen(kind, p.card, port); errors.Is(err, syscall.EADDRINUSE) {
			c, err = listen(kind, p.card, 0)
		}
		if err != nil { // a Mac may have been told to do without one of the two
			bad = errors.Join(bad, err)
			continue
		}
		if kind == "udp4" {
			p.four = c
		} else {
			p.six = c
		}
		if port == 0 {
			port = c.LocalAddr().(*net.UDPAddr).AddrPort().Port()
		}
		fns = append(fns, receive(c))
	}
	if len(fns) == 0 {
		return nil, 0, bad
	}
	return fns, port, nil
}

func receive(c *net.UDPConn) conn.ReceiveFunc {
	return func(bufs [][]byte, sizes []int, eps []conn.Endpoint) (int, error) {
		n, from, err := c.ReadFromUDPAddrPort(bufs[0])
		if err != nil {
			return 0, err
		}
		sizes[0], eps[0] = n, &conn.StdNetEndpoint{AddrPort: netip.AddrPortFrom(from.Addr().Unmap(), from.Port())}
		return 1, nil
	}
}

// Close is part of conn.Bind.
func (p *Pair) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var err error
	for _, c := range []*net.UDPConn{p.four, p.six} {
		if c != nil {
			err = errors.Join(err, c.Close())
		}
	}
	p.four, p.six = nil, nil
	return err
}

// Send is part of conn.Bind.
func (p *Pair) Send(bufs [][]byte, to conn.Endpoint) error {
	e, ok := to.(*conn.StdNetEndpoint)
	if !ok {
		return conn.ErrWrongEndpointType
	}
	p.mu.Lock()
	c := p.four
	if e.AddrPort.Addr().Is6() {
		c = p.six
	}
	p.mu.Unlock()
	if c == nil {
		return syscall.EAFNOSUPPORT
	}
	for _, b := range bufs {
		if _, err := c.WriteToUDPAddrPort(b, e.AddrPort); err != nil {
			return err
		}
	}
	return nil
}

// SetMark is part of conn.Bind; a Mac has no such marks.
func (p *Pair) SetMark(uint32) error { return nil }

// ParseEndpoint is part of conn.Bind.
func (p *Pair) ParseEndpoint(s string) (conn.Endpoint, error) {
	a, err := netip.ParseAddrPort(s)
	if err != nil {
		return nil, err
	}
	return &conn.StdNetEndpoint{AddrPort: a}, nil
}

// BatchSize is part of conn.Bind.
func (p *Pair) BatchSize() int { return 1 }

// Dial opens one socket tied to a card, to one place.
func Dial(card int, to netip.AddrPort) (net.Conn, error) {
	kind := "udp4"
	if to.Addr().Is6() {
		kind = "udp6"
	}
	c, err := listen(kind, card, 0)
	if err != nil {
		return nil, err
	}
	return &one{c, to}, nil
}

type one struct {
	*net.UDPConn
	to netip.AddrPort
}

func (o *one) Write(b []byte) (int, error) { return o.WriteToUDPAddrPort(b, o.to) }

func (o *one) Read(b []byte) (int, error) {
	for {
		n, from, err := o.ReadFromUDPAddrPort(b)
		if err != nil || netip.AddrPortFrom(from.Addr().Unmap().WithZone(""), from.Port()) == netip.AddrPortFrom(o.to.Addr().WithZone(""), o.to.Port()) {
			return n, err
		}
	}
}

func (o *one) RemoteAddr() net.Addr { return net.UDPAddrFromAddrPort(o.to) }
