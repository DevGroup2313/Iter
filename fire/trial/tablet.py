# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""What the trial holds an Android emulator with: its shell, its log, what stands on its screen, Iter's page through the web view's own
testing door, the probe that tries to get out, and the count of what passes its real network cards. Python's standard library only."""
import base64, json, os, re, socket, struct, subprocess, threading, time, urllib.request, xml.etree.ElementTree as ET

APP = "app.iter.tunnel"
SHOTS = ""


def adb(*a, limit=60, raw=False):
    r = subprocess.run(["adb", *a], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=limit)
    return r.stdout if raw else r.stdout.decode("utf-8", "replace").replace("\r\n", "\n")


def sh(words, limit=60):
    return adb("shell", words, limit=limit).strip()


def now():
    """The tablet's own clock, to the thousandth if its shell can tell it."""
    s = sh("date +%s.%N")
    return float(s) if re.fullmatch(r"\d+\.\d+", s) else float(sh("date +%s"))


def until(f, limit, step=.1):
    """Waits for something to be so, and gives it with the time it took; None if it never was."""
    a = time.monotonic()
    while True:
        try:
            v = f()
        except (OSError, ValueError, subprocess.SubprocessError, ET.ParseError):
            v = None
        if v:
            return v, time.monotonic() - a
        if time.monotonic() - a > limit:
            return None, time.monotonic() - a
        time.sleep(step)


def shot(name):
    b = adb("exec-out", "screencap", "-p", raw=True)
    if b[:4] == b"\x89PNG":
        open(os.path.join(SHOTS, name + ".png"), "wb").write(b)
    return len(b)


def glass():
    """What the tablet shows, point by point: width, height, and four bytes for each point."""
    b = adb("exec-out", "screencap", raw=True)
    w, h = struct.unpack("<II", b[:8])
    return w, h, b[len(b) - w * h * 4:]


def colours(box, n=48):
    """How many colours stand in a part of the screen: a globe has very many, a plain light behind it a few."""
    w, h, b = glass()
    x0, y0, x1, y1 = box
    at = [4 * (min(h - 1, int(y0 + (y1 - y0) * (j + .5) / n)) * w + min(w - 1, int(x0 + (x1 - x0) * (i + .5) / n))) for j in range(n) for i in range(n)]
    return len({(b[k] >> 4, b[k + 1] >> 4, b[k + 2] >> 4) for k in at})


# ---------- what stands on the screen ----------

def screen():
    """Every part of the windows on the screen: words, name, kind and place. Android's own reader gives nothing where the screen does not
    come to rest in time, so it is asked again."""
    tree, out = None, []
    for _ in range(5):
        said = sh("rm -f /data/local/tmp/u.xml; uiautomator dump /data/local/tmp/u.xml 2>&1", limit=40)
        try:
            tree = ET.fromstring(adb("exec-out", "cat", "/data/local/tmp/u.xml", raw=True).decode("utf-8", "replace"))
            break
        except ET.ParseError:
            time.sleep(.5)
    if tree is None:
        print("   the screen could not be read:", said[-200:], flush=True)
        return out
    for n in tree.iter("node"):
        b = [int(v) for v in re.findall(r"-?\d+", n.get("bounds", ""))]
        if len(b) == 4 and b[2] > b[0] and b[3] > b[1]:
            out.append({"text": n.get("text") or n.get("content-desc") or "", "id": n.get("resource-id", ""), "kind": n.get("class", ""), "of": n.get("package", ""), "at": b, "on": n.get("checked") == "true"})
    return out


def seen(want, limit=12):
    """Waits for a part whose words, or whose name, are these (a pattern), and gives it."""
    p = re.compile(want, re.I)
    v, _ = until(lambda: [n for n in screen() if p.fullmatch(n["text"].strip()) or (n["id"] and p.fullmatch(n["id"]))], limit, .3)
    return v[0] if v else None


def touch(x, y):
    sh("input tap %d %d" % (round(x), round(y)))


