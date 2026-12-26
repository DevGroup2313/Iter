// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package win names the parts of Windows that Iter's window uses.
package win

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")

	registerClass   = user32.NewProc("RegisterClassExW")
	createWindow    = user32.NewProc("CreateWindowExW")
	defWindowProc   = user32.NewProc("DefWindowProcW")
	showWindow      = user32.NewProc("ShowWindow")
	setWindowPos    = user32.NewProc("SetWindowPos")
	getMessage      = user32.NewProc("GetMessageW")
	translate       = user32.NewProc("TranslateMessage")
	dispatch        = user32.NewProc("DispatchMessageW")
	postMessage     = user32.NewProc("PostMessageW")
	postQuit        = user32.NewProc("PostQuitMessage")
	sendTimeout     = user32.NewProc("SendMessageTimeoutW")
	findWindow      = user32.NewProc("FindWindowW")
	foreground      = user32.NewProc("SetForegroundWindow")
	getForeground   = user32.NewProc("GetForegroundWindow")
	allowForeground = user32.NewProc("AllowSetForegroundWindow")
	getPlacement    = user32.NewProc("GetWindowPlacement")
	setPlacement    = user32.NewProc("SetWindowPlacement")
	getKeyState     = user32.NewProc("GetKeyState")
	getClientRect   = user32.NewProc("GetClientRect")
	loadImage       = user32.NewProc("LoadImageW")
	loadCursor      = user32.NewProc("LoadCursorW")
	registerMessage = user32.NewProc("RegisterWindowMessageW")
	createMenu      = user32.NewProc("CreatePopupMenu")
	appendMenu      = user32.NewProc("AppendMenuW")
	defaultItem     = user32.NewProc("SetMenuDefaultItem")
	trackMenu       = user32.NewProc("TrackPopupMenuEx")
	destroyMenu     = user32.NewProc("DestroyMenu")
	setTimer        = user32.NewProc("SetTimer")
	killTimer       = user32.NewProc("KillTimer")
	isVisible       = user32.NewProc("IsWindowVisible")
	isIconic        = user32.NewProc("IsIconic")
	dpiForWindow    = user32.NewProc("GetDpiForWindow")
	dpiForSystem    = user32.NewProc("GetDpiForSystem")
	metricForDpi    = user32.NewProc("GetSystemMetricsForDpi")
	messageBox      = user32.NewProc("MessageBoxW")
	destroyWindow   = user32.NewProc("DestroyWindow")
	monitorFromRect = user32.NewProc("MonitorFromRect")
	monitorInfo     = user32.NewProc("GetMonitorInfoW")
	fillRect        = user32.NewProc("FillRect")
	createBrush     = gdi32.NewProc("CreateSolidBrush")
	deleteObject    = gdi32.NewProc("DeleteObject")
	notifyIcon      = shell32.NewProc("Shell_NotifyIconW")
	shellExecuteEx  = shell32.NewProc("ShellExecuteExW")
	openFileName    = comdlg32.NewProc("GetOpenFileNameW")
)

// What a window is told, and what it may be asked.
const (
	WM_DESTROY       = 0x0002
	WM_MOVE          = 0x0003
	WM_SIZE          = 0x0005
	WM_ACTIVATE      = 0x0006
	WM_SETFOCUS      = 0x0007
	WM_CLOSE         = 0x0010
	WM_ENDSESSION    = 0x0016
	WM_ERASEBKGND    = 0x0014
	WM_SETTINGCHANGE = 0x001A
	WM_GETMINMAXINFO = 0x0024
	WM_COPYDATA      = 0x004A
	WM_CONTEXTMENU   = 0x007B
	WM_TIMER         = 0x0113
	WM_DPICHANGED    = 0x02E0
	WM_USER          = 0x0400
	WM_APP           = 0x8000

	NIN_SELECT           = WM_USER
	NIN_KEYSELECT        = WM_USER + 1
	NIN_BALLOONUSERCLICK = WM_USER + 5

	SW_HIDE           = 0
	SW_SHOWNORMAL     = 1
	SW_SHOWMAXIMIZED  = 3
	SW_SHOWNOACTIVATE = 4
	SW_SHOW           = 5
	SW_RESTORE        = 9

	SIZE_MINIMIZED = 1

	overlapped = 0x00CF0000
)

