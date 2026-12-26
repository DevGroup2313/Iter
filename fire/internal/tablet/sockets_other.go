//go:build linux && !android

// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/tun"
)

// for the tests on an ordinary Linux computer

func sockets(conn.Bind) []int { return nil }

func shut(fd int) { _ = unix.Close(fd) }

// twin is another hold on the same network.
func twin(fd int) (int, error) { return unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0) }

func fromAndroid(fd int) (tun.Device, error) {
	t, _, err := tun.CreateUnmonitoredTUNFromFD(fd)
	return t, err
}
