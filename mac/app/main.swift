// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
//
// Iter.app, the window and the seal in the menu bar. It shows Iter's page (docs/HOST.md) at an address of its own (iter://app/), from inside
// the app: every other address is refused. It has no rights of its own: the tunnel belongs to Iter's helper (iterd), which the Mac runs as
// its administrator, and the two speak through a socket that only the helper makes. If the window ends without warning, the tunnel stays
// as it is.

import Cocoa
import ServiceManagement
import WebKit

let socketPath = "/var/run/app.iter.tunnel.sock"

// MARK: - the few words the window says itself, in Iter's eight languages (app/native.json)

struct Words {
    var langs: [String] = ["en"]
    var words: [String: [String]] = [:]
    var countries: [String: [String]] = [:]
    var lang = "en"

    init() {
        guard let url = Bundle.main.url(forResource: "native", withExtension: "json"),
              let data = try? Data(contentsOf: url),
              let all = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else { return }
        langs = all["langs"] as? [String] ?? ["en"]
        words = all["words"] as? [String: [String]] ?? [:]
        countries = all["countries"] as? [String: [String]] ?? [:]
        let mine = Locale.preferredLanguages.first.map { String($0.prefix(2)) } ?? "en"
        lang = langs.contains(mine) ? mine : "en"
    }

    func say(_ key: String, country: String = "") -> String {
        guard let row = words[key], !row.isEmpty else { return key }
        let i = langs.firstIndex(of: lang) ?? 0
        let text = i < row.count && !row[i].isEmpty ? row[i] : row[0]
        return text.replacingOccurrences(of: "{country}", with: name(country))
    }

    /// a country's name in the language of the page
    func name(_ code: String) -> String {
        guard let row = countries[code], !row.isEmpty else { return code }
        let i = langs.firstIndex(of: lang) ?? 0
        return i < row.count && !row[i].isEmpty ? row[i] : row[0]
    }
}

// MARK: - the line to the helper: one JSON message a line

final class Line {
    private var fd: Int32 = -1
    var heard: (String) -> Void = { _ in }
    var gone: () -> Void = {}

    var open: Bool { fd >= 0 }

    func dial() -> Bool {
        let s = socket(AF_UNIX, SOCK_STREAM, 0)
        guard s >= 0 else { return false }
        var addr = sockaddr_un()
        addr.sun_family = sa_family_t(AF_UNIX)
        let path = Array(socketPath.utf8)
        withUnsafeMutableBytes(of: &addr.sun_path) { p in
            for (i, b) in path.prefix(p.count - 1).enumerated() { p[i] = b }
        }
        let ok = withUnsafePointer(to: &addr) {
            $0.withMemoryRebound(to: sockaddr.self, capacity: 1) { connect(s, $0, socklen_t(MemoryLayout<sockaddr_un>.size)) }
        }
        if ok != 0 {
            close(s)
            return false
        }
        var one: Int32 = 1
        setsockopt(s, SOL_SOCKET, SO_NOSIGPIPE, &one, socklen_t(MemoryLayout<Int32>.size))
        fd = s
        let t = Thread { [weak self] in self?.listen(s) }
        t.start()
        return true
    }

    private func listen(_ s: Int32) {
        var pending = Data()
        var buf = [UInt8](repeating: 0, count: 65536)
        while true {
            let n = read(s, &buf, buf.count)
            if n <= 0 { break }
            pending.append(contentsOf: buf[0..<n])
            while let i = pending.firstIndex(of: 10) {
                let line = pending.subdata(in: pending.startIndex..<i)
                pending.removeSubrange(pending.startIndex...i)
                if let text = String(data: line, encoding: .utf8), !text.isEmpty {
                    DispatchQueue.main.async { self.heard(text) }
                }
            }
        }
        DispatchQueue.main.async {
            if self.fd == s {
                close(s)
                self.fd = -1
            }
            self.gone()
        }
    }

    func say(_ text: String) {
        guard fd >= 0 else { return }
        var d = Data(text.utf8)
        d.append(10)
        d.withUnsafeBytes { p in
            var off = 0
            while off < p.count {
                let n = write(fd, p.baseAddress! + off, p.count - off)
                if n <= 0 { break }
                off += n
            }
        }
    }

