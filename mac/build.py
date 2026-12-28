#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Builds Iter for the Mac, on a Mac that has Go and Apple's command-line tools, into mac/out: Iter.app (the window), the helper that owns
the tunnel (app.iter.tunnel, run by the Mac as its administrator), and Iter-Mac.pkg, which puts both in place (it asks for the Mac's
password, once). Each program is made for Apple silicon and for Intel, in one file. Run build.py in the folder above first.

The helper is made without Apple's packet tunnel, which runs only in programs signed through the Apple Developer Program (the owner's
word, 28 December 2026: "Build with Mac password"). Nothing is signed but by the Mac's own empty signature, so macOS asks once, on the
first opening, whether to open what it cannot check (Iter's notes say how).

    python3 -I mac/build.py [--trial]        --trial also builds the trial, which is never shipped"""
import os, re, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(HERE); OUT = os.path.join(HERE, "out")
VERSION = "1.0"
GO = "go1.27.5"
MACOS = "12.0"


def run(*a, cwd=HERE, **env):
    subprocess.run(list(a), cwd=cwd, env=dict(os.environ, **env), check=True)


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


def swift(out):
    """The window, for both kinds of Mac."""
    parts = []
    for arch in ("arm64", "x86_64"):
        p = out + "-" + arch
        run("swiftc", "-O", "-target", "%s-apple-macos%s" % (arch, MACOS), "-o", p, os.path.join(HERE, "app", "main.swift"),
            "-framework", "Cocoa", "-framework", "WebKit", "-framework", "ServiceManagement")
        parts.append(p)
    run("lipo", "-create", "-output", out, *parts)
    for p in parts:
        os.remove(p)


args = sys.argv[1:]
page = os.path.join(ROOT, "app", "Iter.html")
if not os.path.exists(page):
    sys.exit("STOPPED: run build.py in the folder above first")
NUMBER = re.search(r'^BUILD = "(\d+)"', open(os.path.join(ROOT, "build.py"), encoding="utf-8").read(), 8)[1]
shutil.rmtree(OUT, ignore_errors=True); os.makedirs(OUT)
shutil.copyfile(os.path.join(ROOT, "app", "native.json"), os.path.join(ROOT, "core", "internal", "native", "native.json"))
shutil.copyfile(os.path.join(ROOT, "src", "data", "relays.json"), os.path.join(ROOT, "core", "internal", "relays", "relays.json"))

# the payload, laid out as it will stand on the Mac
pay = os.path.join(OUT, "payload")
app = os.path.join(pay, "Applications", "Iter.app", "Contents")
res = os.path.join(app, "Resources")
for d in (os.path.join(app, "MacOS"), res, os.path.join(pay, "Library", "PrivilegedHelperTools"), os.path.join(pay, "Library", "LaunchDaemons"),
          os.path.join(pay, "Library", "Application Support", "Iter")):
    os.makedirs(d)
swift(os.path.join(app, "MacOS", "Iter"))
go(os.path.join(pay, "Library", "PrivilegedHelperTools", "app.iter.tunnel"), "./cmd/iterd")
info = open(os.path.join(HERE, "pkg", "Info.plist"), encoding="utf-8").read().replace("@VERSION@", VERSION).replace("@BUILD@", NUMBER)
open(os.path.join(app, "Info.plist"), "w", encoding="utf-8").write(info)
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
shutil.copyfile(os.path.join(HERE, "pkg", "uninstall.sh"), os.path.join(pay, "Library", "Application Support", "Iter", "uninstall.sh"))
os.chmod(os.path.join(pay, "Library", "Application Support", "Iter", "uninstall.sh"), 0o755)
run("codesign", "--force", "--sign", "-", os.path.join(pay, "Library", "PrivilegedHelperTools", "app.iter.tunnel"))
run("codesign", "--force", "--deep", "--sign", "-", os.path.join(pay, "Applications", "Iter.app"))

# the installer
scripts = os.path.join(OUT, "scripts"); shutil.copytree(os.path.join(HERE, "pkg", "scripts"), scripts)
for s in os.listdir(scripts):
    os.chmod(os.path.join(scripts, s), 0o755)
part = os.path.join(OUT, "iter-part.pkg")
run("pkgbuild", "--root", pay, "--identifier", "app.iter.pkg", "--version", "%s.%s" % (VERSION, NUMBER), "--scripts", scripts,
    "--install-location", "/", "--ownership", "recommended", part)
run("productbuild", "--identifier", "app.iter.pkg", "--version", "%s.%s" % (VERSION, NUMBER), "--package", part, os.path.join(OUT, "Iter-Mac.pkg"))
os.remove(part)
if "--trial" in args:
    go(os.path.join(OUT, "trial"), "./cmd/trial")
print("Iter %s (build %s) for the Mac: %s" % (VERSION, NUMBER, ", ".join(sorted(os.listdir(OUT)))))
