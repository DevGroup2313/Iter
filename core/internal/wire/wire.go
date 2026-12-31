// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package wire is one tunnel of WireGuard's own library, wireguard-go, as the tablet and the Mac use it: Iter runs it itself there.
package wire

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"

	"iter/internal/brain"
	"iter/internal/wgfile"
)

// ErrEnded means that the tunnel has ended by itself.
var ErrEnded = errors.New("the tunnel has ended")

// Wire is one tunnel.
type Wire struct {
	dev  *device.Device
	out  func() error
	key  device.NoisePublicKey // the other end's
	seen time.Time             // when Pulse was last asked
}

func hexKey(s string) string {
	b, _ := base64.StdEncoding.DecodeString(s)
	return hex.EncodeToString(b)
}

// peer is the other end, in the words of WireGuard's own library.
func peer(f wgfile.File) string {
	s := "public_key=" + hexKey(f.Server.Key) + "\n"
	if f.SharedKey != "" {
		s += "preshared_key=" + hexKey(f.SharedKey) + "\n"
	}
	at := f.Server.Host
	if strings.Contains(at, ":") {
		at = "[" + at + "]"
	}
	return s + "endpoint=" + at + ":" + strconv.Itoa(f.Server.Port) + "\npersistent_keepalive_interval=25\nallowed_ip=0.0.0.0/0\nallowed_ip=::/0\n"
}

// Open begins a tunnel between the device's own end and the server a file names. The sockets are new, and out is called to lead what they
// send beside the tunnel, before anything is sent: the first greeting must not go into the tunnel itself. If it fails, t is closed.
func Open(t tun.Device, bind conn.Bind, f wgfile.File, log *device.Logger, out func() error) (*Wire, error) {
	dev := device.NewDevice(t, bind, log)
	err := dev.IpcSet("private_key=" + hexKey(f.PrivateKey) + "\n")
	if err == nil {
		err = dev.Up()
	}
	if err == nil {
		err = out()
	}
	if err == nil {
		err = dev.IpcSet(peer(f))
	}
	if err != nil {
		dev.Close()
		return nil, err
	}
	w := &Wire{dev: dev, out: out}
	_ = w.key.FromHex(hexKey(f.Server.Key))
	return w, nil
}

// Moved is called when the device has gone from one network to another: the sockets are made anew there, and the server is greeted.
func (w *Wire) Moved() error {
	if err := w.dev.BindUpdate(); err != nil {
		return err
	}
	if err := w.out(); err != nil {
		return err
	}
	w.dev.SendKeepalivesToPeersWithCurrentKeypair()
	return nil
}

// woke is called when the device has slept. The clock this library measures its keys' age by stood still meanwhile, so it takes them for
// younger than they are, and the server would not hear what is sent with them: new ones are asked for at once.
func (w *Wire) woke() {
	if p := w.dev.LookupPeer(w.key); p != nil {
		p.ExpireCurrentKeypairs()
		_ = p.SendHandshakeInitiation(false)
	}
}

// slept says whether the clock on the wall has gone much further than the one that stands still in sleep.
func slept(was, is time.Time) bool {
	return !was.IsZero() && is.Round(0).Sub(was.Round(0))-is.Sub(was) > 10*time.Second
}

// Close ends the tunnel, and closes the device's own end.
func (w *Wire) Close() { w.dev.Close() }

// Pulse says how the tunnel is.
func (w *Wire) Pulse() (brain.Pulse, error) {
	var p brain.Pulse
	select {
	case <-w.dev.Wait():
		return p, ErrEnded
	default:
	}
	now := time.Now()
	if slept(w.seen, now) {
		w.woke()
	}
	w.seen = now
	s, err := w.dev.IpcGet()
	if err != nil {
		return p, err
	}
	var sec, nano int64
	for _, l := range strings.Split(s, "\n") {
		k, v, _ := strings.Cut(l, "=")
		switch k {
		case "last_handshake_time_sec":
			sec, _ = strconv.ParseInt(v, 10, 64)
		case "last_handshake_time_nsec":
			nano, _ = strconv.ParseInt(v, 10, 64)
		case "rx_bytes":
			p.In, _ = strconv.ParseUint(v, 10, 64)
		case "tx_bytes":
			p.Out, _ = strconv.ParseUint(v, 10, 64)
		}
	}
	if sec != 0 || nano != 0 {
		p.Answered = time.Unix(sec, nano)
	}
	return p, nil
}