// Rect, Point and Msg are Windows' own.
type (
	Rect  struct{ Left, Top, Right, Bottom int32 }
	Point struct{ X, Y int32 }
	Msg   struct {
		Window         windows.HWND
		Message        uint32
		WParam, LParam uintptr
		Time           uint32
		At             Point
		Private        uint32
	}
	wndClass struct {
		size, style                        uint32
		proc                               uintptr
		classExtra, windowExtra            int32
		instance, icon, cursor, background windows.Handle
		menu, name                         *uint16
		small                              windows.Handle
	}
	placement struct {
		size, flags, show uint32
		min, max          Point
		normal            Rect
	}
	monitor struct {
		size       uint32
		area, work Rect
		flags      uint32
	}
	// MinMax is how small and how large a window may be made.
	MinMax struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack Point }
	// CopyData is a word from another program.
	CopyData struct {
		Kind uintptr
		Size uint32
		Data *byte
	}
	// Icon is the seal beside the clock.
	Icon struct {
		size     uint32
		Window   windows.HWND
		ID       uint32
		Flags    uint32
		Message  uint32
		Icon     windows.Handle
		tip      [128]uint16
		state    uint32
		mask     uint32
		info     [256]uint16
		version  uint32
		title    [64]uint16
		infoKind uint32
		guid     windows.GUID
		balloon  windows.Handle
	}
	openFile struct {
		size                 uint32
		owner                windows.HWND
		instance             windows.Handle
		filter, customFilter *uint16
		maxCustom, filterAt  uint32
		file                 *uint16
		maxFile              uint32
		fileTitle            *uint16
		maxFileTitle         uint32
		folder, title        *uint16
		flags                uint32
		fileOffset, extAt    uint16
		ext                  *uint16
		data, hook           uintptr
		template             *uint16
		reserved1            uintptr
		reserved2, flagsEx   uint32
	}
	execute struct {
		size, mask                 uint32
		window                     windows.HWND
		verb, file, params, folder *uint16
		show                       int32
		instance                   windows.Handle
		ids                        uintptr
		class                      *uint16
		classKey                   windows.Handle
		hotKey                     uint32
		icon                       windows.Handle
		process                    windows.Handle
	}
)

// Windows refuses a structure of the wrong size: these stop the build if one were.
var (
	_ [80]byte  = [unsafe.Sizeof(wndClass{})]byte{}
	_ [976]byte = [unsafe.Sizeof(Icon{})]byte{}
	_ [152]byte = [unsafe.Sizeof(openFile{})]byte{}
	_ [112]byte = [unsafe.Sizeof(execute{})]byte{}
	_ [44]byte  = [unsafe.Sizeof(placement{})]byte{}
	_ [40]byte  = [unsafe.Sizeof(monitor{})]byte{}
	_ [40]byte  = [unsafe.Sizeof(MinMax{})]byte{}
)

func str(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p, _ = windows.UTF16PtrFromString("")
	}
	return p
}

func at(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }

func module() windows.Handle {
	var h windows.Handle
	_ = windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &h)
	return h
}

// Image loads one of the program's own icons, at the size Windows wants for this many dots to the inch.
func Image(name string, small bool, dpi uint32) windows.Handle {
	x, y := uintptr(11), uintptr(12) // SM_CXICON, SM_CYICON
	if small {
		x, y = 49, 50 // SM_CXSMICON, SM_CYSMICON
	}
	w, _, _ := metricForDpi.Call(x, uintptr(dpi))
	h, _, _ := metricForDpi.Call(y, uintptr(dpi))
	k := picture{name, w}
	if images[k] == 0 { // Windows' own store of images would give the first size it saw, whatever is asked
		i, _, _ := loadImage.Call(uintptr(module()), at(str(name)), 1, w, h, 0)
		images[k] = windows.Handle(i)
	}
	return images[k]
}

type picture struct {
	name string
	size uintptr
}