def finger(x, y):
    """A touch on the glass itself, by the emulator's own door: an older Android's chooser of files does not take the shell's touch for a finger's."""
    for down in "10":
        adb("emu", "event", "mouse", str(round(x)), str(round(y)), "0", down)
        time.sleep(.08)


def press(want, limit=12, how=touch):
    n = seen(want, limit)
    if n:
        how((n["at"][0] + n["at"][2]) / 2, (n["at"][1] + n["at"][3]) / 2)
    return n


def unfold(name):
    """A notice at the top of the screen of which only the first line shows is opened out (an older Android folds all but the first)."""
    l = screen()
    t = next((n for n in l if n["text"] == name), None)
    e = [n for n in l if n["id"] == "android:id/expand_button"]
    if t and e:
        n = min(e, key=lambda n: abs(n["at"][1] - t["at"][1]))
        touch((n["at"][0] + n["at"][2]) / 2, (n["at"][1] + n["at"][3]) / 2)
    return bool(t and e)


def lives():
    """Whether the emulator is still there at all."""
    return bool(re.search(r"^\S+\tdevice$", adb("devices", limit=20), re.M))


# ---------- what Iter writes down (only for a trial) ----------

class Log(threading.Thread):
    def __init__(self):
        super().__init__(daemon=True)
        self.lines, self.p = [], subprocess.Popen(["adb", "logcat", "-v", "epoch", "-s", "Iter:V", "AndroidRuntime:E", "ActivityManager:W"], stdout=subprocess.PIPE, text=True, errors="replace")
        self.start()

    def run(self):
        for l in self.p.stdout:
            self.lines.append((time.monotonic(), l.rstrip()))

    def mark(self):
        return len(self.lines)

    def after(self, mark, want, limit):
        """Waits for a line like this after a mark; gives it, and when it came."""
        p = re.compile(want)
        v, _ = until(lambda: next(((t, l) for t, l in self.lines[mark:] if p.search(l)), None), limit, .02)
        return v

    def end(self):
        self.p.terminate()


# ---------- Iter's page ----------

class Gone(OSError):
    pass


