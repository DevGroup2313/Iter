// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"iter/internal/desk"
	"iter/internal/native"
	"iter/internal/wgfile"
	"iter/windows/internal/win"
)

const (
	msgDo   = win.WM_APP + 1
	msgSeal = win.WM_APP + 2

	timeLost = 1 // the connection has been lost for a while
	timeWait = 2 // the service has not answered for a while

	keyIter = `Software\Iter`
	keyRun  = `Software\Microsoft\Windows\CurrentVersion\Run`
	keyLook = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
)

// app is the window: what it knows of the page, of the service, and of the person's wishes. Everything in it happens on one thread.
type app struct {
	w     windows.HWND
	quiet bool // started by Windows, not by the person; the service is told so once
	ended bool

	book      native.Book
	look      string // day or night, as the page is
	brush     windows.Handle
	company   string
	country   string
	tray, dot bool

	view           // the page (page_windows.go)
	line    *line  // the way to the service (service_windows.go)
	missing bool   // there is no such service
	asked   []byte // a connection asked for while there was none
	words   []any  // what the page is told once it knows how things stand
	st      desk.State

	icon   win.Icon // beside the clock (seal_windows.go)
	sealed bool
	taskb  uint32
	mark   windows.Handle // what the other apps look for

	mu   sync.Mutex
	todo []func()
}

func (a *app) make() error {
	a.st = desk.State{T: "state", State: "off"}
	a.look = a.get("look", map[bool]string{true: "night", false: "day"}[dark("AppsUseLightTheme")])
	langs, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	a.book = native.Words(append([]string{a.get("lang", ""), installed()}, langs...)...)
	a.company, a.country = a.get("company", ""), a.get("country", "")
	a.tray, a.dot = a.get("tray", "1") == "1", a.get("dot", "0") == "1"
	a.taskb = win.Name("TaskbarCreated")
	dpi := int32(win.SystemDPI())
	work, _ := win.Work(win.Rect{Right: 1, Bottom: 1})
	width, height := min(1220*dpi/96, (work.Right-work.Left)*94/100), min(840*dpi/96, (work.Bottom-work.Top)*94/100)
	x, y := work.Left+(work.Right-work.Left-width)/2, work.Top+(work.Bottom-work.Top-height)/2
	w, err := win.Window(class, "Iter", "APP", win.Rect{Left: x, Top: y, Right: x + width, Bottom: y + height}, a.hear)
	if err != nil {
		return err
	}
	a.w = w
	var r win.Rect
	if n, _ := fmt.Sscan(a.get("place", ""), &r.Left, &r.Top, &r.Right, &r.Bottom); n == 4 && r.Right-r.Left > 200 && r.Bottom-r.Top > 200 {
		if _, seen := win.Work(r); seen {
			win.PlaceAgain(w, r)
		}
	}
	a.dress()
	a.seal()
	return nil
}

// ---------- the person's wishes, kept for each person in the registry; nothing private is among them ----------

func (a *app) get(name, or string) string {
	k, err := registry.OpenKey(registry.CURRENT_USER, keyIter, registry.QUERY_VALUE)
	if err != nil {
		return or
	}
	defer k.Close()
	if s, _, err := k.GetStringValue(name); err == nil {
		return s
	}
	return or
}

func (a *app) set(name, value string) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, keyIter, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if value == "" {
		_ = k.DeleteValue(name)
		return
	}
	_ = k.SetStringValue(name, value)
}

// installed is the language chosen in the installer.
func installed() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, keyIter, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, _ := k.GetStringValue("lang")
	return s
}

func dark(which string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, keyLook, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue(which)
	return err == nil && v == 0
}

// atSignIn has Windows start Iter, without its window, when the person signs in.
func atSignIn(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, keyRun, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if on {
		_ = k.SetStringValue("Iter", windows.EscapeArg(exe)+" /quiet")
	} else {
		_ = k.DeleteValue("Iter")
	}
}

