// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
//
// Iter.app, the window and the seal in the menu bar. It shows Iter's page (docs/HOST.md) at an address of its own (iter://app/), from inside
// the app: every other address is refused. It has no rights of its own: the tunnel belongs to Iter's helper (iterd), which the Mac runs as
// its administrator, and the two speak through a socket that only the helper makes. If the window ends without warning, the tunnel stays
// as it is.

import Cocoa
import CoreLocation
import CoreWLAN
import ServiceManagement
import UniformTypeIdentifiers
import WebKit

let socketPath = "/var/run/app.iter.tunnel.sock"
let own = "app.iter.mac"
let signedIn = CommandLine.arguments.contains("--signed-in")     // the Mac itself opened Iter, because a person signed in (pkg/app.iter.window.plist)

func colour(_ x: Int) -> NSColor {
    NSColor(srgbRed: CGFloat(x >> 16 & 255) / 255, green: CGFloat(x >> 8 & 255) / 255, blue: CGFloat(x & 255) / 255, alpha: 1)
}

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

// MARK: - the name of the Wi-Fi network: a Mac tells it only to a program that the person has allowed to know where the Mac is

final class Place: NSObject, CLLocationManagerDelegate, CWEventDelegate {
    private let person = CLLocationManager()
    private let card = CWWiFiClient.shared()
    var changed: () -> Void = {}

    func start() {
        person.delegate = self
        card.delegate = self
        try? card.startMonitoringEvent(with: .ssidDidChange)
    }

    var name: String { card.interface()?.ssid() ?? "" }
    var allowed: Bool { person.authorizationStatus == .authorizedAlways }

    /// asks the person; a Mac asks only once, and after that the place where it is allowed is opened
    func ask() {
        if person.authorizationStatus == .notDetermined {
            NSApp.activate(ignoringOtherApps: true)
            person.requestWhenInUseAuthorization()
            person.startUpdatingLocation()     // the Mac may wait with its question until something is asked of it; where it is, Iter never reads
        } else if !allowed, let pane = URL(string: "x-apple.systempreferences:com.apple.preference.security?Privacy_LocationServices") {
            NSWorkspace.shared.open(pane)
        }
    }

    func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        if manager.authorizationStatus != .notDetermined { manager.stopUpdatingLocation() }
        DispatchQueue.main.async { self.changed() }
    }

    func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) { manager.stopUpdatingLocation() }

    func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {}

    func ssidDidChangeForWiFiInterface(withName interfaceName: String) { DispatchQueue.main.async { self.changed() } }
}

// MARK: - a key of the notice: raised from what it lies on, it rises under the pointer and sinks under the hand, as the page's keys do

final class Key: NSView {
    private let body = NSView(), label = NSTextField(labelWithString: ""), face = CAGradientLayer(), rest: CGFloat = 5
    private let go: () -> Void

    init(_ text: String, night: Bool, gold: Bool, go: @escaping () -> Void) {
        self.go = go
        super.init(frame: .zero)
        body.wantsLayer = true
        body.layer?.masksToBounds = false
        face.colors = (gold ? [0xe9cf94, 0xd2ae66] : night ? [0x302d47, 0x232136] : [0xffffff, 0xefecf9]).map { colour($0).cgColor }
        face.startPoint = CGPoint(x: 0.5, y: 1)
        face.endPoint = CGPoint(x: 0.5, y: 0)
        face.cornerRadius = 11
        face.borderWidth = 1
        face.borderColor = colour(night ? 0x8d7a50 : 0xcdb67c).cgColor
        face.shadowColor = colour(night ? 0x000000 : 0x1c225c).cgColor
        face.shadowOpacity = night ? 0.6 : 0.26
        face.shadowRadius = 4
        face.shadowOffset = CGSize(width: 0, height: -2.5)
        body.layer?.addSublayer(face)
        label.stringValue = text
        label.font = .systemFont(ofSize: 13, weight: .semibold)
        label.textColor = colour(gold ? 0x2a2114 : night ? 0xefe6d4 : 0x20284e)
        label.alignment = .center
        body.addSubview(label)
        addSubview(body)
        toolTip = nil
        setAccessibilityElement(true)
        setAccessibilityRole(.button)
        setAccessibilityLabel(text)
    }

    required init?(coder: NSCoder) { nil }

