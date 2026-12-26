// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package world is the made-up server of the trials: it is never part of a program that is released.
package world

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
)

// world is the other end of the tunnel, made up: whatever comes through is answered here, and nothing goes on to the internet.
// It answers names (every one of them is at 203.0.113.77), greetings (ping), and words sent to port 7 of any address, with the
// address it saw them come from. A call for a site (TCP) is written down and refused.
type world struct {
	port   string
	back   chan []byte
	events chan tun.Event
	dev    *device.Device

	mu    sync.Mutex
	Names map[string]int `json:"names"`
	Calls map[string]int `json:"calls"`
}

func (w *world) File() *os.File           { return nil }
func (w *world) MTU() (int, error)        { return 1420, nil }
func (w *world) Name() (string, error)    { return "world", nil }
func (w *world) Events() <-chan tun.Event { return w.events }
func (w *world) BatchSize() int           { return 1 }
func (w *world) Close() error             { return nil }

func (w *world) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	p, ok := <-w.back
	if !ok {
		return 0, os.ErrClosed
	}
	sizes[0] = copy(bufs[0][offset:], p)
	return 1, nil
}

func (w *world) Write(bufs [][]byte, offset int) (int, error) {
	for _, b := range bufs {
		if p := w.answer(b[offset:]); p != nil {
			select {
			case w.back <- p:
			default:
			}
		}
	}
	return len(bufs), nil
}