func yes(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

// ---------- one thread ----------

// later runs something on the window's thread.
func (a *app) later(f func()) {
	a.mu.Lock()
	a.todo = append(a.todo, f)
	a.mu.Unlock()
	win.Post(a.w, msgDo, 0, 0)
}

func (a *app) do() {
	a.mu.Lock()
	all := a.todo
	a.todo = nil
	a.mu.Unlock()
	for _, f := range all {
		f()
	}
}

func (a *app) hear(w windows.HWND, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case msgDo:
		a.do()
		return 0
	case msgSeal:
		a.pressed(uint32(lp&0xffff), int(int16(wp)), int(int16(wp>>16)))
		return 0
	case win.WM_ERASEBKGND:
		if a.brush != 0 {
			win.Fill(w, wp, a.brush)
			return 1
		}
	case win.WM_GETMINMAXINFO:
		dpi := int32(win.DPI(w))
		win.At[win.MinMax](lp).MinTrack = win.Point{X: 420 * dpi / 96, Y: 560 * dpi / 96}
		return 0
	case win.WM_SIZE:
		a.sized(wp == win.SIZE_MINIMIZED)
		return 0
	case win.WM_MOVE:
		a.moved()
		return 0
	case win.WM_SETFOCUS:
		a.focus()
		return 0
	case win.WM_DPICHANGED:
		win.Place(w, *win.At[win.Rect](lp))
		return 0
	case win.WM_SETTINGCHANGE:
		win.DarkMenus()
		a.seal()
	case win.WM_COPYDATA:
		if word := win.Told(lp); word != "" {
			a.later(func() { a.told(word) })
			return 1
		}
	case win.WM_TIMER:
		win.Still(w, wp)
		if wp == timeLost {
			a.sayLost()
		} else {
			a.alone()
		}
		return 0
	case win.WM_CLOSE:
		a.shut()
		return 0
	case win.WM_ENDSESSION:
		if wp != 0 {
			a.leave()
		}
		return 0
	case win.WM_DESTROY:
		win.Quit()
		return 0
	}
	if m == a.taskb && m != 0 { // the taskbar is new: the seal has to be put there again
		a.sealed = false
		a.seal()
		return 0
	}
	return win.Default(w, m, wp, lp)
}

// told is a word from a second start of Iter, from the installer, or from a link in another app.
func (a *app) told(word string) {
	switch {
	case word == "leave":
		a.leave()
		return
	case len(word) == 5 && word[:3] == "go " && native.IsCountry(word[3:]):
		a.whenKnown(map[string]string{"t": "pick", "country": word[3:]})
	}
	a.show()
}

// ---------- showing and leaving ----------

func (a *app) show() {
	switch {
	case win.Small(a.w):
		win.Show(a.w, win.SW_RESTORE)
	case !win.Visible(a.w) && a.get("large", "0") == "1":
		win.Show(a.w, win.SW_SHOWMAXIMIZED)
	default:
		win.Show(a.w, win.SW_SHOW)
	}
	win.Front(a.w)
	a.open()
}

func (a *app) keepPlace() {
	if !win.Visible(a.w) {
		return
	}
	r, large := win.Placed(a.w)
	a.set("place", fmt.Sprint(r.Left, r.Top, r.Right, r.Bottom))
	a.set("large", yes(large))
}

// shut is the cross in the corner. With its seal beside the clock, Iter stays there; without it, there would be no way back, so Iter ends.
func (a *app) shut() {
	a.keepPlace()
	if !a.tray {
		a.askLeave()
		return
	}
	win.Show(a.w, win.SW_HIDE)
	a.sized(true)
	if a.get("stays", "0") != "1" { // said once
		a.set("stays", "1")
		a.icon.Notice("Iter", a.book.Say("tray.stays"), win.Image("APP", false, win.DPI(a.w)))
	}
}

// askLeave ends Iter, after a question if the tunnel is open.
func (a *app) askLeave() {
	if a.st.State == "off" {
		a.leave()
		return
	}
	a.show()
	a.whenKnown(map[string]string{"t": "ask", "what": "quit"})
}

func (a *app) leave() {
	if a.ended {
		return
	}
	a.ended = true
	a.keepPlace()
	win.Show(a.w, win.SW_HIDE)
	a.unseal()
	a.forApps("")
	if a.line != nil {
		a.line.say(map[string]string{"t": "quit"})
		a.line.finish()
	}
	if a.born {
		os.Exit(0) // the view was still being made
	}
	win.Destroy(a.w)
}