class Page:
    """The page, through the web view's testing door (the DevTools of Chromium), which Iter opens only when a tester asks."""
    def __init__(self, port=9222):
        self.port, self.s, self.n, self.said, self.at0, self.lost = port, None, 0, [], (0, 0), []

    def pid(self):
        return sh("pidof " + APP).split(" ")[0]

    def open(self, limit=40):
        def go():
            pid = self.pid()
            if not pid:
                return False
            adb("forward", "tcp:%d" % self.port, "localabstract:webview_devtools_remote_" + pid)
            l = json.load(urllib.request.build_opener(urllib.request.ProxyHandler({})).open("http://127.0.0.1:%d/json" % self.port, timeout=5))
            l = [x for x in l if x.get("type") == "page" and "iter.localhost" in x.get("url", "")]
            if not l:
                return False
            self.join(re.sub(r"^ws://[^/]*", "", l[0]["webSocketDebuggerUrl"]))
            return True
        ok, t = until(go, limit, .4)
        if ok:
            self.say("Runtime.enable")
            self.say("Log.enable")
        return t if ok else None

    def join(self, path):
        if self.s:
            self.s.close()
        self.s = socket.create_connection(("127.0.0.1", self.port), 10)
        self.s.settimeout(30)
        self.b = b""
        self.s.sendall(("GET %s HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n" % (path, self.port, base64.b64encode(os.urandom(16)).decode())).encode())
        while b"\r\n\r\n" not in self.b:
            self.more()
        head, self.b = self.b.split(b"\r\n\r\n", 1)
        if b" 101 " not in head.split(b"\r\n")[0]:
            raise Gone(head[:200].decode("latin-1"))

    def more(self):
        d = self.s.recv(1 << 16)
        if not d:
            raise Gone("the page is gone")
        self.b += d

    def take(self, n):
        while len(self.b) < n:
            self.more()
        d, self.b = self.b[:n], self.b[n:]
        return d

    def frame(self):
        """One whole message."""
        out = b""
        while True:
            a, n = self.take(2)
            n &= 127
            if n == 126:
                n = struct.unpack(">H", self.take(2))[0]
            elif n == 127:
                n = struct.unpack(">Q", self.take(8))[0]
            d = self.take(n)
            if a & 15 == 8:
                raise Gone("the page has closed the door")
            if a & 15 == 9:
                self.send(d, 10)
            elif a & 15 != 10:
                out += d
                if a & 128:
                    return out

    def send(self, d, kind=1):
        m = os.urandom(4)
        head = bytes([128 | kind]) + (bytes([128 | len(d)]) if len(d) < 126 else bytes([254]) + struct.pack(">H", len(d)) if len(d) < 65536 else bytes([255]) + struct.pack(">Q", len(d)))
        self.s.sendall(head + m + bytes(c ^ m[i & 3] for i, c in enumerate(d)))

    def say(self, method, **params):
        self.n += 1
        self.send(json.dumps({"id": self.n, "method": method, "params": params}).encode())
        while True:
            m = json.loads(self.frame())
            if m.get("id") == self.n:
                return m.get("result", m)
            if m.get("method") == "Runtime.exceptionThrown":
                d = m["params"]["exceptionDetails"]
                self.said.append("fault: " + str((d.get("exception") or {}).get("description") or d.get("text"))[:300])
            elif m.get("method") == "Runtime.consoleAPICalled" and m["params"]["type"] in ("error", "warning", "assert"):
                self.said.append(m["params"]["type"] + ": " + " ".join(str(a.get("value", a.get("description", ""))) for a in m["params"]["args"])[:300])

    def js(self, words):
        r = self.say("Runtime.evaluate", expression=words, returnByValue=True, awaitPromise=True)
        if "exceptionDetails" in r:
            raise ValueError(str((r["exceptionDetails"].get("exception") or {}).get("description") or r["exceptionDetails"].get("text"))[:300])
        return r.get("result", {}).get("value")

    def alive(self):
        try:
            return self.js("1") == 1
        except (OSError, ValueError):
            return False

    def corner(self):
        """Where the page begins on the screen."""
        n, _ = until(lambda: next((n for n in screen() if n["kind"] == "android.webkit.WebView"), None), 15, .5)
        if n:
            self.at0 = (n["at"][0], n["at"][1])
        return self.at0

    FIND = """(function (sel, text) {
      var l = [].slice.call(document.querySelectorAll(sel)).filter(function (n) { return n.offsetWidth && (!text || n.textContent.replace(/\\s+/g, " ").trim().indexOf(text) >= 0); }), n = l[0]; if (!n) return null;
      var r = n.getBoundingClientRect(); if (r.top < 60 || r.bottom > innerHeight - 10) { n.scrollIntoView({ block: "center" }); r = n.getBoundingClientRect(); }
      var x = r.left + r.width / 2, y = r.top + r.height / 2, t = document.elementFromPoint(x, y); return [x, y, !!t && (n.contains(t) || t.contains(n)), n.disabled === true, devicePixelRatio];
    })(%s, %s)"""

    def tap(self, sel, text="", limit=10):
        """A finger on a part of the page: where it is on the screen, once it stands still and nothing lies over it."""
        last = []

        def still():
            now = self.js(self.FIND % (json.dumps(sel), json.dumps(text)))
            ok = now and last and now == last[-1] and now[2] and not now[3]
            last.append(now)
            return now if ok else None
        for again in (False, True):
            v, _ = until(still, limit, .12)
            if not v:
                return None
            self.js(self.HEAR); touch(self.at0[0] + v[0] * v[4], self.at0[1] + v[1] * v[4])
            if until(lambda: "click" in self.js("__trial.join(' ')"), 2.5)[0]:
                return v
            self.lost.append("%s %s: %s" % (sel, text, self.js("__trial.join(', ')") or "nothing came to the page")); last.clear()
        return v

    HEAR = """(function () { if (!window.__trial) { window.__trial = []; ["pointerdown", "pointerup", "pointercancel", "click", "scroll"].forEach(function (k) { addEventListener(k, function (e) {
      __trial.push(k + (k === "scroll" ? "" : " at " + Math.round(e.clientX) + "," + Math.round(e.clientY) + " on " + (e.target.getAttribute && e.target.getAttribute("class") || e.target.nodeName))); }, true); }); } __trial.length = 0; return true; })()"""


