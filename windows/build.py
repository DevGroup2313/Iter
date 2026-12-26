#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Builds Iter for Windows on any computer that has Go, into windows/out: Iter.exe (the window), IterTunnel.exe (the service that owns the
tunnel) and wireguard.dll (WireGuard's own signed driver, downloaded from its maker and checked). Run build.py in the folder above first.

    python3 -I windows/build.py [--driver FILE.zip] [--trial]        --trial also builds trial.exe, which is never shipped"""
import hashlib, io, json, os, re, shutil, subprocess, sys, urllib.request, zipfile

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(HERE); OUT = os.path.join(HERE, "out")
VERSION = "1.0"
GO = "go1.27.5"
WINRES = "github.com/tc-hib/go-winres@v0.3.3"
DRIVER = ("https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip", "dceb30a9bc4be48cce0f74160fc88a585a2c2627366e8f846fc6658f9038dace")


def go(*a, **env):
    e = dict(os.environ, GOTOOLCHAIN=GO, CGO_ENABLED="0", **env)
    subprocess.run(["go"] + list(a), cwd=HERE, env=e, check=True)


def resources(cmd, name, icons, manifest):
    """The icons, the manifest and the details Windows shows of a program."""
    d = os.path.join(HERE, "cmd", cmd); tmp = os.path.join(OUT, "res"); os.makedirs(tmp, exist_ok=True)
    build = NUMBER; four = "%s.%s.0" % (VERSION, build)
    info = {"#1": {"0000": {"fixed": {"file_version": four, "product_version": four}, "info": {"0409": {
        "CompanyName": "Yannie D. Forest", "FileDescription": name, "FileVersion": VERSION, "InternalName": cmd, "LegalCopyright": "© 2026 Yannie D. Forest. All rights reserved.",
        "OriginalFilename": {"iter": "Iter.exe", "itertunnel": "IterTunnel.exe"}[cmd], "ProductName": "Iter", "ProductVersion": "%s (build %s)" % (VERSION, build)}}}}}
    res = {"RT_GROUP_ICON": {k: {"0000": os.path.relpath(os.path.join(ROOT, "assets", "icons", "windows", v), tmp)} for k, v in icons.items()}, "RT_MANIFEST": {"#1": {"0409": manifest}}, "RT_VERSION": info}
    path = os.path.join(tmp, cmd + ".json"); json.dump(res, open(path, "w", encoding="utf-8"), ensure_ascii=False)
    subprocess.run(["go", "run", WINRES, "make", "--in", path, "--out", os.path.join(d, "rsrc"), "--arch", "amd64"], cwd=OUT, env=dict(os.environ, GOTOOLCHAIN=GO, GOFLAGS="-mod=mod"), check=True)


def manifest(ui, name):
    return {"identity": {"name": name, "version": "%s.0.0" % VERSION}, "description": name, "minimum-os": "win10", "execution-level": "as invoker", "ui-access": False, "auto-elevate": False,
            "dpi-awareness": "per monitor v2" if ui else "system", "disable-theming": False, "disable-window-filtering": False, "high-resolution-scrolling-aware": False, "ultra-high-resolution-scrolling-aware": False, "long-path-aware": True, "printer-driver-isolation": False, "gdi-scaling": False, "segment-heap": False, "use-common-controls-v6": ui}


def words():
    """The installer's own words, from src/words, as Inno Setup reads them (UTF-8 with its mark)."""
    sys.path.insert(0, os.path.join(ROOT, "tools"))
    import words as W
    rows = W.read(); bad = W.check(rows)
    if bad:
        sys.exit("STOPPED: " + "\n".join(bad))
    out = ["#define Version \"%s\"" % VERSION, "#define Four \"%s.%s.0\"" % (VERSION, NUMBER), "[Messages]"]
    put = lambda name, r: ["%s.%s=%s" % (l, name, r[l].replace("%", "%%")) for l in W.LANGS]
    out += put("WizardSelectTasks", rows["ins.page.h"]) + put("SelectTasksDesc", rows["app.tag"]) + put("SelectTasksLabel2", rows["ins.page.p"]) + ["[CustomMessages]"]
    for k, r in rows.items():
        if k.startswith("ins."):
            out += put(k.replace(".", "_"), r)
    open(os.path.join(OUT, "words.iss"), "w", encoding="utf-8-sig", newline="\r\n").write("\n".join(out) + "\n")
    if "--trial" in args:       # the names of the keys, for the trial that presses them
        json.dump({k: [r[l] for l in W.LANGS] for k, r in rows.items()}, open(os.path.join(OUT, "words.json"), "w", encoding="utf-8"), ensure_ascii=False)


def driver(given):
    raw = open(given, "rb").read() if given else urllib.request.urlopen(DRIVER[0], timeout=120).read()
    got = hashlib.sha256(raw).hexdigest()
    if got != DRIVER[1]:
        sys.exit("STOPPED: the driver is not the one that was read and checked: " + got)
    z = zipfile.ZipFile(io.BytesIO(raw))
    for inside, name in (("wireguard-nt/bin/amd64/wireguard.dll", "wireguard.dll"), ("wireguard-nt/LICENSE.txt", "wireguard-licence.txt")):
        open(os.path.join(OUT, name), "wb").write(z.read(inside))


args = sys.argv[1:]
page = os.path.join(ROOT, "app", "Iter.html")
if not os.path.exists(page):
    sys.exit("STOPPED: run build.py in the folder above first")
NUMBER = re.search(r'^BUILD = "(\d+)"', open(os.path.join(ROOT, "build.py"), encoding="utf-8").read(), 8)[1]
shutil.rmtree(OUT, ignore_errors=True); os.makedirs(OUT)
shutil.copyfile(page, os.path.join(HERE, "cmd", "iter", "Iter.html"))
shutil.copyfile(os.path.join(ROOT, "app", "native.json"), os.path.join(ROOT, "core", "internal", "native", "native.json"))
shutil.copyfile(os.path.join(ROOT, "src", "data", "relays.json"), os.path.join(ROOT, "core", "internal", "relays", "relays.json"))
seals = {"%s_%s" % (l.upper(), s.upper()): "tray-%s-%s.ico" % (l, s) for l in ("day", "night") for s in ("off", "on")}
resources("iter", "Iter", dict({"APP": "iter.ico"}, **seals), manifest(True, "Iter"))
resources("itertunnel", "Iter", {"APP": "iter.ico"}, manifest(False, "IterTunnel"))
shutil.rmtree(os.path.join(OUT, "res"))
W = dict(GOOS="windows", GOARCH="amd64", GOFLAGS="-mod=readonly")
go("build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid= -H windowsgui", "-o", os.path.join(OUT, "Iter.exe"), "./cmd/iter", **W)
go("build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid=", "-o", os.path.join(OUT, "IterTunnel.exe"), "./cmd/itertunnel", **W)
if "--trial" in args:
    go("build", "-trimpath", "-buildvcs=false", "-o", os.path.join(OUT, "trial.exe"), "./cmd/trial", **W)
driver(args[args.index("--driver") + 1] if "--driver" in args else "")
words()
for n in sorted(os.listdir(OUT)):
    b = open(os.path.join(OUT, n), "rb").read(); print("%-24s %6.2f MB  sha256 %s" % (n, len(b) / 1e6, hashlib.sha256(b).hexdigest()))