    override var intrinsicContentSize: NSSize { NSSize(width: ceil(label.intrinsicContentSize.width) + 30, height: 34 + 2 * rest) }
    override var acceptsFirstResponder: Bool { NSApp.isFullKeyboardAccessEnabled }      // as every key of the Mac's own
    override var focusRingMaskBounds: NSRect { bounds.insetBy(dx: 0, dy: rest) }
    override func drawFocusRingMask() { NSBezierPath(roundedRect: focusRingMaskBounds, xRadius: 11, yRadius: 11).fill() }
    override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }

    override func layout() {
        super.layout()
        body.frame = NSRect(x: 0, y: rest, width: bounds.width, height: bounds.height - 2 * rest)
        let h = label.intrinsicContentSize.height
        label.frame = NSRect(x: 8, y: (body.bounds.height - h) / 2, width: body.bounds.width - 16, height: h)
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        face.frame = body.bounds
        CATransaction.commit()
    }

    override func updateTrackingAreas() {
        super.updateTrackingAreas()
        for a in trackingAreas { removeTrackingArea(a) }
        addTrackingArea(NSTrackingArea(rect: .zero, options: [.mouseEnteredAndExited, .activeAlways, .inVisibleRect], owner: self))
    }

    private func rise(_ y: CGFloat) {
        NSAnimationContext.runAnimationGroup { c in
            c.duration = NSWorkspace.shared.accessibilityDisplayShouldReduceMotion ? 0 : 0.2
            c.timingFunction = CAMediaTimingFunction(controlPoints: 0.2, 0.75, 0.25, 1)
            body.animator().setFrameOrigin(NSPoint(x: 0, y: rest + y))
        }
    }

    override func mouseEntered(with event: NSEvent) { rise(3) }
    override func mouseExited(with event: NSEvent) { rise(0) }
    override func mouseDown(with event: NSEvent) { rise(-1.5) }
    override func mouseUp(with event: NSEvent) {
        let on = bounds.contains(convert(event.locationInWindow, from: nil))
        rise(on ? 3 : 0)
        if on { go() }
    }
    override func keyDown(with event: NSEvent) { if [36, 49, 76].contains(event.keyCode) { go() } else { super.keyDown(with: event) } }
    override func accessibilityPerformPress() -> Bool { go(); return true }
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
    let place = Place()
    var words = Words()
    var bar: NSStatusItem?
    var notice: NSPopover?
    var watches: [NSKeyValueObservation] = []
    var barWatch: NSKeyValueObservation?
    var alive = false                 // the page has said hello
    var waiting: [String] = []        // what the page is to hear once it is there
    var state: [String: Any] = ["t": "state", "state": "off", "country": ""]
    var stateLine = #"{"t":"state","state":"off","country":""}"#
    var leaving = false
    var quiet = signedIn              // said to the helper as Iter begins: the person signed in, and did not open it
    var misses = 0                    // how often the helper was not there
    let d = UserDefaults.standard

    var tray: Bool {
        get { d.object(forKey: "tray") as? Bool ?? true }
        set { d.set(newValue, forKey: "tray") }
    }

    func applicationDidFinishLaunching(_ note: Notification) {
        if let l = d.string(forKey: "lang"), words.langs.contains(l) { words.lang = l }
        if #available(macOS 13.0, *), SMAppService.mainApp.status == .enabled { try? SMAppService.mainApp.unregister() }   // as build 3 did it
        menus()
        make()
        if !signedIn { show() }
        line.heard = { [weak self] in self?.fromHelper($0) }
        line.gone = { [weak self] in self?.lost() }
        place.changed = { [weak self] in self?.network() }
        place.start()
        join()
        seal()
        watches.append(NSApp.observe(\.effectiveAppearance) { [weak self] _, _ in
            DispatchQueue.main.async { self?.web.appearance = NSApp.effectiveAppearance }
        })
        DistributedNotificationCenter.default().addObserver(self, selector: #selector(show), name: NSNotification.Name(own + ".show"), object: nil)
    }

    func make() {
        let config = WKWebViewConfiguration()
        config.setURLSchemeHandler(Pages(), forURLScheme: "iter")
        config.userContentController.add(self, name: "iter")
        config.websiteDataStore = .default()
        let room = NSScreen.main?.visibleFrame.size ?? NSSize(width: 1240, height: 840)
        window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: min(1180, room.width - 40), height: min(780, room.height - 50)),
                          styleMask: [.titled, .closable, .miniaturizable, .resizable], backing: .buffered, defer: false)
        window.title = "Iter"
        window.titleVisibility = .hidden          // the page has the name engraved
        window.titlebarAppearsTransparent = true
        window.titlebarSeparatorStyle = .none
        window.isReleasedWhenClosed = false
        window.minSize = NSSize(width: 360, height: 560)
        window.delegate = self
        if !window.setFrameUsingName("Iter") { window.center() }     // the size and the place it had last
        window.setFrameAutosaveName("Iter")
        web = WKWebView(frame: window.contentView!.bounds, configuration: config)
        web.autoresizingMask = [.width, .height]
        web.navigationDelegate = self
        web.uiDelegate = self
        web.setValue(false, forKey: "drawsBackground")
        window.contentView!.addSubview(web)
        dress(d.string(forKey: "look") ?? (night(NSApp.effectiveAppearance) ? "night" : "day"))
        load()
    }

    func load() {
        alive = false
        var address = "iter://app/Iter.html"
        if let l = d.string(forKey: "lang") { address += "#" + l }
        web.load(URLRequest(url: URL(string: address)!))
    }

    /// gives the window the colours of the page, by Day and by Night; the page itself still sees how the Mac is set
    func dress(_ look: String) {
        let ground = colour(look == "night" ? 0x11101b : 0xf2f1fb)
        window.appearance = NSAppearance(named: look == "night" ? .darkAqua : .aqua)
        window.backgroundColor = ground
        web.underPageBackgroundColor = ground
        web.appearance = NSApp.effectiveAppearance
    }

    // the way to the helper, made again whenever it breaks
    func join() {
        if line.open || leaving { return }
        if line.dial() {
            line.say(["t": "here", "quiet": quiet])
            if alive { line.say(["t": "hello"]) }
            network()
        } else {
            lost()
        }
    }

    func lost() {
        if leaving { return }
        misses += 1
        if misses == 5 { missing() }
        DispatchQueue.main.asyncAfter(deadline: .now() + (misses < 40 ? 1.2 : 10)) { [weak self] in self?.join() }
    }

    /// the part of Iter that owns the tunnel is not there: the page says so
    func missing() {
        stateLine = #"{"t":"state","state":"off","country":"","err":"err.mac"}"#
        state = ["t": "state", "state": "off", "country": ""]
        toPage(stateLine)
        seal()
    }

    /// says what the Wi-Fi network is called, or that the Mac would tell it if the person allowed that
    func network() {
        let name = place.name
        line.say(["t": "ssid", "name": name, "ask": name.isEmpty && !place.allowed])
    }

    // MARK: menus

    func menus() {
        let main = NSMenu()
        let appItem = NSMenuItem()
        main.addItem(appItem)
        let app = NSMenu()
        app.addItem(withTitle: words.say("menu.hide"), action: #selector(NSApplication.hide(_:)), keyEquivalent: "h")
        app.addItem(.separator())
        app.addItem(withTitle: words.say("tray.quit"), action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        appItem.submenu = app
        let editItem = NSMenuItem()
        main.addItem(editItem)
        let edit = NSMenu(title: words.say("menu.edit"))
        edit.addItem(withTitle: words.say("menu.cut"), action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: words.say("menu.copy"), action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: words.say("menu.paste"), action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: words.say("menu.all"), action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        editItem.submenu = edit
        let winItem = NSMenuItem()
        main.addItem(winItem)
        let win = NSMenu(title: words.say("menu.window"))
        win.addItem(withTitle: words.say("menu.min"), action: #selector(NSWindow.performMiniaturize(_:)), keyEquivalent: "m")
        win.addItem(withTitle: words.say("menu.close"), action: #selector(NSWindow.performClose(_:)), keyEquivalent: "w")
        winItem.submenu = win
        NSApp.mainMenu = main
    }

    // MARK: the seal in the menu bar, by Day and by Night, off and on

    func night(_ a: NSAppearance) -> Bool { a.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua }

    func seal() {
        if !tray {
            if let b = bar { NSStatusBar.system.removeStatusItem(b) }
            bar = nil
            barWatch = nil
            return
        }
        if bar == nil {
            bar = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
            barWatch = bar?.button?.observe(\.effectiveAppearance) { [weak self] _, _ in DispatchQueue.main.async { self?.seal() } }
        }
        guard let b = bar, let button = b.button else { return }
        let st = state["state"] as? String ?? "off"
        let on = st == "on"
        let name = (night(button.effectiveAppearance) ? "bar-" : "bar-day-") + (on ? "on" : "off")
        if let img = NSImage(named: name) {
            img.size = NSSize(width: 18, height: 18)
            button.image = img
        }
        let country = state["country"] as? String ?? ""
        let stands = words.say(on ? "tray.is.on" : st == "lost" ? "tray.is.lost" : "tray.is.off", country: country)
        button.toolTip = stands
        button.setAccessibilityLabel(stands)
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
        notice?.close()
        if NSApp.activationPolicy() != .regular { NSApp.setActivationPolicy(.regular) }
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    @objc func connectLast() {
        let company = d.string(forKey: "company") ?? ""
        let country = d.string(forKey: "country") ?? ""
        if !company.isEmpty && !country.isEmpty { line.say(["t": "connect", "company": company, "country": country]) } else { show() }
    }

    @objc func turnOff() { line.say(["t": "off"]) }

    // MARK: the notice under the seal: the connection is lost and the internet blocked, for a person who does not see the page

    func tell() {
        guard state["state"] as? String == "lost" else {
            notice?.close()
            notice = nil
            return
        }
        DispatchQueue.main.asyncAfter(deadline: .now() + 2.5) { [weak self] in
            guard let self, self.state["state"] as? String == "lost", self.notice == nil, !(self.window.isVisible && NSApp.isActive) else { return }
            guard let button = self.bar?.button, button.window != nil else {
                self.window.orderFrontRegardless()     // without the seal, the window itself says it; what the person types goes where it went
                return
            }
            let p = NSPopover()
            p.behavior = .applicationDefined
            p.animates = !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
            p.contentViewController = self.sheet(for: p)
            p.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
            self.notice = p
        }
    }

    func sheet(for p: NSPopover) -> NSViewController {
        let dark = d.string(forKey: "look").map { $0 == "night" } ?? night(NSApp.effectiveAppearance), ink = colour(dark ? 0xefe6d4 : 0x20284e)
        p.appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
        let title = NSTextField(labelWithString: words.say("st.lost")), text = NSTextField(wrappingLabelWithString: words.say("st.lost.p"))
        let plain = NSFont.systemFont(ofSize: 18, weight: .semibold)
        title.font = plain.fontDescriptor.withDesign(.serif).flatMap { NSFont(descriptor: $0, size: 18) } ?? plain
        title.textColor = ink
        text.font = .systemFont(ofSize: 13)
        text.textColor = ink
        let keys = NSStackView(views: [
            Key(words.say("tray.open"), night: dark, gold: true) { [weak self] in self?.show() },
            Key(words.say("key.unblock"), night: dark, gold: false) { [weak self] in
                self?.line.say(["t": "unblock"])
                self?.notice?.close()
            }])
        keys.spacing = 12
        // measured here to the last point: left to itself, the bubble took the width of the keys alone and cut the words short
        let side: CGFloat = 20, wide = max(300, ceil(keys.fittingSize.width)), all = NSView()
        text.preferredMaxLayoutWidth = wide
        for v in [title, text, keys] as [NSView] {
            v.translatesAutoresizingMaskIntoConstraints = false
            all.addSubview(v)
            v.leadingAnchor.constraint(equalTo: all.leadingAnchor, constant: side).isActive = true
        }
        NSLayoutConstraint.activate([
            all.widthAnchor.constraint(equalToConstant: wide + 2 * side),
            title.topAnchor.constraint(equalTo: all.topAnchor, constant: 18),
            text.topAnchor.constraint(equalTo: title.bottomAnchor, constant: 8),
            text.widthAnchor.constraint(equalToConstant: wide),
            keys.topAnchor.constraint(equalTo: text.bottomAnchor, constant: 10),
            keys.bottomAnchor.constraint(equalTo: all.bottomAnchor, constant: -14)])
        all.layoutSubtreeIfNeeded()
        let c = NSViewController()
        c.view = all
        c.preferredContentSize = all.fittingSize
        p.contentSize = all.fittingSize
        return c
    }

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
            if let l = m["look"] as? String, l == "day" || l == "night" {
                d.set(l, forKey: "look")
                dress(l)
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
        case "wifi-ask":
            place.ask()
            return
        case "connect":
            if !line.open {
                missing()
                if #available(macOS 13.0, *) { SMAppService.openSystemSettingsLoginItems() }     // where the person allows it
            }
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
        p.allowedContentTypes = [UTType(filenameExtension: "conf") ?? .data]
        p.beginSheetModal(for: window) { [weak self] r in
            guard let self, r == .OK, let url = p.url else { return }
            guard let data = try? Data(contentsOf: url), data.count <= 16384 else {
                self.toPage(#"{"t":"said","what":"bad"}"#)
                return
            }
            self.line.say(["t": "load", "company": company, "country": country, "text": data.base64EncodedString()])
        }
    }

    // MARK: the helper's words

    func fromHelper(_ raw: String) {
        guard let data = raw.data(using: .utf8), var m = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let t = m["t"] as? String else { return }
        switch t {
        case "state":
            misses = 0
            quiet = false
            state = m
            stateLine = raw
            toPage(raw)
            seal()
            tell()
        case "ssid":
            network()
        case "device":
            d.set(m["when"] as? String ?? "press", forKey: "when")     // whether the Mac is to open Iter when this person signs in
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

    /// a link of another app may ask Iter for a country, and for nothing else (iter:FR, iter://country/FR): the page shows it, and connects only
    /// when a person presses. The Mac may bring the link before the window is made.
    func application(_ application: NSApplication, open urls: [URL]) {
        for u in urls {
            let link = u.absoluteString.lowercased()
            guard link.range(of: "^iter:(//)?(country/)?[a-z]{2}/?$", options: .regularExpression) != nil else { continue }
            let c = link.hasSuffix("/") ? link.dropLast().suffix(2) : link.suffix(2)
            toPage(#"{"t":"pick","country":""# + c.uppercased() + #""}"#)
        }
        if window != nil { show() }
    }

    // MARK: leaving

    func leave() {
        leaving = true
        line.say(["t": "quit"])
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { NSApp.terminate(nil) }
    }

    /// why the Mac asks Iter to end, if it is the Mac that asks
    func reason() -> OSType {
        let why = NSAppleEventManager.shared().currentAppleEvent?.attributeDescriptor(forKeyword: 0x7768_793f)     // 'why?'
        return why.map { $0.typeCodeValue != 0 ? $0.typeCodeValue : $0.enumCodeValue } ?? 0
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        switch reason() {
        case 0x6c6f_676f, 0x726c_676f:                                // 'logo', 'rlgo': the person signs out, and Iter goes too
            if !leaving { line.say(["t": "quit"]) }
            return .terminateNow
        case 0x7265_7374, 0x7272_7374, 0x7368_7574, 0x7273_646e:      // 'rest', 'rrst', 'shut', 'rsdn': the tunnel stays until the Mac is down
            return .terminateNow
        default:
            break
        }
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

    /// the Mac may end the page's own program when memory is short: the page is then opened again
    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { load() }

    // MARK: every other address is refused

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        let u = action.request.url
        decisionHandler(u?.scheme == "iter" && u?.host == "app" ? .allow : .cancel)
    }

    func webView(_ webView: WKWebView, createWebViewWith c: WKWebViewConfiguration, for a: WKNavigationAction, windowFeatures w: WKWindowFeatures) -> WKWebView? {
        nil
    }
}

if signedIn, !["signin", "wifi"].contains(UserDefaults.standard.string(forKey: "when") ?? "") { exit(0) }     // the person never asked for that
let only = open(NSTemporaryDirectory() + own + ".lock", O_CREAT | O_RDWR | O_CLOEXEC, 0o600)
if only >= 0, flock(only, LOCK_EX | LOCK_NB) != 0 {                    // Iter is here already: it shows itself
    if !signedIn { DistributedNotificationCenter.default().postNotificationName(NSNotification.Name(own + ".show"), object: nil, userInfo: nil, deliverImmediately: true) }
    exit(0)
}
let app = NSApplication.shared
let delegate = App()
app.delegate = delegate
app.setActivationPolicy(signedIn && delegate.tray ? .accessory : .regular)     // opened by the Mac, Iter is only its seal in the menu bar
app.run()