var images = map[picture]windows.Handle{}

// Window makes a window, not yet shown.
func Window(class, title, icon string, r Rect, proc func(windows.HWND, uint32, uintptr, uintptr) uintptr) (windows.HWND, error) {
	cursor, _, _ := loadCursor.Call(0, 32512)
	dpi := SystemDPI()
	c := wndClass{proc: windows.NewCallback(proc), instance: module(), icon: Image(icon, false, dpi), small: Image(icon, true, dpi), cursor: windows.Handle(cursor), name: str(class)}
	c.size = uint32(unsafe.Sizeof(c))
	if r, _, err := registerClass.Call(uintptr(unsafe.Pointer(&c))); r == 0 {
		return 0, err
	}
	h, _, err := createWindow.Call(0, at(c.name), at(str(title)), overlapped, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0, 0, uintptr(c.instance), 0)
	if h == 0 {
		return 0, err
	}
	return windows.HWND(h), nil
}

// Default lets Windows do what it always does.
func Default(w windows.HWND, m uint32, wp, lp uintptr) uintptr {
	r, _, _ := defWindowProc.Call(uintptr(w), uintptr(m), wp, lp)
	return r
}

// Loop runs until Quit.
func Loop() {
	var m Msg
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		_, _, _ = translate.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Quit ends the loop.
func Quit() { _, _, _ = postQuit.Call(0) }

// Post leaves a word for a window; Destroy takes a window away.
func Post(w windows.HWND, m uint32, wp, lp uintptr) {
	_, _, _ = postMessage.Call(uintptr(w), uintptr(m), wp, lp)
}
func Destroy(w windows.HWND) { _, _, _ = destroyWindow.Call(uintptr(w)) }

// Show shows or hides a window (SW_*); Visible and Small say how it is.
func Show(w windows.HWND, how int) { _, _, _ = showWindow.Call(uintptr(w), uintptr(how)) }
func Visible(w windows.HWND) bool  { r, _, _ := isVisible.Call(uintptr(w)); return r != 0 }
func Small(w windows.HWND) bool    { r, _, _ := isIconic.Call(uintptr(w)); return r != 0 }

// Front brings a window before the others; IsFront says whether it is there.
func Front(w windows.HWND)        { _, _, _ = foreground.Call(uintptr(w)) }
func IsFront(w windows.HWND) bool { r, _, _ := getForeground.Call(); return windows.HWND(r) == w }

// Place moves a window.
func Place(w windows.HWND, r Rect) {
	_, _, _ = setWindowPos.Call(uintptr(w), 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0014) // no change of order, no activation
}

// Placed says where a window is when it is neither maximised nor minimised, and whether it is maximised.
func Placed(w windows.HWND) (Rect, bool) {
	var p placement
	p.size = uint32(unsafe.Sizeof(p))
	_, _, _ = getPlacement.Call(uintptr(w), uintptr(unsafe.Pointer(&p)))
	return p.normal, p.show == SW_SHOWMAXIMIZED || p.flags&2 != 0 && p.show == 2
}

// PlaceAgain puts a hidden window where Placed found it, in the same measure.
func PlaceAgain(w windows.HWND, r Rect) {
	p := placement{normal: r}
	p.size = uint32(unsafe.Sizeof(p))
	_, _, _ = setPlacement.Call(uintptr(w), uintptr(unsafe.Pointer(&p)))
}

// Held says whether a key is held down.
func Held(key int) bool { r, _, _ := getKeyState.Call(uintptr(key)); return int16(r) < 0 }

// Work is the part of the nearest screen that windows may use. Seen says whether any of r is on a screen at all.
func Work(r Rect) (work Rect, seen bool) {
	h, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&r)), 0)
	seen = h != 0
	if !seen {
		h, _, _ = monitorFromRect.Call(uintptr(unsafe.Pointer(&r)), 1)
	}
	m := monitor{}
	m.size = uint32(unsafe.Sizeof(m))
	_, _, _ = monitorInfo.Call(h, uintptr(unsafe.Pointer(&m)))
	return m.work, seen
}