    func say(_ object: [String: Any]) {
        if let d = try? JSONSerialization.data(withJSONObject: object), let s = String(data: d, encoding: .utf8) { say(s) }
    }
}

// MARK: - the page, served from inside the app

final class Pages: NSObject, WKURLSchemeHandler {
    func webView(_ webView: WKWebView, start task: WKURLSchemeTask) {
        guard let url = task.request.url, url.scheme == "iter", url.host == "app",
              url.path == "/" || url.path == "/Iter.html",
              let file = Bundle.main.url(forResource: "Iter", withExtension: "html"),
              let data = try? Data(contentsOf: file) else {
            task.didFailWithError(NSError(domain: "iter", code: 404))
            return
        }
        let r = HTTPURLResponse(url: url, statusCode: 200, httpVersion: "HTTP/1.1",
                                headerFields: ["Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store"])!
        task.didReceive(r)
        task.didReceive(data)
        task.didFinish()
    }

    func webView(_ webView: WKWebView, stop task: WKURLSchemeTask) {}
}

// MARK: - the app

final class App: NSObject, NSApplicationDelegate, NSWindowDelegate, WKScriptMessageHandler, WKNavigationDelegate, WKUIDelegate {
    var window: NSWindow!
    var web: WKWebView!
    let line = Line()
    var words = Words()
    var bar: NSStatusItem?
    var alive = false                 // the page has said hello
    var waiting: [String] = []        // what the page is to hear once it is there
    var state: [String: Any] = ["t": "state", "state": "off", "country": ""]
    var stateLine = #"{"t":"state","state":"off","country":""}"#
    var leaving = false
    let d = UserDefaults.standard

    var tray: Bool {
        get { d.object(forKey: "tray") as? Bool ?? true }
        set { d.set(newValue, forKey: "tray") }
    }

