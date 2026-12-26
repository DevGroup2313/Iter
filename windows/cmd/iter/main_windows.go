// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Iter.exe is the window and the seal by the clock. It shows the page and passes its words on to the service that owns the tunnel; it
// has no rights of its own, and if it ends without warning the tunnel stays as it is.
package main

import (
	"errors"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"iter/internal/native"
	"iter/windows/internal/win"
)

const class = "IterWindow"

// A link of another app may name a country, and nothing else: iter:FR, iter://country/FR
var link = regexp.MustCompile(`^iter:(?://)?(?:country/)?([A-Za-z]{2})/?$`)

func main() {
	runtime.LockOSThread()
	word, quiet := "open", false
	for _, x := range os.Args[1:] {
		if m := link.FindStringSubmatch(x); m != nil && native.IsCountry(strings.ToUpper(m[1])) {
			word = "go " + strings.ToUpper(m[1])
		}
		switch x {
		case "/quiet": // by Windows, when the person signs in
			quiet = true
		case "/leave": // by the installer, before it changes or removes anything
			leave()
			return
		}
	}
	// one window for each person signed in: a second start only wakes the first
	_, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\Iter.Window`))
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if quiet {
			return
		}
		for range 50 {
			if _, ok := win.Tell(class, word, 3000); ok {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		return
	}
	win.DarkMenus()
	a := &app{quiet: quiet}
	if err := a.make(); err != nil {
		win.Say(0, "Iter", err.Error())
		os.Exit(1)
	}
	if !quiet {
		a.told(word)
	}
	go a.speak()
	win.Loop()
}

// leave asks the window that is open to end, and waits until it has.
func leave() {
	w, ok := win.Tell(class, "leave", 3000)
	if !ok {
		return
	}
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(w, &id); err != nil {
		return
	}
	p, err := windows.OpenProcess(windows.SYNCHRONIZE, false, id)
	if err != nil {
		return
	}
	_, _ = windows.WaitForSingleObject(p, 8000)
	_ = windows.CloseHandle(p)
}
