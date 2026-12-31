#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Builds Iter for the Mac, on a Mac that has Go and Apple's command-line tools, into mac/out: Iter.app (the window), the helper that owns
the tunnel (app.iter.tunnel, run by the Mac as its administrator), and Iter-Mac.pkg, which puts both in place (it asks for the Mac's
password, once). Each program is made for Apple silicon and for Intel, in one file. Run build.py in the folder above first.

The helper is made without Apple's packet tunnel, which runs only in programs signed through the Apple Developer Program (the owner's
word, 28 December 2026: "Build with Mac password"). Nothing is signed but by the Mac's own empty signature, so macOS asks once, on the
first opening, whether to open what it cannot check (Iter's notes say how).

    python3 -I mac/build.py [--trial]        --trial also builds the two programs of the trial, which are never shipped"""
import html, os, plistlib, re, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(HERE); OUT = os.path.join(HERE, "out")
VERSION = "1.0"
GO = "go1.26.12"       # the last Go whose programs run on macOS 12; from Go 1.27 on they need macOS 13
MACOS = "12.0"
FOLDER = {"pt": "pt-BR"}      # the names Apple gives to the folders of languages, where they are not ours


def run(*a, cwd=HERE, stdout=None, **env):
    subprocess.run(list(a), cwd=cwd, env=dict(os.environ, **env), stdout=stdout, check=True)


def go(out, pkg):
    """One Go program for both kinds of Mac."""
    parts = []
    for arch in ("arm64", "amd64"):
        p = out + "-" + arch
        run("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid=", "-o", p, pkg,
            GOTOOLCHAIN=GO, CGO_ENABLED="0", GOOS="darwin", GOARCH=arch, GOFLAGS="-mod=readonly", MACOSX_DEPLOYMENT_TARGET=MACOS)
        parts.append(p)
    run("lipo", "-create", "-output", out, *parts)
    for p in parts:
        os.remove(p)


def swift(out, *source):
    """One Swift program for both kinds of Mac."""
    parts = []
    for arch in ("arm64", "x86_64"):
        p = out + "-" + arch
        run("swiftc", "-O", "-target", "%s-apple-macos%s" % (arch, MACOS), "-o", p, os.path.join(HERE, *source))
        parts.append(p)
    run("lipo", "-create", "-output", out, *parts)
    for p in parts:
        os.remove(p)


args = sys.argv[1:]
page = os.path.join(ROOT, "app", "Iter.html")
if not os.path.exists(page):
    sys.exit("STOPPED: run build.py in the folder above first")
NUMBER = re.search(r'^BUILD = "(\d+)"', open(os.path.join(ROOT, "build.py"), encoding="utf-8").read(), 8)[1]
sys.path.insert(0, os.path.join(ROOT, "tools"))
import words as W  # noqa: E402

WORDS = W.read()
say = lambda key, lang: WORDS[key][lang]
shutil.rmtree(OUT, ignore_errors=True); os.makedirs(OUT)
shutil.copyfile(os.path.join(ROOT, "app", "native.json"), os.path.join(ROOT, "core", "internal", "native", "native.json"))
shutil.copyfile(os.path.join(ROOT, "src", "data", "relays.json"), os.path.join(ROOT, "core", "internal", "relays", "relays.json"))

# the payload, laid out as it will stand on the Mac
pay = os.path.join(OUT, "payload")
app = os.path.join(pay, "Applications", "Iter.app", "Contents")
res = os.path.join(app, "Resources")
for d in (os.path.join(app, "MacOS"), res, os.path.join(pay, "Library", "PrivilegedHelperTools"), os.path.join(pay, "Library", "LaunchDaemons"),
          os.path.join(pay, "Library", "LaunchAgents"), os.path.join(pay, "Library", "Application Support", "Iter")):
    os.makedirs(d)
swift(os.path.join(app, "MacOS", "Iter"), "app", "main.swift")
go(os.path.join(pay, "Library", "PrivilegedHelperTools", "app.iter.tunnel"), "./cmd/iterd")
info = open(os.path.join(HERE, "pkg", "Info.plist"), encoding="utf-8").read().replace("@VERSION@", VERSION).replace("@BUILD@", NUMBER)
open(os.path.join(app, "Info.plist"), "w", encoding="utf-8").write(info.replace("@PLACE@", say("mac.place", "en")))
for l in W.LANGS:      # what the Mac says when Iter asks to know the network's name, in the Mac's own language
    d = os.path.join(res, FOLDER.get(l, l) + ".lproj"); os.makedirs(d)
    with open(os.path.join(d, "InfoPlist.strings"), "wb") as f:
        plistlib.dump({k: say("mac.place", l) for k in ("NSLocationUsageDescription", "NSLocationWhenInUseUsageDescription")}, f, fmt=plistlib.FMT_BINARY)
shutil.copyfile(page, os.path.join(res, "Iter.html"))
shutil.copyfile(os.path.join(ROOT, "app", "native.json"), os.path.join(res, "native.json"))
icons = os.path.join(ROOT, "assets", "icons", "mac")
shutil.copyfile(os.path.join(icons, "iter.icns"), os.path.join(res, "iter.icns"))
for look in ("", "day-"):
    for on in ("on", "off"):
        for k in (1, 2, 3):   # NSImage(named:) finds bar-on.png and its @2x and @3x kin
            src = os.path.join(icons, "bar-%s%s@%dx.png" % (look, on, k))
            shutil.copyfile(src, os.path.join(res, "bar-%s%s%s.png" % (look, on, "" if k == 1 else "@%dx" % k)))
for name in ("LICENCE.txt", "THIRD_PARTY_NOTICES.txt"):
    shutil.copyfile(os.path.join(ROOT, name), os.path.join(res, name))
shutil.copyfile(os.path.join(HERE, "pkg", "app.iter.tunnel.plist"), os.path.join(pay, "Library", "LaunchDaemons", "app.iter.tunnel.plist"))
shutil.copyfile(os.path.join(HERE, "pkg", "app.iter.window.plist"), os.path.join(pay, "Library", "LaunchAgents", "app.iter.window.plist"))
shutil.copyfile(os.path.join(HERE, "pkg", "uninstall.sh"), os.path.join(pay, "Library", "Application Support", "Iter", "uninstall.sh"))
os.chmod(os.path.join(pay, "Library", "Application Support", "Iter", "uninstall.sh"), 0o755)
run("codesign", "--force", "--sign", "-", os.path.join(pay, "Library", "PrivilegedHelperTools", "app.iter.tunnel"))
run("codesign", "--force", "--deep", "--sign", "-", os.path.join(pay, "Applications", "Iter.app"))

# the installer
scripts = os.path.join(OUT, "scripts"); shutil.copytree(os.path.join(HERE, "pkg", "scripts"), scripts)
for s in os.listdir(scripts):
    os.chmod(os.path.join(scripts, s), 0o755)
part = os.path.join(OUT, "iter-part.pkg")
parts = os.path.join(OUT, "parts.plist")       # Iter.app goes to Applications and nowhere else, even if a copy of it lies in another folder
with open(parts, "wb") as f:
    plistlib.dump([{"RootRelativeBundlePath": "Applications/Iter.app", "BundleIsRelocatable": False, "BundleIsVersionChecked": False,
                    "BundleHasStrictIdentifier": True, "BundleOverwriteAction": "upgrade"}], f)
run("pkgbuild", "--root", pay, "--component-plist", parts, "--identifier", "app.iter.pkg", "--version", "%s.%s" % (VERSION, NUMBER),
    "--scripts", scripts, "--install-location", "/", "--ownership", "recommended", part)
faces = os.path.join(OUT, "faces"); os.makedirs(faces)      # the installer's own window: Iter's globe by Day and by Night, and a few words in eight languages
for look in ("day", "night"):
    two = []
    for k in (1, 2):
        two.append(os.path.join(OUT, "%s-%d.png" % (look, k)))
        run("sips", "-z", str(132 * k), str(132 * k), os.path.join(ROOT, "assets", "icons", "globe-%s.png" % look), "--out", two[-1], stdout=subprocess.DEVNULL)
    run("tiffutil", "-cathidpicheck", *two, "-out", os.path.join(faces, look + ".tiff"))
for l in W.LANGS:
    d = os.path.join(faces, FOLDER.get(l, l) + ".lproj"); os.makedirs(d)
    e = lambda key: html.escape(say(key, l), quote=False)
    open(os.path.join(d, "welcome.html"), "w", encoding="utf-8").write(
        '<!DOCTYPE html>\n<html lang="%s"><head><meta charset="utf-8"><style>:root { color-scheme: light dark } body { margin: 8px 12px; color: #20284e; font: 13.5px/1.55 -apple-system, sans-serif }'
        ' h1 { margin: 0 0 12px; font: 600 21px/1.25 ui-serif, "New York", Georgia, serif } p { margin: 0 0 11px } @media (prefers-color-scheme: dark) { body { color: #efe6d4 } }</style></head>'
        '<body><h1>%s</h1><p>%s</p><p>%s</p></body></html>\n' % (FOLDER.get(l, l), e("ins.mac.h"), e("ins.mac.p"), e("ins.mac.off")))
plan = os.path.join(OUT, "plan.xml")
open(plan, "w", encoding="utf-8").write("""<?xml version="1.0" encoding="utf-8"?>
<installer-gui-script minSpecVersion="2">
  <title>Iter</title>
  <options customize="never" require-scripts="false" rootVolumeOnly="true" hostArchitectures="arm64,x86_64"/>
  <volume-check><allowed-os-versions><os-version min="%s"/></allowed-os-versions></volume-check>
  <background file="day.tiff" mime-type="image/tiff" alignment="bottomleft" scaling="none"/>
  <background-darkAqua file="night.tiff" mime-type="image/tiff" alignment="bottomleft" scaling="none"/>
  <welcome file="welcome.html" mime-type="text/html"/>
  <choices-outline><line choice="iter"/></choices-outline>
  <choice id="iter" title="Iter"><pkg-ref id="app.iter.pkg"/></choice>
  <pkg-ref id="app.iter.pkg" version="%s.%s" onConclusion="none">iter-part.pkg</pkg-ref>
</installer-gui-script>
""" % (MACOS, VERSION, NUMBER))
run("productbuild", "--distribution", plan, "--resources", faces, "--package-path", OUT, "--identifier", "app.iter.pkg", "--version", "%s.%s" % (VERSION, NUMBER),
    os.path.join(OUT, "Iter-Mac.pkg"))
for x in [part, parts, plan] + [os.path.join(OUT, "%s-%d.png" % (look, k)) for look in ("day", "night") for k in (1, 2)]:
    os.remove(x)
if "--trial" in args:
    go(os.path.join(OUT, "trial"), "./cmd/trial")
    swift(os.path.join(OUT, "reach"), "trial", "reach.swift")
print("Iter %s (build %s) for the Mac: %s" % (VERSION, NUMBER, ", ".join(sorted(os.listdir(OUT)))))