    func applicationDidFinishLaunching(_ note: Notification) {
        if let l = d.string(forKey: "lang"), words.langs.contains(l) { words.lang = l }
        menus()
        let config = WKWebViewConfiguration()
        config.setURLSchemeHandler(Pages(), forURLScheme: "iter")
        config.userContentController.add(self, name: "iter")
        config.websiteDataStore = .default()
        let size = NSSize(width: d.object(forKey: "w") as? Double ?? 1180, height: d.object(forKey: "h") as? Double ?? 780)
        window = NSWindow(contentRect: NSRect(origin: .zero, size: size), styleMask: [.titled, .closable, .miniaturizable, .resizable],
                          backing: .buffered, defer: false)
        window.title = "Iter"
        window.minSize = NSSize(width: 360, height: 560)
        window.delegate = self
        window.setFrameAutosaveName("Iter")
        if !window.setFrameUsingName("Iter") { window.center() }
        web = WKWebView(frame: window.contentView!.bounds, configuration: config)
        web.autoresizingMask = [.width, .height]
        web.navigationDelegate = self
        web.uiDelegate = self
        web.setValue(false, forKey: "drawsBackground")
        window.contentView!.addSubview(web)
        window.backgroundColor = NSColor(calibratedRed: 0.055, green: 0.06, blue: 0.125, alpha: 1)
        var address = "iter://app/Iter.html"
        if let l = d.string(forKey: "lang") ?? installedLang() { address += "#" + l }
        web.load(URLRequest(url: URL(string: address)!))
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
        line.heard = { [weak self] in self?.fromHelper($0) }
        line.gone = { [weak self] in self?.lost() }
        join()
        seal()
        DistributedNotificationCenter.default().addObserver(self, selector: #selector(looked), name: NSNotification.Name("AppleInterfaceThemeChangedNotification"), object: nil)
    }

    /// the language chosen while installing, if any (the installer leaves it for the window)
    func installedLang() -> String? {
        guard let s = try? String(contentsOfFile: "/Library/Application Support/Iter/lang", encoding: .utf8) else { return nil }
        let l = s.trimmingCharacters(in: .whitespacesAndNewlines)
        return words.langs.contains(l) ? l : nil
    }

    // the way to the helper, made again whenever it breaks
    func join() {
        if line.open { return }
        if line.dial() {
            line.say(["t": "here", "quiet": false])
            if alive { line.say(["t": "hello"]) }
        } else {
            DispatchQueue.main.asyncAfter(deadline: .now() + 1.5) { [weak self] in self?.join() }
        }
    }

    func lost() {
        if !leaving {
            DispatchQueue.main.asyncAfter(deadline: .now() + 1) { [weak self] in self?.join() }
        }
    }

    // MARK: menus

    func menus() {
        let main = NSMenu()
        let appItem = NSMenuItem()
        main.addItem(appItem)
        let app = NSMenu()
        app.addItem(withTitle: "Iter", action: nil, keyEquivalent: "").isEnabled = false
        app.addItem(.separator())
        app.addItem(withTitle: words.say("tray.quit"), action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        appItem.submenu = app
        let editItem = NSMenuItem()
        main.addItem(editItem)
        let edit = NSMenu(title: "Edit")
        edit.addItem(withTitle: "Cut", action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: "Copy", action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: "Paste", action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: "Select All", action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        editItem.submenu = edit
        let winItem = NSMenuItem()
        main.addItem(winItem)
        let win = NSMenu(title: "Window")
        win.addItem(withTitle: "Minimize", action: #selector(NSWindow.performMiniaturize(_:)), keyEquivalent: "m")
        win.addItem(withTitle: "Close", action: #selector(NSWindow.performClose(_:)), keyEquivalent: "w")
        winItem.submenu = win
        NSApp.mainMenu = main
    }

    // MARK: the seal in the menu bar, by Day and by Night, off and on

    @objc func looked() { seal() }

    func night(_ v: NSView?) -> Bool {
        let a = v?.effectiveAppearance ?? NSApp.effectiveAppearance
        return a.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua
    }

    func seal() {
        if !tray {
            if let b = bar { NSStatusBar.system.removeStatusItem(b) }
            bar = nil
            return
        }
        if bar == nil {
            bar = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        }
        guard let b = bar, let button = b.button else { return }
        let st = state["state"] as? String ?? "off"
        let on = st == "on"
        let name = (night(button) ? "bar-" : "bar-day-") + (on ? "on" : "off")
        if let img = NSImage(named: name) {
            img.size = NSSize(width: 18, height: 18)
            button.image = img
        }
        let country = state["country"] as? String ?? ""
        button.toolTip = words.say(on ? "tray.is.on" : st == "lost" ? "tray.is.lost" : "tray.is.off", country: country)
        let m = NSMenu()
        m.addItem(withTitle: words.say("tray.open"), action: #selector(show), keyEquivalent: "")
        m.addItem(.separator())
        if st == "off" {
            let last = d.string(forKey: "country") ?? ""
            if !last.isEmpty { m.addItem(withTitle: words.say("tray.connect", country: last), action: #selector(connectLast), keyEquivalent: "") }
        } else {
            m.addItem(withTitle: words.say("tray.off"), action: #selector(turnOff), keyEquivalent: "")
        }
        m.addItem(.separator())
        m.addItem(withTitle: words.say("tray.quit"), action: #selector(NSApplication.terminate(_:)), keyEquivalent: "")
        for i in m.items { i.target = i.action == #selector(NSApplication.terminate(_:)) ? (NSApp as AnyObject) : (self as AnyObject) }
        b.menu = m
    }

    @objc func show() {
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    @objc func connectLast() {
        let company = d.string(forKey: "company") ?? ""
        let country = d.string(forKey: "country") ?? ""
        if !company.isEmpty && !country.isEmpty { line.say(["t": "connect", "company": company, "country": country]) } else { show() }
    }

    @objc func turnOff() { line.say(["t": "off"]) }

    // MARK: the page's words

    func userContentController(_ c: WKUserContentController, didReceive message: WKScriptMessage) {
        guard let raw = message.body as? String, let data = raw.data(using: .utf8),
              let m = try? JSONSerialization.jsonObject(with: data) as? [String: Any], let t = m["t"] as? String else { return }
        switch t {
        case "hello":
            alive = true
            toPage(stateLine)
            for w in waiting { toPage(w) }
            waiting = []
        case "page":
            if let l = m["lang"] as? String, words.langs.contains(l) {
                words.lang = l
                d.set(l, forKey: "lang")
                menus()
            }
            if let c = m["company"] as? String { d.set(c, forKey: "company") }
            if let c = m["country"] as? String { d.set(c, forKey: "country") }
            seal()
            return
        case "load":
            load(company: m["company"] as? String ?? "", country: m["country"] as? String ?? "")
            return
        case "show":
            if m["what"] as? String == "tray" {
                tray = m["on"] as? Bool ?? true
                seal()
            }
            return
        case "when":
            atSignIn(m["when"] as? String ?? "press")
        case "agreed":
            return
        case "quit":
            leave()
            return
        default:
            break
        }
        line.say(raw)
    }

    /// asks for a WireGuard file and hands its words to the helper: the window keeps nothing of it
    func load(company: String, country: String) {
        let p = NSOpenPanel()
        p.title = words.say("co.load")
        p.allowsMultipleSelection = false
        p.canChooseDirectories = false
        p.allowedFileTypes = ["conf"]
        p.beginSheetModal(for: window) { [weak self] r in
            guard let self, r == .OK, let url = p.url else { return }
            guard let data = try? Data(contentsOf: url), data.count <= 16384 else {
                self.toPage(#"{"t":"said","what":"bad"}"#)
                return
            }
            self.line.say(["t": "load", "company": company, "country": country, "text": data.base64EncodedString()])
        }
    }

    /// opens Iter's window at sign in, or not; whether Iter connects then is the helper's to decide
    func atSignIn(_ when: String) {
        if #available(macOS 13.0, *) {
            let s = SMAppService.mainApp
            if when == "signin" || when == "wifi" {
                try? s.register()
            } else if s.status == .enabled {
                try? s.unregister()
            }
        }
    }

    // MARK: the helper's words

    func fromHelper(_ raw: String) {
        guard let data = raw.data(using: .utf8), var m = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let t = m["t"] as? String else { return }
        switch t {
        case "state":
            state = m
            stateLine = raw
            toPage(raw)
            seal()
        case "device":
            m["tray"] = tray
            m["dot"] = false
            if let d2 = try? JSONSerialization.data(withJSONObject: m), let s = String(data: d2, encoding: .utf8) { toPage(s) }
        default:
            toPage(raw)
        }
    }

    func toPage(_ json: String) {
        guard alive else {
            waiting.append(json)
            return
        }
        web.evaluateJavaScript("window.Iter && Iter.hear(" + json + ")", completionHandler: nil)
    }

    // MARK: leaving

    func leave() {
        leaving = true
        line.say(["t": "quit"])
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { NSApp.terminate(nil) }
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        let st = state["state"] as? String ?? "off"
        if leaving || st == "off" || !alive {
            return .terminateNow
        }
        show()
        toPage(#"{"t":"ask","what":"quit"}"#)   // the page asks; its yes comes back as quit
        return .terminateCancel
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        show()
        return true
    }

    func windowShouldClose(_ sender: NSWindow) -> Bool {
        window.orderOut(nil)     // the window goes; Iter stays, by its seal in the menu bar and in the Dock
        return false
    }

    func windowDidEndLiveResize(_ notification: Notification) {
        d.set(Double(window.frame.width), forKey: "w")
        d.set(Double(window.frame.height), forKey: "h")
    }

    // MARK: every other address is refused

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        let u = action.request.url
        decisionHandler(u?.scheme == "iter" && u?.host == "app" ? .allow : .cancel)
    }

    func webView(_ webView: WKWebView, createWebViewWith c: WKWebViewConfiguration, for a: WKNavigationAction, windowFeatures w: WKWindowFeatures) -> WKWebView? {
        nil
    }
}

let app = NSApplication.shared
let delegate = App()
app.delegate = delegate
app.setActivationPolicy(.regular)
app.run()
