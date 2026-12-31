// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package setup is how Iter's helper stands on a Mac: where its things are, whether it is to go on holding the internet while a newer one is
// being put in its place, and how it takes itself off when its window has been thrown away.
package setup

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"

	"iter/mac/internal/sock"
	"iter/mac/internal/tool"
)

const (
	// Dir is Iter's own folder, which only the administrator reads.
	Dir       = "/Library/Application Support/Iter"
	service   = "system/app.iter.tunnel"
	helper    = "/Library/PrivilegedHelperTools/app.iter.tunnel"
	launchctl = "/bin/launchctl"
)

// two words may be left for the helper in its own folder, where nobody but the administrator can write, just before it is told to end
const (
	stay  = "stay"  // a newer helper is being put in its place (pkg/scripts/preinstall)
	leave = "leave" // Iter is being taken off this Mac
)

func said(word string) bool { return os.Remove(filepath.Join(Dir, word)) == nil }

// Begin forgets words that were meant for a helper before this one.
func Begin() { said(stay); said(leave) }

// Stays says whether the internet is to stay held although this helper ends.
func Stays() bool { return said(stay) }

// Leaves says whether the helper ends because Iter is being taken off this Mac.
func Leaves() bool { return said(leave) }

// Stop ends the helper that runs, from outside it, and waits until it is gone.
func Stop() {
	_ = os.WriteFile(filepath.Join(Dir, leave), nil, 0o600)
	_, _ = tool.Run("", launchctl, "bootout", service)
	for range 100 {
		if _, err := tool.Run("", launchctl, "print", service); err != nil {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

var window = -1 // the folder of Iter's window, kept open, so that it can be asked where it went

// Gone says whether Iter's window has been thrown away, and not only been moved to another place.
func Gone() bool {
	here := strings.TrimSuffix(sock.Window, "/Contents/MacOS/Iter")
	if _, err := os.Lstat(here); !errors.Is(err, fs.ErrNotExist) {
		if fd, err := unix.Open(here, unix.O_EVTONLY|unix.O_CLOEXEC, 0); err == nil {
			if window >= 0 {
				_ = unix.Close(window)
			}
			window = fd
		}
		return false
	}
	if window < 0 {
		return true
	}
	const getpath = 50 // F_GETPATH
	b := make([]byte, 1024)
	if _, _, no := unix.Syscall(unix.SYS_FCNTL, uintptr(window), getpath, uintptr(unsafe.Pointer(&b[0]))); no != 0 {
		return true
	}
	now := unix.ByteSliceToString(b)
	_, err := os.Lstat(now)
	return err != nil || strings.Contains(now, "/.Trash")
}

// Uninstall takes away everything Iter has put on this Mac, and at last the helper itself. Nothing may be held any more.
func Uninstall() {
	people()
	for _, p := range []string{"/Library/LaunchDaemons/app.iter.tunnel.plist", "/Library/LaunchAgents/app.iter.window.plist", helper, sock.Path} {
		_ = os.Remove(p)
	}
	_ = os.RemoveAll(Dir)
	_, _ = tool.Run("", "/usr/sbin/pkgutil", "--forget", "app.iter.pkg")
	c := exec.Command(launchctl, "bootout", service) // if this is the helper, it is ended now: nothing can be done after it
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	_ = c.Run()
}

// people takes away what the window kept for each person of this Mac: its place, its look, its language, the last country chosen. A person's
// folder is theirs to arrange, so nothing is followed out of it.
func people() {
	list, _ := os.ReadDir("/Users")
	for _, p := range list {
		if !p.IsDir() || p.Name() == "Shared" || strings.HasPrefix(p.Name(), ".") {
			continue
		}
		root, err := os.OpenRoot(filepath.Join("/Users", p.Name()))
		if err != nil {
			continue
		}
		for _, name := range []string{"Preferences/app.iter.mac.plist", "WebKit/app.iter.mac", "Caches/app.iter.mac", "HTTPStorages/app.iter.mac", "Saved Application State/app.iter.mac.savedState"} {
			_ = root.RemoveAll("Library/" + name)
		}
		_ = root.Close()
	}
}
