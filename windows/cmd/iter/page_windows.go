// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"

	"iter/windows/internal/win"
)

// The page is inside the program, and answered to its own view at an address of its own that leads nowhere else.
//
//go:embed Iter.html
var page []byte

const home = "https://iter.localhost/"

// What Microsoft's view is told: it shows one page, and has nothing to ask of the internet. No name can be looked up in it at all.
var orders = []string{
	`--host-resolver-rules="MAP * ~NOTFOUND"`, "--no-proxy-server", "--disable-background-networking", "--disable-component-update",
	"--disable-domain-reliability", "--disable-sync", "--no-pings", "--disable-breakpad",
	"--disable-features=msSmartScreenProtection,msWebOOUI,msPdfOOUI,AutofillServerCommunication,OptimizationHints",
}

type view struct {
	web    *edge.Chromium
	born   bool // it is being made
	alive  bool // the page has said hello
	falls  int
	fallen time.Time
}

// open makes the view, the first time the window is shown.
func (a *app) open() {
	if a.web != nil {
		_ = a.web.Show()
		a.web.Resize()
		a.web.Focus()
		return
	}
	if a.born {
		return
	}
	if v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil || v == "" {
		win.Say(a.w, "Iter", a.book.Say("win.webview"))
		a.leave()
		return
	}
	a.born = true
	w := edge.NewChromium()
	w.DataPath = filepath.Join(os.Getenv("LOCALAPPDATA"), "Iter", "Page")
	w.AdditionalBrowserArgs = orders
	w.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	w.SetErrorCallback(func(err error) { // the program ends after this: the tunnel stays as it is
		a.unseal()
		if a.born {
			win.Say(a.w, "Iter", a.book.Say("win.webview")+"\n\n"+err.Error())
			os.Exit(1)
		}
	})
	w.MessageCallback = func(m string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		a.later(func() { a.fromPage(m) })
	}
	w.WebResourceRequestedCallback = func(q *edge.ICoreWebView2WebResourceRequest, args *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		answer(w, q, args)
	}
	w.AcceleratorKeyCallback = a.key
	w.ProcessFailedCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2ProcessFailedEventArgs) {
		if kind, err := args.GetProcessFailedKind(); err == nil && kind <= edge.COREWEBVIEW2_PROCESS_FAILED_KIND_RENDER_PROCESS_EXITED {
			a.later(func() { a.fell(kind == edge.COREWEBVIEW2_PROCESS_FAILED_KIND_BROWSER_PROCESS_EXITED) })
		}
	}
	w.Embed(uintptr(a.w)) // returns when the view is there
	a.born = false
	if a.ended || w.GetController() == nil {
		return
	}
	a.web = w
	if c := w.GetController().GetICoreWebView2Controller3(); c != nil {
		_ = c.PutShouldDetectMonitorScaleChanges(true)
	}
	if s, err := w.GetSettings(); err == nil {
		_ = s.PutAreDevToolsEnabled(false)
		_ = s.PutAreDefaultContextMenusEnabled(false)
		_ = s.PutIsStatusBarEnabled(false)
		_ = s.PutIsZoomControlEnabled(false)
		_ = s.PutAreHostObjectsAllowed(false)
		_ = s.PutIsBuiltInErrorPageEnabled(false)
		_ = s.PutAreBrowserAcceleratorKeysEnabled(false)
	}
	_ = w.PutIsGeneralAutofillEnabled(false)
	_ = w.PutIsPasswordAutosaveEnabled(false)
	_ = w.PutIsSwipeNavigationEnabled(false)
	_ = w.AllowExternalDrag(false)
	a.dress()
	w.PutZoomFactor(a.zoom())
	w.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	w.Resize()
	w.Navigate(home + "#" + a.book.Lang) // the page's own choice, once made, goes first
	if win.Visible(a.w) {
		w.Focus()
	} else {
		_ = w.Hide()
	}
}

// answer gives the page to its own address, and nothing to any other.
func answer(w *edge.Chromium, q *edge.ICoreWebView2WebResourceRequest, args *edge.ICoreWebView2WebResourceRequestedEventArgs) {
	uri, _ := q.GetUri()
	uri, _, _ = strings.Cut(uri, "#")
	if !strings.HasPrefix(uri, "http") {
		return
	}
	code, words, head, body := 404, "Not Found", "", []byte(nil)
	if method, _ := q.GetMethod(); uri == home && method == "GET" {
		code, words, body = 200, "OK", page
		head = "Content-Type: text/html; charset=utf-8\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nReferrer-Policy: no-referrer"
	}
	r, err := w.Environment().CreateWebResourceResponse(nil, code, words, head)
	if err != nil {
		return
	}
	defer func() { _ = r.Release() }()
	if body != nil {
		if r.PutByteContent(body) != nil {
			return
		}
	}
	_ = args.PutResponse(r)
}

// toPage says something to the page.
func (a *app) toPage(x any) {
	if a.web == nil || !a.alive {
		return
	}
	if b, err := json.Marshal(x); err == nil {
		a.web.Eval("Iter.hear(" + string(b) + ")")
	}
}

// fell is when Microsoft's view has stopped by itself: it is opened again, unless it keeps stopping.
func (a *app) fell(whole bool) {
	if time.Since(a.fallen) > time.Minute {
		a.falls = 0
	}
	a.fallen = time.Now()
	a.falls++
	a.alive = false
	if a.falls > 3 || a.web == nil {
		return
	}
	if !whole {
		a.web.Navigate(home + "#" + a.book.Lang)
		return
	}
	a.web = nil
	if win.Visible(a.w) {
		a.open()
	}
}

func (a *app) sized(small bool) {
	switch {
	case a.web == nil:
	case small:
		_ = a.web.Hide()
	default:
		_ = a.web.Show()
		a.web.Resize()
	}
}

func (a *app) moved() {
	if a.web != nil {
		_ = a.web.NotifyParentWindowPositionChanged()
	}
}

func (a *app) focus() {
	if a.web != nil && win.Visible(a.w) && !win.Small(a.w) {
		a.web.Focus()
	}
}

func (a *app) ground(rgb uint32) {
	if a.web != nil {
		a.web.SetBackgroundColour(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb), 255)
	}
}

// ---------- larger and smaller, as in a browser: Ctrl with plus, minus and nought ----------

var sizes = []float64{.8, .9, 1, 1.1, 1.25, 1.5, 1.75, 2}

func (a *app) zoom() float64 {
	z, err := strconv.ParseFloat(a.get("zoom", "1"), 64)
	if err != nil || z < sizes[0] || z > sizes[len(sizes)-1] {
		return 1
	}
	return z
}

func (a *app) key(k uint) bool {
	if !win.Held(0x11) || win.Held(0x12) {
		return false
	}
	z, now := a.zoom(), a.zoom()
	switch k {
	case 0xBB, 0x6B:
		for _, s := range sizes {
			if s > now+.01 {
				z = s
				break
			}
		}
	case 0xBD, 0x6D:
		for _, s := range sizes {
			if s < now-.01 {
				z = s
			}
		}
	case 0x30, 0x60:
		z = 1
	default:
		return false
	}
	a.set("zoom", strconv.FormatFloat(z, 'f', -1, 64))
	if a.web != nil {
		a.web.PutZoomFactor(z)
	}
	return true
}