// DPI is how many dots go to an inch where the window is.
func DPI(w windows.HWND) uint32 {
	if r, _, _ := dpiForWindow.Call(uintptr(w)); r != 0 {
		return uint32(r)
	}
	return 96
}

// SystemDPI is the main screen's.
func SystemDPI() uint32 {
	if r, _, _ := dpiForSystem.Call(); r != 0 {
		return uint32(r)
	}
	return 96
}

// Brush is a colour to fill with, and Fill fills the window with it.
func Brush(rgb uint32) windows.Handle {
	r, _, _ := createBrush.Call(uintptr(BGR(rgb)))
	return windows.Handle(r)
}
func Drop(o windows.Handle) { _, _, _ = deleteObject.Call(uintptr(o)) }
func Fill(w windows.HWND, dc uintptr, b windows.Handle) {
	var r Rect
	_, _, _ = getClientRect.Call(uintptr(w), uintptr(unsafe.Pointer(&r)))
	_, _, _ = fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), uintptr(b))
}

// BGR is a colour in the order Windows keeps it.
func BGR(rgb uint32) uint32 { return rgb>>16&0xff | rgb&0xff00 | rgb&0xff<<16 }

// Dress gives a window's title bar the page's colours (from Windows 11; before it, only dark or light).
func Dress(w windows.HWND, dark bool, bar, text uint32) {
	var on uint32
	if dark {
		on = 1
	}
	bar, text = BGR(bar), BGR(text)
	for k, v := range map[uint32]*uint32{20: &on, 35: &bar, 34: &bar, 36: &text} {
		_ = windows.DwmSetWindowAttribute(w, k, unsafe.Pointer(v), 4)
	}
}

// Timer calls the window back with WM_TIMER; Still stops it.
func Timer(w windows.HWND, id uintptr, ms uint32) {
	_, _, _ = setTimer.Call(uintptr(w), id, uintptr(ms), 0)
}
func Still(w windows.HWND, id uintptr) { _, _, _ = killTimer.Call(uintptr(w), id) }

// Name gives a message its number, the same in every program.
func Name(s string) uint32 { r, _, _ := registerMessage.Call(at(str(s))); return uint32(r) }

// Tell hands a word to another window of a class, and says whether there was one.
func Tell(class, word string, wait uint32) (windows.HWND, bool) {
	h, _, _ := findWindow.Call(at(str(class)), 0)
	if h == 0 {
		return 0, false
	}
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(h), &id); err == nil {
		_, _, _ = allowForeground.Call(uintptr(id))
	}
	b := append([]byte(word), 0)
	c := CopyData{Kind: Word, Size: uint32(len(b)), Data: &b[0]}
	var out uintptr
	r, _, _ := sendTimeout.Call(h, WM_COPYDATA, 0, uintptr(unsafe.Pointer(&c)), 2, uintptr(wait), uintptr(unsafe.Pointer(&out)))
	return windows.HWND(h), r != 0
}

// Word marks a word of Iter's own.
const Word = 0x49544552

// Told reads such a word.
func Told(lp uintptr) string {
	c := *(**CopyData)(unsafe.Pointer(&lp))
	if c == nil || c.Kind != Word || c.Size == 0 || c.Size > 256 || c.Data == nil {
		return ""
	}
	return windows.ByteSliceToString(unsafe.Slice(c.Data, c.Size))
}

// At reads what a message points to.
func At[T any](lp uintptr) *T { return *(**T)(unsafe.Pointer(&lp)) }

// Item is one line of a menu; an empty one is a rule between two groups.
type Item struct {
	ID    int
	Words string
	Off   bool // it only says something
	Main  bool // what a press on the seal itself does
}

// Menu shows a menu at a place, and says which line was chosen.
func Menu(w windows.HWND, x, y int, items []Item) int {
	m, _, _ := createMenu.Call()
	if m == 0 {
		return 0
	}
	defer func() { _, _, _ = destroyMenu.Call(m) }()
	for _, i := range items {
		var flags uintptr
		if i.Words == "" {
			flags = 0x800
		} else if i.Off {
			flags = 0x3
		}
		_, _, _ = appendMenu.Call(m, flags, uintptr(i.ID), at(str(i.Words)))
		if i.Main {
			_, _, _ = defaultItem.Call(m, uintptr(i.ID), 0)
		}
	}
	Front(w)
	r, _, _ := trackMenu.Call(m, 0x0100|0x0080|0x0002, uintptr(x), uintptr(y), uintptr(w), 0) // give back the choice, send nothing, right button too
	Post(w, 0, 0, 0)
	return int(r)
}

