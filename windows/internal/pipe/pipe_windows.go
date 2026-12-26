// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package pipe joins Iter's window and Iter's service on this computer. The window makes sure it speaks to the service, and the
// service that it is spoken to by the window; neither can be reached from another computer.
package pipe

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/ipc/namedpipe"
)

// Only an administrator can make a pipe of this name.
const name = `\\.\pipe\ProtectedPrefix\Administrators\Iter`

// What a person signed in to this computer may do with it: read and write, but not make another one like it.
const mayUse = windows.FILE_GENERIC_READ | windows.FILE_WRITE_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA | windows.SYNCHRONIZE

// Listen opens the service's end.
func Listen() (net.Listener, error) {
	sd, err := windows.SecurityDescriptorFromString("O:SYG:SYD:P(D;;GA;;;NU)(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x12019b;;;IU)")
	if err != nil {
		return nil, err
	}
	return (&namedpipe.ListenConfig{SecurityDescriptor: sd, InputBufferSize: 1 << 16, OutputBufferSize: 1 << 16}).Listen(name)
}

// Dial opens the window's end.
func Dial() (*os.File, error) {
	path := windows.StringToUTF16Ptr(name)
	h, err := windows.CreateFile(path, mayUse, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err != nil {
		return nil, err
	}
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err == nil {
		var owner *windows.SID
		if owner, _, err = sd.Owner(); err == nil && !owner.IsWellKnown(windows.WinLocalSystemSid) {
			err = errors.New("the pipe is not the service's")
		}
	}
	if err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	return os.NewFile(uintptr(h), name), nil
}

// Caller checks who is at the other end: Iter's own window, from the folder this program is in, or an administrator.
func Caller(c net.Conn) error {
	p, ok := c.(interface{ Handle() windows.Handle })
	if !ok {
		return errors.New("not a pipe")
	}
	var id uint32
	if err := windows.GetNamedPipeClientProcessId(p.Handle(), &id); err != nil {
		return err
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return err
	}
	me, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.EqualFold(windows.UTF16ToString(buf[:n]), filepath.Join(filepath.Dir(me), "Iter.exe")) {
		return nil
	}
	var t windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &t); err != nil {
		return err
	}
	defer t.Close()
	if t.IsElevated() {
		return nil
	}
	return errors.New("the caller is not Iter's window")
}
