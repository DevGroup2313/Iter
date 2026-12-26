// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/tun"
)

func sockets(b conn.Bind) []int {
	var out []int
	if s, ok := b.(*conn.StdNetBind); ok {
		if fd, err := s.PeekLookAtSocketFd4(); err == nil && fd >= 0 {
			out = append(out, fd)
		}
		if fd, err := s.PeekLookAtSocketFd6(); err == nil && fd >= 0 {
			out = append(out, fd)
		}
	}
	return out
}

func shut(fd int) { _ = unix.Close(fd) }

// twin is another hold on the same network.
func twin(fd int) (int, error) { return unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0) }

func fromAndroid(fd int) (tun.Device, error) {
	t, _, err := tun.CreateUnmonitoredTUNFromFD(fd)
	return t, err
}
