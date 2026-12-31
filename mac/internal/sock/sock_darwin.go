// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package sock is where Iter's window speaks with Iter's helper on a Mac: a socket of the computer's own, which the helper alone makes. The
// helper answers nobody but Iter's own window, from where Iter is installed, and the computer's administrator (root).
package sock

import (
	"errors"
	"net"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Path is the socket's place.
const Path = "/var/run/app.iter.tunnel.sock"

// Window is where Iter's window is installed.
const Window = "/Applications/Iter.app/Contents/MacOS/Iter"

// Listen makes the socket anew. Anyone may knock; Caller says who is let in.
func Listen() (net.Listener, error) {
	_ = os.Remove(Path)
	l, err := net.Listen("unix", Path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(Path, 0o666); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

// Dial is the way to the helper, for the trial.
func Dial() (net.Conn, error) { return net.Dial("unix", Path) }

// Caller says whether the one who knocks may speak: the administrator, or Iter's own window.
func Caller(c net.Conn) error {
	u, ok := c.(*net.UnixConn)
	if !ok {
		return errors.New("not a socket of this computer")
	}
	raw, err := u.SyscallConn()
	if err != nil {
		return err
	}
	var pid int
	var cred *unix.Xucred
	var e1, e2 error
	if err := raw.Control(func(fd uintptr) {
		cred, e1 = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		pid, e2 = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	}); err != nil {
		return err
	}
	if e1 != nil || e2 != nil {
		return errors.Join(e1, e2)
	}
	if cred.Uid == 0 {
		return nil
	}
	if p, err := program(pid); err == nil && p == Window {
		return nil
	}
	return errors.New("not Iter's window")
}

// program is the program a process runs, by the kernel's own knowledge of the file: what a process says of itself (kern.procargs2) lies in
// its own memory, where it could write another name.
func program(pid int) (string, error) {
	const info, one, path = 336, 2, 11 // SYS_proc_info, PROC_INFO_CALL_PIDINFO, PROC_PIDPATHINFO
	b := make([]byte, 4096)
	_, _, no := unix.Syscall6(info, one, uintptr(pid), path, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if no != 0 {
		return "", no
	}
	return unix.ByteSliceToString(b), nil
}