// DarkMenus lets menus be dark where the person has chosen dark. Windows has no public name for it; it has kept these two places since
// version 1903, and where they are missing nothing happens.
func DarkMenus() {
	if windows.RtlGetVersion().BuildNumber < 18362 {
		return
	}
	for ordinal, args := range map[uintptr][]uintptr{135: {1}, 136: nil} {
		if p, err := windows.GetProcAddressByOrdinal(windows.Handle(uxtheme.Handle()), ordinal); err == nil {
			_, _, _ = syscall.SyscallN(p, args...)
		}
	}
}

func put(to []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(to) {
		u = u[:len(to)]
		u[len(u)-1] = 0
	}
	copy(to, u)
}

// Seal shows the seal beside the clock, or changes it.
func (i *Icon) Seal(tip string, again bool) bool {
	i.size = uint32(unsafe.Sizeof(*i))
	i.Flags = 0x1 | 0x2 | 0x4 | 0x80 // message, icon, tip, and show the tip
	i.tip = [128]uint16{}
	put(i.tip[:], tip)
	kind := uintptr(1)
	if !again {
		kind = 0
	}
	r, _, _ := notifyIcon.Call(kind, uintptr(unsafe.Pointer(i)))
	if r != 0 && !again {
		i.version = 4
		_, _, _ = notifyIcon.Call(4, uintptr(unsafe.Pointer(i)))
	}
	return r != 0
}

// Notice says something once, without a sound, and not while the person has asked for quiet.
func (i *Icon) Notice(title, words string, icon windows.Handle) {
	n := *i
	n.Flags, n.infoKind, n.balloon = 0x10, 0x4|0x10|0x20|0x80, icon
	put(n.title[:], title)
	put(n.info[:], words)
	_, _, _ = notifyIcon.Call(1, uintptr(unsafe.Pointer(&n)))
}

// Gone takes the seal away.
func (i *Icon) Gone() { _, _, _ = notifyIcon.Call(2, uintptr(unsafe.Pointer(i))) }

// Say shows a plain message, for when there is no page to show it in.
func Say(w windows.HWND, title, words string) {
	_, _, _ = messageBox.Call(uintptr(w), at(str(words)), at(str(title)), 0x40)
}

// File asks the person for a file of one kind.
func File(w windows.HWND, title, kind, pattern string) string {
	var filter []uint16
	for _, s := range []string{kind + " (" + pattern + ")", pattern, ""} {
		u, _ := windows.UTF16FromString(s)
		filter = append(filter, u...)
	}
	buf := make([]uint16, 4096)
	o := openFile{owner: w, filter: &filter[0], filterAt: 1, file: &buf[0], maxFile: uint32(len(buf)), title: str(title)}
	o.size = uint32(unsafe.Sizeof(o))
	o.flags = 0x80000 | 0x1000 | 0x800 | 0x4 | 0x8 | 0x2000000 // the usual window, a file that is there, no "read only", the folder unchanged, and not among the recent files
	r, _, _ := openFileName.Call(uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// ErrNo is the person's no when Windows asks whether a program may change this computer.
var ErrNo = errors.New("the answer was no")

// AsAdministrator runs a program with Windows' own question first, and gives its process.
func AsAdministrator(w windows.HWND, file, params string) (windows.Handle, error) {
	e := execute{mask: 0x40 | 0x400, window: w, verb: str("runas"), file: str(file), params: str(params), show: SW_HIDE} // keep the process, no messages of Windows' own
	e.size = uint32(unsafe.Sizeof(e))
	r, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&e)))
	if r == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return 0, ErrNo
		}
		return 0, err
	}
	return e.process, nil
}
