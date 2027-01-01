#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Proves, on an Android emulator, that Iter's tablet app does what its page promises: it is installed, opened and used as a person
would, with fingers on the screen and with every question Android itself asks, and a tunnel to a made-up server beside the emulator.
Another app tries all the while to get out past it, and the kernel counts what passes the real network cards.

    python3 -I fire/trial/trial.py --apk Iter.apk --world FILE --probe FILE --at 198.51.100.7 --shots FOLDER [--parts a,b,c]

The address is one of this computer's own that is not a home address (ip addr add 198.51.100.7/32 dev lo): the emulator reaches it as it
would reach a server on the internet. Nothing of the trial goes to the internet but the tries to get out."""
import base64, json, os, re, subprocess, sys, tempfile, time, traceback

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
import tablet as T
from tablet import APP, adb, sh, shot, seen, press, finger, until

args = dict(zip(sys.argv[1::2], sys.argv[2::2]))
T.SHOTS = args["--shots"]; os.makedirs(T.SHOTS, exist_ok=True)
AT = args["--at"]
WORDS = {k: v[0] for k, v in json.loads(subprocess.run([sys.executable, "-I", os.path.join(ROOT, "tools", "words.py"), "--json"], stdout=subprocess.PIPE, check=True).stdout).items()}
NAMES = {"FR": "France", "US": "United States", "DE": "Germany", "CA": "Canada"}
T0 = time.monotonic()
right, wrong, notes = 0, [], []


def say(*a):
    print("%6.1f  %s" % (time.monotonic() - T0, " ".join(str(x) for x in a)), flush=True)


def ok(v, what, *more):
    global right
    if v:
        right += 1; say("right:", what)
    else:
        wrong.append(what); say("WRONG:", what, *more)
    return bool(v)


def note(*a):
    notes.append(" ".join(str(x) for x in a)); say("note:", *a)


class Trial:
    page, probe, cards, log, sdk, uid, ready, from_, held, wires = T.Page(), None, None, None, 0, "", False, 0, False, []

    # ---------- small hands ----------

    def state(self, want, limit, mark=None):
        """Waits until Iter says that things stand so ("on FR"); gives how long it took."""
        a = time.monotonic()
        v = self.log.after(self.from_ if mark is None else mark, r"state: " + want + r"(\s+\S+)?\s*$", limit)
        return v[0] - a if v else None

    def begin(self):
        self.from_ = self.log.mark()

    def post(self, **m):
        self.page.js("IterHost.post(%s)" % json.dumps(json.dumps(m)))

    def key(self, sel, words="", **k):
        v = self.page.tap(sel, words, **k)
        if not v:
            say("not to be pressed:", sel, words, self.page.js(self.page.FIND % (json.dumps(sel), json.dumps(words))))
        return v

    def back(self):
        sh("input keyevent 4"); time.sleep(.5)

    def home(self):
        sh("input keyevent 3"); time.sleep(.8)

    def show(self, limit=40):
        """Iter's window in front, and the way to its page."""
        sh("am start -n %s/.Front" % APP)
        gone = lambda: not T.lives() and "gone"            # the emulator itself has died: nothing to wait for
        if until(lambda: self.page.open(4) is not None or gone(), limit)[0] in (None, "gone"):
            return False
        self.ready = until(lambda: self.page.js("document.documentElement.classList.contains('ready')") or gone(), limit)[0] is True
        time.sleep(.6); self.page.corner()
        return self.ready

    def settings(self):
        if self.page.js("Iter.sheet.now()") != "settings":
            self.key(".top .capsule > .key:nth-child(5)")   # Settings, the fifth round key, as tests/t_keys.js finds it (from build 3 the Author Studio's key stands after it)
            until(lambda: self.page.js("Iter.sheet.now()") == "settings", 5)
            time.sleep(.5)

    def when(self, w):
        """In Settings: when Iter is to connect."""
        self.key(".sheet .choice", WORDS["when." + w]); v, _ = until(lambda: self.page.js("Iter.get('when')") == w, 5)
        ok(v, "it is to connect: " + WORDS["when." + w], self.page.js("Iter.get('when')")); time.sleep(.6)

    def connect(self, c):
        if self.ready:
            if self.page.js("Iter.sheet.now()"):
                self.back()
            if self.page.js("Iter.choice()") != c:
                self.key(".land", NAMES[c]); until(lambda: self.page.js("Iter.choice()") == c, 5)
            self.begin()
            return self.key(".key.main")
        self.begin()
        self.post(t="connect", company="own", country=c)
        return True

    def through(self, port, what):
        a = self.probe.ask("word 8.8.8.8:7 who")
        return ok(a == "server %d heard 10.99.0.2" % port, what, repr(a))

    def hold(self, on, how="free"):
        """From now on nothing may get out (or it may again): what the probe and the kernel have counted meanwhile is judged."""
        if on and not self.held:
            self.wires = self.wires or [T.Wire(c) for c in self.nets()]
            self.since_ = T.now(); self.was = self.cards.count(); self.probe.say("held"); self.before = self.probe.say("counts").get("held", {"tries": 0, "out": 0})
        elif not on and self.held:
            c = self.probe.say("counts")["held"]; self.probe.say(how); now = self.cards.count()
            self.tries = getattr(self, "tries", 0) + c["tries"] - self.before["tries"]
            past = {k: now[k] - self.was[k] for k in now}
            ok(c["out"] == self.before["out"] and past["apps"] == 0, "nothing got past the tunnel: %d tries, %d sealed packets" % (c["tries"] - self.before["tries"], past["tunnel"]), c, past)
            seen_ = [(w.card,) + w.end() for w in self.wires]; self.wires = []
            for card, l, whole in seen_ if past["apps"] else []:
                self.tell(card, l, whole)
            if past["system"] or past["iter"] or past["nobody"]:
                note("beside the tunnel meanwhile: Android itself %(system)d packets, Iter %(iter)d, nobody's %(nobody)d" % past)
        self.held = on

    def tell(self, card, l, whole):
        """The packets of other apps that left by a card while nothing should have, each with its whole conversation, and how things stood."""
        late = {re.search(r"from port (\d+)", x)[1] for t, there, x in l if there and t > self.since_ and "from port" in x}
        say("on the card %s, %d packets to and from the probe's places%s; those that left after the hold began, with all of their conversation:" % (card, len(l), "" if whole else " (the record broke off)"))
        for t, there, x in [y for y in l if any("port %s" % p in y[2] for p in late)][:40]:
            stood = next((s.split("state: ")[1] for _, s in reversed(self.log.lines) if "state: " in s and float(s.split()[0]) <= t), "none yet")
            say("   %+9.3f s  %s  %s  (Iter: %s)" % (t - self.since_, "went out" if there else "came in ", x, stood))

    def free(self, limit=15):
        v, t = until(lambda: self.probe.ask("call 1.1.1.1:443"), limit, .1)
        return t if v else None

    # ---------- the parts, in the order of a person's first days with it ----------

    def p_tablet(self):
        adb("root"); time.sleep(1); adb("wait-for-device")
        self.sdk = int(sh("getprop ro.build.version.sdk"))
        say("Android", sh("getprop ro.build.version.release"), "API", self.sdk, sh("getprop ro.product.cpu.abi"), sh("wm size"), sh("wm density"))
        say(sh("dumpsys webviewupdate | grep -i 'current webview'"), "|", sh("ip -o -4 addr | awk '{print $2, $4}'").replace("\n", ", "), "| tools:", sh("which tcpdump iptables ip6tables uiautomator screencap").replace("\n", " "))
        ok(sh("id -u") == "0", "the trial may look into this tablet")
        sh("svc power stayon true; input keyevent 82; wm dismiss-keyguard; settings put system screen_off_timeout 1800000; settings put system accelerometer_rotation 0; settings put global heads_up_notifications_enabled 0; settings put global hide_error_dialogs 1")
        for f in ("FR", "US", "DE"):
            adb("push", os.path.join(self.dir, f + ".conf"), "/sdcard/Download/%s.conf" % f)
        adb("push", args["--probe"], "/data/local/tmp/probe"); sh("chmod 755 /data/local/tmp/probe")

    def p_first(self):
        """Installed, opened for the first time, its terms, a server of one's own with three files."""
        said = adb("install", args["--apk"], limit=120)
        if not ok("Success" in said, "it installs", said[-300:]):
            raise SystemExit
        self.uid = re.search(r"uid:(\d+)", sh("pm list packages -U " + APP))[1]
        sh("setprop persist.log.tag.Iter DEBUG; setprop log.tag.Iter DEBUG")
        self.log = T.Log(); self.probe = T.Probe(); self.cards = T.Cards(self.uid, AT)
        say("the probe:", self.probe.first, "| the counters:", self.cards.said[:200] or "in place", self.cards.count())
        ok(self.free(20) is not None, "before Iter, the internet is there")
        a = time.monotonic(); self.begin()
        self.show(120)
        if not self.ready and not T.lives():
            raise ConnectionError("it died while the page was opening")
        if not ok(self.ready, "its page opens", self.page.said[:5]):
            note("this tablet's web view cannot show the page; what follows is asked of the app without it"); shot("no-page"); return
        say("the page stood %.1f s after the tap; it is %s" % (time.monotonic() - a, self.page.js("[innerWidth, innerHeight, devicePixelRatio, navigator.userAgent].join(' ')")))
        shot("1-terms")
        ok(self.key(".tickbox") and self.key(".door .key.main"), "the terms are read and agreed to, with a finger")
        until(lambda: self.page.js("!document.querySelector('.door')"), 5); time.sleep(1.2); shot("2-not-set-up")
        self.key(".key.main"); ok(until(lambda: self.page.js("Iter.sheet.now()") == "settings", 5)[0], "the main key leads to Settings while nothing is set up")
        ok(self.key(".sheet .choice", WORDS["co.own"]), "a server of one's own")
        self.globe()

    ROUND = "(function (r, d) { return [r.left + r.width * .3, r.top + r.height * .3, r.right - r.width * .3, r.bottom - r.height * .3].map(function (v) { return v * d; }); })(document.querySelector('.globeseat .orb').getBoundingClientRect(), devicePixelRatio)"
    PLAIN = """(function (kind) { var c = document.createElement("canvas"), a = new Uint8Array(4), g, x; c.className = "trial"; c.width = c.height = 200; c.style.cssText = "position:fixed;left:40px;top:300px;z-index:99;width:200px;height:200px"; document.body.appendChild(c);
      if (kind === "2d") { g = c.getContext("2d"); g.fillStyle = "#f00"; g.fillRect(0, 0, 200, 200); return "drawn"; }
      g = c.getContext(kind, { preserveDrawingBuffer: true }); if (!g) return "not to be had"; g.clearColor(1, 0, 0, 1); g.clear(g.COLOR_BUFFER_BIT); g.readPixels(9, 9, 1, 1, g.RGBA, g.UNSIGNED_BYTE, a); x = g.getExtension("WEBGL_debug_renderer_info"); return "drawn as " + [].join.call(a) + " by " + g.getParameter(x ? x.UNMASKED_RENDERER_WEBGL : g.RENDERER) + ", " + g.getParameter(g.VERSION); })("%s")"""

    def globe(self):
        """The globe itself is on the glass, live or as its picture. If it is not, what this web view can show at all is tried."""
        self.back(); time.sleep(1.5); at = lambda b: [b[0] + self.page.at0[0], b[1] + self.page.at0[1], b[2] + self.page.at0[0], b[3] + self.page.at0[1]]
        n = T.colours(at(self.page.js(self.ROUND))); told = self.page.js("JSON.stringify(Iter.earth.told())"); shot("2-the-globe")
        red = {}
        if args.get("--plain"):
            ok('"flat":true' in told and n > 40, "where the web view has no 3D drawing, the globe's picture stands in (%d colours in its middle)" % n, told); return
        for kind in ("2d", "webgl", "webgl2") if n <= 40 else ():
            v = self.page.js(self.PLAIN % kind); time.sleep(1); d = self.page.js("devicePixelRatio"); w, h, b = T.glass(); k = 4 * (int(400 * d + self.page.at0[1]) * w + int(140 * d + self.page.at0[0]))
            red[kind] = b[k] > 200 and b[k + 1] < 60 and b[k + 2] < 60; say("a plain red square, %s: %s; on the glass: %s" % (kind, v, list(b[k:k + 3]))); self.page.js("[].forEach.call(document.querySelectorAll('.trial'), function (n) { n.remove(); })")
        if red.get("2d") and not red["webgl"] and not red["webgl2"]:
            note("this made-up tablet shows nothing that WebGL draws, not even a plain square: the globe could not be judged here")
        else:
            ok(n > 40, "the globe itself is seen (%d colours in its middle)" % n, told, red)
        say("the globe is", "a picture" if '"flat":true' in told else "live", told)

    def p_files(self):
        for c in ("FR", "US", "DE"):
            if self.ready:
                self.settings(); time.sleep(.4)
                self.page.js("(function (s) { s.value = '%s'; s.dispatchEvent(new Event('change')); })(document.querySelector('.sheet select.pick'))" % c)
                self.key(".sheet .key", WORDS["co.load"])
            else:
                self.post(t="load", company="own", country=c)
            here = lambda: self.page.js("Iter.tunnel.files.some(function (f) { return f.country === '%s'; })" % c)
            n = press(re.escape(c + ".conf"), 20, finger)
            v, _ = until(here, 8) if self.ready else (n, 0)
            if n and not v and press(re.escape(c + ".conf"), 3):
                note("the finger did nothing in Android's chooser; the shell's touch was tried after it"); v, _ = until(here, 8)
            ok(n and v, "Android's own chooser gives it " + c + ".conf", [x["text"] for x in T.screen() if x["text"]][:30] if not n else "")
        if self.ready:
            time.sleep(.6); shot("3-settings"); self.back(); ok(self.page.js("Iter.sheet.now()") == "", "the tablet's own Back key closes Settings")

    def p_connect(self):
        self.wires = [T.Wire(c) for c in self.nets()]; self.probe.say("gap")   # ten tries a second already, so that some are under way when the tunnel opens
        self.connect("FR")
        n = seen(r"android:id/button1", 15); shot("4-android-asks")
        ok(n, "Android asks whether Iter may open a VPN"); time.sleep(.3); press(r"android:id/button1")
        t = self.state("on FR", 25)
        if not ok(t is not None, "France is open", self.log.lines[-12:]):
            raise RuntimeError("no tunnel")
        say("open %.1f s after the yes" % t); self.net = self.stands(); say("the network in front of the tunnel:", self.net)
        if self.sdk >= 33:
            ok(press(r"com\.android\.permissioncontroller:id/permission_allow_button", 10), "Android asks whether Iter may show its seal")
        self.hold(True)
        self.through(51820, "what another app sends goes through the tunnel")
        a = self.probe.ask("word [2001:db8::9]:7 who"); ok(a == "server 51820 heard fd99::2", "and by IPv6 too", repr(a))
        a = self.probe.ask("run ping -c 1 -W 3 first.iter-trial.example"); ok("203.0.113.77" in a, "names are looked up through the tunnel", repr(a[:200]))
        a = self.probe.ask("call 10.0.2.2:8007"); ok(a == "reached at home", "a printer or a television at home is reached beside it", repr(a))
        if self.ready:
            time.sleep(3.5); shot("5-connected-day")
            ok(self.page.js("[Iter.tunnel.state, Iter.tunnel.country, document.querySelector('.word').textContent].join()") == "on,FR," + WORDS["st.on"], "the page says so")
        sh("cmd statusbar expand-notifications"); time.sleep(1.2)
        n = seen(re.escape(WORDS["tray.is.on"].replace("{country}", NAMES["FR"])), 8); shot("6-the-seal")
        ok(n, "the seal at the top of the screen says so", [x["text"] for x in T.screen() if x["text"]][:20] if not n else "")
        sh("cmd statusbar collapse"); time.sleep(.6)
        s = sh("ls -laR /data/data/%s/files /data/data/%s/shared_prefs" % (APP, APP)); say("it keeps:", re.sub(r"\s+", " ", s)[:700])
        whole = adb("exec-out", "tar -cf - /data/data/%s 2>/dev/null" % APP, raw=True); found = [w for w in self.secrets if w in whole]
        ok(len(whole) > 20000 and not found, "no key lies readable in what it keeps (%.1f MB looked through)" % (len(whole) / 1e6), found)

    def stands(self):
        return sh("ip -o link show up | grep -o '^[0-9]*: tun[0-9]*'")

    def same(self, when):
        ok(self.net and self.stands() == self.net, "the network that the apps see is still the same one, " + when, self.net, self.stands())

    def p_move(self):
        self.connect("US"); t = self.state("on US", 25)
        ok(t is not None, "from France to the United States"); say("moved in %.1f s" % (t or 0)); self.through(51821, "and the other server hears it"); self.same("in the other country")
        if not self.ready:
            return
        if self.sdk >= 29:
            sh("cmd uimode night yes"); v, _ = until(lambda: self.page.js("document.documentElement.getAttribute('data-look')") == "night", 8); time.sleep(3.5); shot("7-connected-night"); ok(v, "it follows the tablet into the Night")
        sh("settings put system user_rotation 1"); time.sleep(2); shot("8-turned"); v = self.page.js("[Iter.tunnel.state, innerWidth < innerHeight || innerWidth > innerHeight, performance.now() > 5000].join()"); ok(v == "on,true,true", "turned the other way, the page goes on where it was", v)
        sh("settings put system user_rotation 0"); time.sleep(1.5)
        if self.sdk >= 29:
            sh("cmd uimode night no"); time.sleep(1)
        self.page.corner()
        self.begin(); sh("am start -a android.intent.action.VIEW -d iter:FR"); v, _ = until(lambda: self.page.js("Iter.choice()") == "FR", 6)
        ok(v and self.state("(opening|on) FR", 2) is None, "another app may choose a country, and it does not connect by itself")
        self.page.js("Iter.back()"); self.back(); time.sleep(1); v = sh("dumpsys activity activities | grep -m1 -i 'resumedactivity'"); ok(APP not in v, "Back leaves the page", v); ok(self.probe.ask("word 8.8.8.8:7 who").startswith("server"), "and the tunnel stays"); self.show()

    def p_dead(self):
        self.connect("DE"); t = self.state("lost DE", 40)
        ok(t is not None, "a server that never answers is said to be lost"); say("said after %.1f s" % (t or 0)); time.sleep(4); self.same("while there is no tunnel")
        if self.ready:
            shot("9-lost")
        self.hold(False); self.begin()
        if self.ready:
            ok(self.key(".under-keys .key"), "it offers to open the internet again")
        else:
            self.post(t="unblock")
        ok(self.state("off", 8) is not None, "and does"); t = self.free(); ok(t is not None, "the internet is back"); say("back in %.1f s" % (t or 0))

    def p_silent(self):
        self.connect("FR"); ok(self.state("on FR", 25) is not None, "France again"); self.net = self.stands(); time.sleep(1); self.hold(True)
        ok(self.probe.ask("word 8.8.8.8:8 silent 34") == "yes", "the server falls silent for 34 s"); self.begin(); a = time.monotonic()
        t = self.state("lost FR", 45); ok(t is not None, "Iter notices"); say("noticed after %.1f s" % (t or 0))
        t = self.state("on FR", 60); ok(t is not None, "and is back by itself"); say("back %.1f s after it fell silent" % (time.monotonic() - a)); self.through(51820, "through the same server")

    def p_networks(self):
        for word, what in (("disable", "from Wi-Fi to the other network"), ("enable", "and back to Wi-Fi")):
            sh("svc wifi " + word); time.sleep(1.5)
            v, t = until(lambda: self.probe.ask("word 8.8.8.8:7 who").startswith("server"), 35, .3); ok(v, what + ", the tunnel goes on"); say("%.1f s" % (t + 1.5))
            time.sleep(3)

    def p_card(self):
        """An app that names a network card itself goes past any VPN, unless Android's own lock is on: it is tried, to be told honestly."""
        self.hold(False, "gap")
        for card in self.nets():
            a = self.probe.say("call 1.1.1.1:443 " + card); note("an app that names the network card %s itself: %s" % (card, "gets past the VPN" if a.get("answer") else "does not get out (%s)" % a.get("err", "")))
        self.hold(True)

    def nets(self):
        return [c for c in dict.fromkeys(re.findall(r"^\d+: (\S+)\s+inet ", sh("ip -o -4 addr show up"), 8)) if not re.match(r"lo|tun|dummy", c)]

    def p_killed(self):
        """Iter runs as two processes, and either may be ended by force: nothing gets out, and it is whole again by itself."""
        second = "pidof %s:hand" % APP; n = sh(second); ok(n, "a second process holds the tunnel's network too")
        if n:
            sh("kill -9 " + n); v, t = until(lambda: sh(second) not in ("", n), 30); ok(v, "ended by force, the second one is back"); say("after %.1f s" % t); self.through(51820, "and the tunnel went on")
        time.sleep(1.5); self.begin(); sh("kill -9 " + sh("pidof " + APP)); t = self.state("on FR", 60)
        ok(t is not None, "ended by force, the first one is started again and takes the tunnel up", self.log.lines[-12:]); say("open again after %.1f s" % (t or 0)); time.sleep(.5); self.through(51820, "and everything goes through it again"); self.same("held by the second process meanwhile")
        time.sleep(1); self.hold(False, "gap"); self.begin(); sh("kill -9 $(pidof %s) $(%s)" % (APP, second)); t = self.state("on FR", 30); c = self.probe.say("counts")["gap"]
        note("both ended by force in one moment: %s, and %s" % ("open again after %.1f s" % t if t is not None else "not back within 30 s", "something could get out from %.1f s to %.1f s (%d of %d tries)" % (c["first"] / 1000, c["last"] / 1000, c["out"], c["tries"]) if c["out"] else "nothing got out in %d tries" % c["tries"]))
        self.show(); ok(self.state("on FR", 20) is not None, "opened again, it has its tunnel"); time.sleep(.5); self.hold(True)

    def p_seal(self):
        self.hold(False, "free"); self.begin(); sh("cmd statusbar expand-notifications"); time.sleep(1); off = re.escape(WORDS["tray.off"])
        if not seen(off, 1.5):
            say("folded, as this Android shows all but the first notice; opened out:", T.unfold("Iter")); time.sleep(.6)
        ok(press(off, 8), "the seal has a key that turns it off", [x["text"] for x in T.screen() if x["text"]][:20]); t = self.state("off", 8); ok(t is not None, "and it does"); sh("cmd statusbar collapse")
        ok(self.free() is not None, "the internet is there"); v, _ = until(lambda: APP not in sh("dumpsys notification --noredact | grep 'NotificationRecord('"), 8, .5); ok(v, "the seal is gone")
        v, _ = until(lambda: "app.iter.tunnel/.Tunnel" not in sh("dumpsys activity services " + APP), 12, .5); ok(v, "and nothing of Iter goes on running", sh("dumpsys activity services " + APP)[:400]); ok(not sh("pidof %s:hand" % APP), "nor its second process")
        v = sh("dumpsys alarm | grep -E 'Alarm.[0-9a-f]+ .*%s.$'" % APP.replace(".", "[.]")); ok(not v, "and Android looks in on it no more", v[:400])

    def p_wifi(self):
        """On other people's Wi-Fi it connects by itself, once it may read a network's name; on one's own it does not."""
        if not self.ready:
            return note("without the page this part is left out")
        self.settings(); self.post(t="off"); time.sleep(1); self.when("wifi")    # off, however the part before this one ended
        ok(self.key(".wifi .key", WORDS["wifi.ask"]), "the page says why the tablet will ask, and has a key for it"); allow = r"com\.android\.(permissioncontroller|packageinstaller):id/permission_allow(_foreground_only)?_button"
        n = seen(allow, 12); shot("10-android-asks-where"); ok(n and press(allow), "Android asks for the location permission")
        if self.sdk >= 30:
            always = r"com\.android\.permissioncontroller:id/allow_always_radio_button"; n = seen(always, 12); shot("11-android-asks-always"); ok(n and press(always), "and, on its own page, for the one that lasts", [x["text"] for x in T.screen() if x["text"]][:20] if not n else ""); time.sleep(.6); self.back()
        v, _ = until(lambda: self.page.js("Iter.tunnel.wifi"), 10); ok(v, "the network's name is read"); say("this network is", v, "| the page still asks:", self.page.js("Iter.tunnel.ask"))
        time.sleep(.5); ok(self.key(".wifi .key", WORDS["wifi.add"]), "it is marked as one's own"); until(lambda: self.page.js("Iter.tunnel.own.length") == 1, 5); shot("12-own-network")
        self.home(); self.begin(); sh("svc wifi disable"); time.sleep(4); sh("svc wifi enable"); ok(self.state("(opening|on) FR", 25) is None, "on one's own network it does nothing by itself")
        self.show(); self.settings(); self.key(".wifi .files .key"); ok(until(lambda: self.page.js("Iter.tunnel.own.length") == 0, 5)[0], "it is one's own no longer")
        self.home(); self.begin(); sh("svc wifi disable"); time.sleep(4); sh("svc wifi enable"); t = self.state("on FR", 60); ok(t is not None, "on another's network it connects by itself, with its page closed", self.log.lines[-8:]); say("%.1f s after Wi-Fi came back" % (t or 0))
        self.show(); self.settings(); self.begin(); self.when("signin"); self.post(t="off"); ok(self.state("off", 8) is not None, "off again")

    def again(self):
        """The tablet is switched off and on; the trial's own hands are put back."""
        self.strays(); say("it keeps for the next start:", re.sub(r"\s+", " ", sh("cat /data/data/%s/shared_prefs/tablet.xml" % APP))[:500])
        for x in (self.probe, self.log, self.cards):
            x.end()
        self.held = False; adb("reboot"); time.sleep(4); adb("wait-for-device", limit=120)
        until(lambda: sh("getprop sys.boot_completed") == "1", 200, .5); self.up = float(sh("cat /proc/uptime").split()[0]); adb("root"); time.sleep(1); adb("wait-for-device")
        self.began = float(sh("date +%s")) - float(sh("cat /proc/uptime").split()[0]); self.log = T.Log(); self.from_ = 0
        self.probe = T.Probe(); self.cards = T.Cards(self.uid, AT); sh("wm dismiss-keyguard")

    def why(self, at=""):
        """What the tablet itself wrote down of Iter since a moment of its own clock."""
        for l in sh("logcat -d -b all -v time %s | grep -a -E 'app\\.iter|/Iter|AndroidRuntime|/Vpn' | grep -a -v 'Slow operation' | tail -n 90" % ("-T '%s'" % at if at else "")).splitlines():
            say("  |", l[:300])
        say("  | it runs as:", sh("ps -A -o PID,STIME,NAME | grep -a app.iter").replace("\n", "; ") or "nothing", "| it keeps:", re.sub(r"\s+", " ", sh("cat /data/data/%s/shared_prefs/tablet.xml" % APP))[55:400])

    def since(self, want):
        """How long after the tablet began to start something was written down, by the tablet's own clock."""
        l = next((l for _, l in self.log.lines if re.search(want, l)), ""); return float(l.split()[0]) - self.began if l else 0

    def p_restart(self):
        if not self.ready:
            return note("without the page this part is left out")
        self.again(); t = self.state("on FR", 60); ok(t is not None, "switched on again, the tablet has its tunnel before Iter is opened"); t is not None or self.why(); say("open %.0f s after the tablet began to start; its home screen was there after about %.0f s" % (self.since("state: on FR"), self.up))
        self.hold(True); self.through(51820, "and everything goes through it")

    def p_update(self):
        """A new version over an open one, many times over: each time Iter takes its tunnel up again by itself."""
        self.hold(False, "gap") if self.held else self.probe.say("gap"); many, slow, lost, gaps = int(args.get("--updates", "20")), [], 0, []
        for i in range(many):
            at = sh("date '+%m-%d %H:%M:%S.000'"); self.begin(); self.probe.say("gap"); said = adb("install", "-r", args["--apk"], limit=120)
            if "Success" not in said:
                ok(False, "a new version installs over an open one", said[-200:]); break
            t = self.state("on FR", 30)
            if t is None:
                lost += 1; say("update %d: the tunnel was not taken up again within 30 s" % (i + 1)); self.why(at); self.show(); time.sleep(3)
                if self.page.js("Iter.tunnel.state") != "on":
                    self.connect("FR"); self.state("on FR", 25)
                self.home()
                if lost == 4:
                    break
                continue
            c = self.probe.say("counts").get("gap", {}); slow.append(t); gaps.append((c.get("last", 0) - c.get("first", 0)) / 1000 if c.get("out") else 0); time.sleep(.3 + i % 4 * .6)
        ok(not lost and len(slow) == many, "a new version installs over an open one, and the tunnel is taken up again by itself, %d times of %d" % (len(slow), many))
        note("a new version: open again after %.1f to %.1f s; for %.1f to %.1f s in between something could get out" % (min(slow or [0]), max(slow or [0]), min(gaps or [0]), max(gaps or [0]))); self.through(51820, "and everything goes through it")

    def p_late(self):
        """Android only queues its order to end the old version of an app, and on a busy tablet it comes so late that it ends the new one too, in its first
        moments, and nothing starts it again (ActivityManagerService.killApplication). The same order is given here on purpose: Iter is to be back by itself."""
        self.hold(False, "gap") if self.held else None; many, took, gaps, lost = 8, [], [], 0; woken = "%s/%s.Woken" % (APP, APP)
        for i in range(many):
            self.begin(); said = adb("install", "-r", args["--apk"], limit=120); new = self.state("(lost|opening|on) FR", 20); time.sleep(i % 4 * .7); n = sh("pidof " + APP)
            at = sh("date '+%m-%d %H:%M:%S.000'"); self.probe.say("gap"); sh("cmd package %s %s" % (("enable", "default-state")[i % 2], woken)); gone, _ = until(lambda: sh("pidof " + APP) != n, 5, .05); self.begin(); t = self.state("on FR", 40)
            if "Success" not in said or new is None or not gone or t is None:
                lost += 1; say("late order %d: installed: %s; its first word after %s s; ended: %s; not back within 40 s" % (i + 1, said[-40:].strip(), new, gone)); self.why(at); self.show(); time.sleep(3)
                if self.page.js("Iter.tunnel.state") != "on":
                    self.connect("FR"); self.state("on FR", 25)
                self.home()
                if lost == 2:
                    break
                continue
            c = self.probe.say("counts").get("gap", {}); took.append(t); gaps.append((c.get("last", 0) - c.get("first", 0)) / 1000 if c.get("out") else 0); time.sleep(.5)
        ok(len(took) == many, "ended by Android in its first moments, a new version begins again and takes the tunnel up by itself, %d times of %d" % (len(took), many))
        note("a new version that Android ended too: open again after %.1f to %.1f s; for %.1f to %.1f s in between something could get out" % (min(took or [0]), max(took or [0]), min(gaps or [0]), max(gaps or [0]))); self.through(51820, "and everything goes through it")

    def p_locked(self):
        """Android's own lock, "Block connections without VPN": with it nothing gets out even when Iter is ended by force."""
        self.hold(False); sh("settings put secure always_on_vpn_app %s; settings put secure always_on_vpn_lockdown 1" % APP); self.again(); ok(self.state("on FR", 60) is not None, "Android's own always-on VPN starts Iter"); time.sleep(1); self.hold(True)
        for card in self.nets():
            a = self.probe.say("call 1.1.1.1:443 " + card); ok("err" in a, "an app that names the network card %s itself is held by Android's own lock" % card, a)
        self.begin(); sh("kill -9 " + sh("pidof " + APP)); ok(self.state("on FR", 60) is not None, "ended by force, it is back"); time.sleep(1); self.hold(False); sh("settings delete secure always_on_vpn_app; settings delete secure always_on_vpn_lockdown")

    def p_removed(self):
        self.hold(False) if self.held else None; said = adb("uninstall", APP); ok("Success" in said, "it can be removed while it is on", said); left = sh("ls -d /data/data/%s /data/user_de/0/%s /sdcard/Android/data/%s 2>/dev/null" % (APP, APP, APP)); ok(not left, "nothing of it is left", left)
        t = self.free(25); ok(t is not None, "and the internet is there")

    def strays(self):
        say("what passed the real network cards beside the tunnel, since the tablet's last start:")
        for k, n in sorted(self.cards.strays().items(), key=lambda x: -x[1])[:60]:
            say("  %5d  %s" % (n, k))
        say("the recorder's own words:", sh("cat /data/local/tmp/stray.txt").replace("\n", " | ")[-300:])

    def run(self):
        self.dir = tempfile.mkdtemp(); subprocess.run([args["--world"], "keys", self.dir, AT], check=True)
        self.secrets = []
        for f in ("FR", "US", "DE"):
            k = re.search(r"PrivateKey = (\S+)", open(os.path.join(self.dir, f + ".conf")).read())[1]
            self.secrets += [k.encode(), k.rstrip("=").encode(), base64.b64decode(k), base64.b64decode(k).hex().encode(), b"[Interface]"]
        out = open(os.path.join(T.SHOTS, "server.txt"), "w"); server = subprocess.Popen([args["--world"], "run", self.dir], stdout=out, stderr=out)
        try:
            return self.parts()
        finally:
            server.terminate(); server.wait()

    def parts(self):
        parts = args.get("--parts", "tablet,first,files,connect,move,dead,silent,networks,card,killed,seal,wifi,restart,update,late,locked,removed").split(",")
        for p in parts:
            if p != "tablet" and not T.lives():
                say("the made-up tablet itself has died before the part \"%s\"" % p); return 3
            say("---------- " + p)
            try:
                getattr(self, "p_" + p)()
            except SystemExit:
                break
            except Exception as e:
                if not T.lives():
                    say("the made-up tablet itself has died, in the part \"%s\": %s" % (p, e)); return 3
                ok(False, "the part \"%s\" was stopped: %s" % (p, e)); traceback.print_exc(limit=4, file=sys.stdout); T.until(lambda: shot("stopped-" + p), 1)
                if p in ("tablet", "files", "connect"):
                    break
                try:
                    if not self.page.alive():
                        self.show()
                except Exception as x:
                    say("the page:", x)
        try:
            say("---------- the end"); self.strays()
            if self.page.said:
                say("the page said:", self.page.said[:12])
        except Exception as e:
            say("no record:", e)
        if not T.lives():
            say("the made-up tablet itself has died at the end"); return 3
        open(os.path.join(T.SHOTS, "iter.txt"), "w").write(adb("logcat", "-d", "-v", "time", "-s", "Iter:V", "AndroidRuntime:E", "chromium:W", "Vpn:V", "Bundle:S")); open(os.path.join(T.SHOTS, "android.txt"), "w").write(adb("logcat", "-d", "-v", "time", "*:I")[-1500000:])
        say("%d right, %d wrong, %d tries to get past it" % (right, len(wrong), getattr(self, "tries", 0)))
        for w in wrong:
            say("  WRONG:", w)
        for n in notes + ["a touch had to be made twice, on " + x for x in self.page.lost]:
            say("  note:", n)
        return 1 if wrong else 0


sys.exit(Trial().run())