func sum(parts ...[]byte) uint16 {
	var s uint32
	for _, p := range parts {
		for i := 0; i+1 < len(p); i += 2 {
			s += uint32(p[i])<<8 | uint32(p[i+1])
		}
		if len(p)%2 == 1 {
			s += uint32(p[len(p)-1]) << 8
		}
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	return ^uint16(s)
}

func (w *world) answer(p []byte) []byte {
	if len(p) < 20 {
		return nil
	}
	var from, to []byte
	var kind byte
	var body []byte
	if p[0]>>4 == 4 {
		n, all := int(p[0]&15)*4, int(binary.BigEndian.Uint16(p[2:]))
		if len(p) < all || all < n {
			return nil
		}
		from, to, kind, body = p[12:16], p[16:20], p[9], p[n:all]
	} else if len(p) >= 40 {
		from, to, kind, body = p[8:24], p[24:40], p[6], p[40:]
	}
	var out []byte
	mark := 0 // where the sum of the answer goes
	switch {
	case kind == 1 && len(body) >= 8 && body[0] == 8:
		out, mark = append([]byte{0, 0, 0, 0}, body[4:]...), 2
	case kind == 58 && len(body) >= 8 && body[0] == 128:
		out, mark = append([]byte{129, 0, 0, 0}, body[4:]...), 2
	case kind == 17 && len(body) >= 8:
		said := w.word(from, binary.BigEndian.Uint16(body[2:]), body[8:])
		if said == nil {
			return nil
		}
		out, mark = make([]byte, 8, 8+len(said)), 6
		copy(out[0:], body[2:4])
		copy(out[2:], body[0:2])
		binary.BigEndian.PutUint16(out[4:], uint16(8+len(said)))
		out = append(out, said...)
	case kind == 6 && len(body) >= 20 && body[13]&2 != 0:
		a, _ := netip.AddrFromSlice(to)
		w.mu.Lock()
		w.Calls[fmt.Sprintf("%s port %d", a, binary.BigEndian.Uint16(body[2:]))]++
		w.mu.Unlock()
		out, mark = make([]byte, 20), 16
		copy(out[0:], body[2:4])
		copy(out[2:], body[0:2])
		binary.BigEndian.PutUint32(out[8:], binary.BigEndian.Uint32(body[4:])+1)
		out[12], out[13] = 5<<4, 0x14 // refused
	default:
		return nil
	}
	var head []byte
	if len(from) == 4 {
		head = make([]byte, 20)
		head[0], head[8], head[9] = 0x45, 64, kind
		binary.BigEndian.PutUint16(head[2:], uint16(20+len(out)))
		copy(head[12:], to)
		copy(head[16:], from)
		binary.BigEndian.PutUint16(head[10:], sum(head))
	} else {
		head = make([]byte, 40)
		head[0], head[6], head[7] = 0x60, kind, 64
		binary.BigEndian.PutUint16(head[4:], uint16(len(out)))
		copy(head[8:], to)
		copy(head[24:], from)
	}
	if kind == 1 {
		binary.BigEndian.PutUint16(out[mark:], sum(out))
	} else {
		pseudo := append(append(append([]byte{}, to...), from...), 0, 0, byte(len(out)>>8), byte(len(out)), 0, 0, 0, kind)
		binary.BigEndian.PutUint16(out[mark:], sum(pseudo, out))
	}
	return append(head, out...)
}

func (w *world) word(from []byte, port uint16, x []byte) []byte {
	a, _ := netip.AddrFromSlice(from)
	switch port {
	case 53:
		return w.name(x)
	case 7: // says from where it was heard
		return []byte("server " + w.port + " heard " + a.String())
	case 8: // "silent 30": the server is gone for so long
		var s int
		if n, _ := fmt.Sscanf(string(x), "silent %d", &s); n == 1 && s > 0 && s < 300 {
			go func() {
				time.Sleep(200 * time.Millisecond)
				fmt.Println("silent for", s, "s")
				_ = w.dev.Down()
				time.Sleep(time.Duration(s) * time.Second)
				_ = w.dev.Up()
				fmt.Println("there again")
			}()
			return []byte("yes")
		}
	case 9: // says what it has heard
		w.mu.Lock()
		defer w.mu.Unlock()
		b, _ := json.Marshal(w)
		return b
	}
	return nil
}

// name answers a question for a name.
func (w *world) name(q []byte) []byte {
	if len(q) < 17 {
		return nil
	}
	var parts []string
	i := 12
	for i < len(q) && q[i] != 0 {
		n := int(q[i])
		if n > 63 || i+1+n > len(q) {
			return nil
		}
		parts = append(parts, string(q[i+1:i+1+n]))
		i += n + 1
	}
	if i+5 > len(q) {
		return nil
	}
	kind, end := binary.BigEndian.Uint16(q[i+1:]), i+5
	w.mu.Lock()
	w.Names[strings.ToLower(strings.Join(parts, "."))]++
	w.mu.Unlock()
	out := append([]byte{q[0], q[1], 0x81, 0x80, 0, 1, 0, 0, 0, 0, 0, 0}, q[12:end]...)
	if kind == 1 {
		out[7] = 1
		out = append(out, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 1, 0, 4, 203, 0, 113, 77)
	}
	return out
}

// Run opens one such world for each port: PORT PRIVATE PUBLIC [PORT PRIVATE PUBLIC ...], the keys in hexadecimal.
func Run(args []string) {
	for ; len(args) >= 3; args = args[3:] {
		w := &world{port: args[0], back: make(chan []byte, 512), events: make(chan tun.Event, 4), Names: map[string]int{}, Calls: map[string]int{}}
		w.dev = device.NewDevice(w, conn.NewStdNetBind(), device.NewLogger(device.LogLevelError, "port "+args[0]+": "))
		if _, err := hex.DecodeString(args[1] + args[2]); err != nil {
			panic(err)
		}
		if err := w.dev.IpcSet("private_key=" + args[1] + "\nlisten_port=" + args[0] + "\npublic_key=" + args[2] + "\nallowed_ip=0.0.0.0/0\nallowed_ip=::/0\n"); err != nil {
			panic(err)
		}
		if err := w.dev.Up(); err != nil {
			panic(err)
		}
		fmt.Println("listening on port", args[0])
	}
	// a thing of the same network, beside the tunnel: as a printer or a television would be
	l, err := net.Listen("tcp", ":8007")
	if err != nil {
		panic(err)
	}
	for {
		if c, err := l.Accept(); err == nil {
			_, _ = c.Write([]byte("at home"))
			_ = c.Close()
		}
	}
}
