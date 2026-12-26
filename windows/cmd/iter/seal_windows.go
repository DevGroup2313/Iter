// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"golang.org/x/sys/windows"

	"iter/windows/internal/win"
)

// ---------- the seal beside the clock: the globe whole while Iter is off, open while it is on ----------

func (a *app) tip() string {
	switch a.st.State {
	case "on":
		return a.book.Say("tray.is.on", a.st.Country)
	case "lost":
		return a.book.Say("tray.is.lost")
	case "opening":
		return "Iter: " + a.book.Say("st.opening")
	case "closing":
		return "Iter: " + a.book.Say("st.closing")
	}
	return a.book.Say("tray.is.off")
}

func (a *app) seal() {
	if !a.tray || a.ended {
		a.unseal()
		return
	}
	name := "DAY"
	if dark("SystemUsesLightTheme") {
		name = "NIGHT"
	}
	if a.st.State == "on" {
		name += "_ON"
	} else {
		name += "_OFF"
	}
	a.icon.Window, a.icon.ID, a.icon.Message = a.w, 1, msgSeal
	a.icon.Icon = win.Image(name, true, win.SystemDPI())
	if a.sealed && a.icon.Seal(a.tip(), true) {
		return
	}
	a.sealed = a.icon.Seal(a.tip(), false)
}

func (a *app) unseal() {
	if a.sealed {
		a.icon.Gone()
		a.sealed = false
	}
}

const (
	itemOpen = iota + 1
	itemConnect
	itemOff
	itemFree
	itemLeave
)

// pressed is a press on the seal: the left button opens the window, the right one the menu.
func (a *app) pressed(what uint32, x, y int) {
	switch what {
	case win.NIN_SELECT, win.NIN_KEYSELECT, win.NIN_BALLOONUSERCLICK:
		a.show()
		return
	case win.WM_CONTEXTMENU:
	default:
		return
	}
	items := []win.Item{{Words: a.tip(), Off: true}, {}, {ID: itemOpen, Words: a.book.Say("tray.open"), Main: true}}
	switch a.st.State {
	case "off":
		if a.country != "" && a.company != "" && a.line != nil {
			items = append(items, win.Item{ID: itemConnect, Words: a.book.Say("tray.connect", a.country)})
		}
	case "lost":
		items = append(items, win.Item{ID: itemFree, Words: a.book.Say("key.unblock")})
	default:
		items = append(items, win.Item{ID: itemOff, Words: a.book.Say("tray.off")})
	}
	items = append(items, win.Item{}, win.Item{ID: itemLeave, Words: a.book.Say("tray.quit")})
	switch win.Menu(a.w, x, y, items) {
	case itemOpen:
		a.show()
	case itemConnect:
		if a.line != nil {
			a.line.say(map[string]string{"t": "connect", "country": a.country, "company": a.company})
		}
	case itemOff, itemFree:
		if a.line != nil {
			a.line.say(map[string]string{"t": "off"})
		}
	case itemLeave:
		a.askLeave()
	}
}

// sayLost tells the person, once, that the internet is held because the tunnel dropped and has not come back.
func (a *app) sayLost() {
	if a.st.State != "lost" || win.IsFront(a.w) {
		return
	}
	if a.sealed {
		a.icon.Notice(a.book.Say("st.lost"), a.book.Say("st.lost.p"), win.Image("APP", false, win.DPI(a.w)))
		return
	}
	a.show()
}

// ---------- the dot in the other apps: they look for a mark that is there only while Iter is on ----------

func (a *app) apps() {
	if a.dot && a.st.State == "on" {
		a.forApps(a.st.Country)
	} else {
		a.forApps("")
	}
}

func (a *app) forApps(country string) {
	a.set("on", country)
	if country != "" && a.mark == 0 {
		a.mark, _ = windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\IterIsOn`))
	} else if country == "" && a.mark != 0 {
		_ = windows.CloseHandle(a.mark)
		a.mark = 0
	}
}
