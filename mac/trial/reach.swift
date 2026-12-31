// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
// Speaks with some sites through Apple's own network library, as Safari does, for as many seconds as it is told, and writes down each
// answer with its time. It is how the trial learns whether the block holds what the library had open before, and what it opens meanwhile.
// 203.0.113.9 is a place that is nowhere on the internet: only the trial's made-up server answers for it, at the other end of the tunnel.
import Foundation
import Network

setvbuf(stdout, nil, _IOLBF, 0)
let long = Double(CommandLine.arguments.dropFirst().first ?? "20") ?? 20
let lock = NSLock()
func say(_ who: String, _ what: String) { lock.lock(); print(String(format: "%.3f %@ %@", Date().timeIntervalSince1970, who, what)); lock.unlock() }

final class Talk {
    let name: String, c: NWConnection, ask: Data, q = DispatchQueue(label: "talk")
    var up = false, ended = false
    init(_ name: String, _ host: String, _ port: UInt16, _ p: NWParameters, _ ask: Data) {
        self.name = name; self.ask = ask
        c = NWConnection(host: NWEndpoint.Host(host), port: NWEndpoint.Port(rawValue: port)!, using: p)
        c.stateUpdateHandler = { [weak self] s in
            guard let self else { return }
            switch s {
            case .ready: self.up = true; say(name, "ready by \(self.c.currentPath?.availableInterfaces.first?.name ?? "?")"); self.listen()
            case .waiting(let e): say(name, "waiting \(e)")
            case .failed(let e): self.ended = true; say(name, "failed \(e)")
            default: break
            }
        }
        c.viabilityUpdateHandler = { say(name, "viable \($0)") }
        c.betterPathUpdateHandler = { if $0 { say(name, "sees a better path") } }
        c.start(queue: q)
    }
    func listen() {
        c.receive(minimumIncompleteLength: 1, maximumLength: 65536) { [weak self] d, _, done, e in
            guard let self else { return }
            if let d, !d.isEmpty { say(self.name, "heard \(d.count)") }
            if e == nil && !(done && self.c.parameters.defaultProtocolStack.transportProtocol is NWProtocolTCP.Options) { self.listen() } else { self.ended = true; say(self.name, "ended \(e.map { "\($0)" } ?? "")") }
        }
    }
    func say_() { q.async { if self.up && !self.ended { self.c.send(content: self.ask, completion: .contentProcessed { e in if let e { say(self.name, "not sent \(e)") } }) } } }
    func close() { c.cancel() }
}

final class Told: NSObject, URLSessionTaskDelegate {
    let name: String
    init(_ name: String) { self.name = name }
    func urlSession(_ s: URLSession, task: URLSessionTask, didFinishCollecting m: URLSessionTaskMetrics) {
        if let t = m.transactionMetrics.last { say(name, "by \(t.networkProtocolName ?? "nothing"), \(t.isReusedConnection ? "the same connection" : "a new connection")") }
    }
}
func page(_ s: URLSession, _ name: String, _ url: String, _ three: Bool) {
    var r = URLRequest(url: URL(string: url)!, cachePolicy: .reloadIgnoringLocalAndRemoteCacheData, timeoutInterval: 4)
    if #available(macOS 11.3, *) { r.assumesHTTP3Capable = three }
    s.dataTask(with: r) { _, a, e in say(name, a != nil ? "heard \((a as! HTTPURLResponse).statusCode)" : "nothing: \((e as NSError?)?.code ?? 0)") }.resume()
}
func get(_ host: String) -> Data { Data("GET /cdn-cgi/trace HTTP/1.1\r\nHost: \(host)\r\nConnection: keep-alive\r\n\r\n".utf8) }
let clock = Data([0x23] + [UInt8](repeating: 0, count: 47))

let old = [Talk("old-tcp", "1.1.1.1", 443, .tls, get("1.1.1.1")), Talk("old-udp", "162.159.200.1", 123, .udp, clock)]
let quiet = [Talk("quiet-tcp", "1.0.0.1", 443, .tls, get("1.0.0.1")), Talk("quiet-udp", "162.159.200.123", 123, .udp, clock)] // these speak once in twenty seconds
let web = URLSession(configuration: .ephemeral, delegate: Told("old-web"), delegateQueue: nil)
let web3 = URLSession(configuration: .ephemeral, delegate: Told("old-web3"), delegateQueue: nil)
page(web, "old-web", "https://1.1.1.1/cdn-cgi/trace", false); page(web3, "old-web3", "https://cloudflare-quic.com/cdn-cgi/trace", true)
let paths = NWPathMonitor()
paths.pathUpdateHandler = { p in say("path", "\(p.status) \(p.availableInterfaces.map { $0.name }.joined(separator: ",")) names \(p.supportsDNS) v4 \(p.supportsIPv4) v6 \(p.supportsIPv6)") }
paths.start(queue: DispatchQueue(label: "path"))
var new: [Talk] = [], n = 0
let end = Date().addingTimeInterval(long)
let tick = Timer(timeInterval: 0.5, repeats: true) { _ in
    n += 1
    old.forEach { $0.say_() }
    if n % 40 == 6 { quiet.forEach { $0.say_() } }
    page(web, "old-web", "https://1.1.1.1/cdn-cgi/trace", false)
    if n % 2 == 0 { page(web3, "old-web3", "https://cloudflare-quic.com/cdn-cgi/trace", true) }
    if n % 4 == 0 {
        new.forEach { $0.say_(); $0.close() }
        new = [Talk("new-tcp", "1.0.0.1", 443, .tls, get("1.0.0.1")), Talk("new-udp", "162.159.200.123", 123, .udp, clock), Talk("echo", "203.0.113.9", 7, .udp, Data("who".utf8))]
        page(URLSession(configuration: .ephemeral), "new-web", "https://1.0.0.1/cdn-cgi/trace", false)
    }
    if n % 4 == 2 { new.forEach { $0.say_() } }
    if Date() > end { exit(0) }
}
RunLoop.main.add(tick, forMode: .common)
RunLoop.main.run()