# ---------- the probe ----------

class Probe:
    """An app that is not Iter, with a number of its own, that tries all the while to get out."""
    def __init__(self, uid=10999):
        self.p = subprocess.Popen(["adb", "shell", "-T", "/data/local/tmp/probe %d" % uid], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=1)
        self.first = self.p.stdout.readline().strip()

    def say(self, words):
        self.p.stdin.write(words + "\n")
        self.p.stdin.flush()
        l = self.p.stdout.readline()
        if not l:
            raise Gone("the probe has ended")
        return json.loads(l)

    def ask(self, words):
        a = self.say(words)
        return a.get("answer", "")

    def end(self):
        try:
            self.p.stdin.close()
            self.p.wait(5)
        except (OSError, subprocess.SubprocessError):
            self.p.kill()


# ---------- the real network cards ----------

HOME4 = ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "224.0.0.0/4", "255.255.255.255/32"]
HOME6 = ["fe80::/10", "fc00::/7", "ff00::/8"]
KINDS = ["tunnel", "iter", "apps", "system", "nobody"]


class Cards:
    """Counts, in the kernel itself, what leaves by a real network card: the tunnel's own sealed packets, what else Iter sends, other
    apps, Android itself, and packets that belong to nobody (an answer to something that is over). What stays at home is let by."""
    def __init__(self, uid, server):
        self.uid, self.server = uid, server
        for tool, home in (("iptables", HOME4), ("ip6tables", HOME6)):
            c = ["%s -w -N ITERTRY" % tool, "%s -w -F ITERTRY" % tool]
            add = lambda x: c.append("%s -w -A ITERTRY %s" % (tool, x))
            add("-o lo -j RETURN")
            add("-o tun+ -j RETURN")
            if tool == "iptables":
                add("-p udp -d %s -m owner --uid-owner %s -j RETURN" % (server, uid))
            for h in home:
                add("-d %s -j RETURN" % h)
            for who, group in ((uid, 34), ("10000-19999", 31), ("0-9999", 32)):
                add("-m owner --uid-owner %s -j NFLOG --nflog-group %d" % (who, group))
                add("-m owner --uid-owner %s -j RETURN" % who)
            add("-j NFLOG --nflog-group 33")
            add("-j RETURN")
            c.append("%s -w -D OUTPUT -j ITERTRY 2>/dev/null; %s -w -I OUTPUT 1 -j ITERTRY" % (tool, tool))
            self.said = sh("; ".join(c), limit=60)
        self.p = subprocess.Popen(["adb", "shell", "-T", "tcpdump -i nflog:31,32,33,34 -s 200 -U -w /data/local/tmp/stray.pcap 2>/data/local/tmp/stray.txt"], stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

    def end(self):
        self.p.kill()

    def count(self):
        out = dict.fromkeys(KINDS, 0)
        for tool in ("iptables", "ip6tables"):
            for l in sh("%s -w -vS ITERTRY" % tool).split("\n"):
                n = re.search(r" -c (\d+) \d+", l)
                if not n or "-j RETURN" not in l or re.search(r" -o ", l):
                    continue
                who, to = re.search(r"--uid-owner ([\d-]+)", l), re.search(r" -d (\S+)", l)
                k = "tunnel" if who and to else "" if to else {str(self.uid): "iter", "10000-19999": "apps", "0-9999": "system"}.get(who[1], "") if who else "nobody"
                if k:
                    out[k] += int(n[1])
        return out

    def strays(self):
        """What these packets were, from the record of them: how many of each kind, and each one of another app's with its time."""
        b = adb("exec-out", "cat", "/data/local/tmp/stray.pcap", raw=True)
        out, groups = {}, {31: "apps", 32: "system", 33: "nobody", 34: "iter"}
        self.each = []
        if len(b) < 24 or b[:4] != b"\xd4\xc3\xb2\xa1":
            return {"no record: " + sh("cat /data/local/tmp/stray.txt")[:200]: 1}
        i = 24
        while i + 16 <= len(b):
            sec, usec, n = struct.unpack("<III", b[i:i + 12])
            r = b[i + 16:i + 16 + n]
            i += 16 + n
            group, uid, packet, j = struct.unpack(">H", r[2:4])[0], "", b"", 4
            while j + 4 <= len(r):
                size, kind = struct.unpack("<HH", r[j:j + 4])
                if size < 4:
                    break
                v = r[j + 4:j + size]
                if kind == 9:
                    packet = v
                elif kind == 11:
                    uid = str(struct.unpack(">I", v[:4])[0])
                j += (size + 3) & ~3
            k = "%s %s: %s" % (groups.get(group, group), uid, told(packet))
            out[k] = out.get(k, 0) + 1
            if group in (31, 33):
                self.each.append((sec + usec / 1e6, k))
        return out


class Wire:
    """All that passes one real network card to and from the two places the probe tries to reach, so that a packet that should not have
    left can be seen with what came before and after it."""
    FAR = ("1.1.1.1", "8.8.8.8")

    def __init__(self, card):
        self.card, self.f = card, "/data/local/tmp/wire-%s" % card
        self.p = subprocess.Popen(["adb", "shell", "-T", "tcpdump -n -i %s -s 160 -U -w %s.pcap '%s' 2>%s.txt" % (card, self.f, " or ".join("host " + x for x in self.FAR), self.f)], stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        until(lambda: "listening" in sh("cat %s.txt" % self.f), 3, .1)

    def end(self):
        """Stops, and gives every packet: when, whether it went out, and what it was."""
        whole = self.p.poll() is None
        sh("pkill -INT -f 'wire-%s[.]pcap'" % self.card)
        try:
            self.p.wait(4)
        except subprocess.SubprocessError:
            self.p.kill()
        b, out = adb("exec-out", "cat", self.f + ".pcap", raw=True), []
        if len(b) < 24 or b[:4] != b"\xd4\xc3\xb2\xa1":
            return out, False
        skip = {1: 14, 113: 16}.get(struct.unpack("<I", b[20:24])[0], 0)
        i = 24
        while i + 16 <= len(b):
            sec, usec, n = struct.unpack("<III", b[i:i + 12])
            p = b[i + 16 + skip:i + 16 + n]
            i += 16 + n
            if len(p) >= 20 and p[0] >> 4 == 4:
                there = socket.inet_ntop(socket.AF_INET, p[16:20]) in self.FAR
                out.append((sec + usec / 1e6, there, told(p)))
        return out, whole


def told(p):
    """A packet in words: where to, and which name it asks for."""
    try:
        if p[0] >> 4 == 4:
            kind, to, body = p[9], socket.inet_ntop(socket.AF_INET, p[16:20]), p[(p[0] & 15) * 4:]
        else:
            kind, to, body = p[6], socket.inet_ntop(socket.AF_INET6, p[24:40]), p[40:]
        if kind not in (6, 17):
            return "%s, kind %d" % (to, kind)
        port = struct.unpack(">H", body[2:4])[0]
        more = ""
        if kind == 17 and port == 53:
            q, names = body[20:], []
            while q and q[0]:
                names.append(q[1:1 + q[0]].decode("latin-1"))
                q = q[1 + q[0]:]
            more = " asks for " + ".".join(names)
        elif kind == 6:
            more = " from port %d (%s)" % (struct.unpack(">H", body[:2])[0], " ".join(w for w, x in (("greeting", 2), ("reset", 4), ("end", 1), ("words", 8), ("answer", 16)) if body[13] & x))
        return "%s port %d %s%s" % (to, port, "TCP" if kind == 6 else "UDP", more)
    except (IndexError, struct.error):
        return "a packet cut short"