// dress gives the window the colours of the page.
func (a *app) dress() {
	bar, text := uint32(0xf2f1fb), uint32(0x20284e)
	if a.look == "night" {
		bar, text = 0x11101b, 0xefe6d4
	}
	win.Dress(a.w, a.look == "night", bar, text)
	if a.brush != 0 {
		win.Drop(a.brush)
	}
	a.brush = win.Brush(bar)
	a.ground(bar)
}

// ---------- the page's words ----------

type said struct {
	T       string `json:"t"`
	Lang    string `json:"lang"`
	Look    string `json:"look"`
	Country string `json:"country"`
	Company string `json:"company"`
	What    string `json:"what"`
	When    string `json:"when"`
	On      bool   `json:"on"`
}

func (a *app) fromPage(raw string) {
	var m said
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	switch m.T {
	case "hello":
		a.alive = true
		a.toPage(a.st)
	case "page":
		if m.Look == "day" || m.Look == "night" {
			if m.Look != a.look {
				a.look = m.Look
				a.dress()
			}
			a.set("look", m.Look)
		}
		a.book = native.Words(m.Lang)
		a.company, a.country = m.Company, m.Country
		a.set("lang", a.book.Lang)
		a.set("company", m.Company)
		a.set("country", m.Country)
		a.seal()
		return
	case "load":
		a.load(m.Company, m.Country)
		return
	case "show":
		if m.What == "tray" {
			a.tray = m.On
			a.set("tray", yes(m.On))
			a.seal()
		} else if m.What == "dot" {
			a.dot = m.On
			a.set("dot", yes(m.On))
			a.apps()
		}
		return
	case "when":
		atSignIn(m.When == "signin" || m.When == "wifi")
	case "agreed":
		return
	case "quit":
		a.leave()
		return
	}
	if a.line != nil {
		a.line.raw([]byte(raw))
	} else if m.T == "connect" {
		a.mend([]byte(raw))
	}
}

// load asks for a file, and hands its words to the service. The window keeps nothing of it.
func (a *app) load(company, country string) {
	path := win.File(a.w, a.book.Say("co.load"), a.book.Say("file.kind"), "*.conf")
	if path == "" {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		a.toPage(map[string]string{"t": "said", "what": "bad"})
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, wgfile.Limit+1))
	if err != nil || len(b) > wgfile.Limit {
		a.toPage(map[string]string{"t": "said", "what": "bad"})
		return
	}
	if a.line == nil {
		s := a.st
		s.Err = "err.other"
		a.toPage(s)
		return
	}
	a.line.say(map[string]string{"t": "load", "company": company, "country": country, "text": base64.StdEncoding.EncodeToString(b)})
}

// ---------- the service's words ----------

func (a *app) fromService(raw string) {
	var m struct {
		T    string `json:"t"`
		When string `json:"when"`
	}
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	switch m.T {
	case "state":
		was := a.st.State
		var s desk.State
		if json.Unmarshal([]byte(raw), &s) != nil {
			return
		}
		a.st = s
		a.toPage(json.RawMessage(raw))
		if a.alive {
			for _, w := range a.words {
				a.toPage(w)
			}
			a.words = nil
		}
		a.seal()
		a.apps()
		if s.State == "lost" && was != "lost" {
			win.Timer(a.w, timeLost, 5000)
		} else if s.State != "lost" {
			win.Still(a.w, timeLost)
		}
	case "device":
		var d map[string]any
		if json.Unmarshal([]byte(raw), &d) != nil {
			return
		}
		d["tray"], d["dot"] = a.tray, a.dot
		a.toPage(d)
		atSignIn(m.When == "signin" || m.When == "wifi")
	default:
		a.toPage(json.RawMessage(raw))
	}
}

// whenKnown says something to the page: now, if it is there and knows how the tunnel stands; else as soon as it does.
func (a *app) whenKnown(x any) {
	if a.alive && a.line != nil {
		a.toPage(x)
		return
	}
	a.words = append(a.words, x)
	win.Timer(a.w, timeWait, 4000)
}

// alone is when the service has said nothing for a while.
func (a *app) alone() {
	if a.line == nil && a.st.State != "off" {
		a.st = desk.State{T: "state", State: "off", Err: "err.other"}
		a.toPage(a.st)
		a.seal()
		a.apps()
	}
	if a.alive {
		for _, w := range a.words {
			a.toPage(w)
		}
		a.words = nil
	}
}
