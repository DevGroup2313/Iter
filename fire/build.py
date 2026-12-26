#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Builds Iter for the Fire tablet, and any other tablet or phone from Android 7 on, into fire/out/Iter.apk, which is still to be signed.
It needs Go, a Java compiler, and Android's own tools: a folder of build tools, a platform's android.jar and the NDK. On GitHub's
Linux machine they are found by themselves; elsewhere they are named. Run build.py in the folder above first.

    python3 -I fire/build.py [--tools FOLDER] [--platform android.jar] [--ndk FOLDER] [--only arm64-v8a,x86_64]

The same file is tried and released: nothing in it is made for the trial."""
import glob, hashlib, os, re, shutil, subprocess, sys, zipfile

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(HERE); OUT = os.path.join(HERE, "out")
VERSION = "1.0"
GO = "go1.27.5"
OLDEST, MEANT = 24, 34          # Android 7, the oldest; Android 14, the one it is written for
KINDS = {"arm64-v8a": ("arm64", "aarch64-linux-android%d-clang"), "armeabi-v7a": ("arm", "armv7a-linux-androideabi%d-clang"), "x86_64": ("amd64", "x86_64-linux-android%d-clang")}
args = sys.argv[1:]


def given(name, else_):
    return args[args.index(name) + 1] if name in args else else_


def newest(pattern):
    l = [p for p in glob.glob(pattern) if not re.search(r"beta|preview|ext|rc", p, re.I)]
    return max(l, key=lambda p: [int(x) for x in re.findall(r"\d+", os.path.basename(p))]) if l else ""


def run(*a, **k):
    subprocess.run(list(a), check=True, **k)


def libraries(kinds, ndk):
    """The half in Go, once for each kind of processor, all at the same time."""
    at = os.path.join(ndk, "toolchains", "llvm", "prebuilt", "linux-x86_64", "bin"); going = []
    for kind in kinds:
        arch, cc = KINDS[kind]
        env = dict(os.environ, GOTOOLCHAIN=GO, CGO_ENABLED="1", GOOS="android", GOARCH=arch, GOARM="7", GOFLAGS="-mod=readonly", CC=os.path.join(at, cc % OLDEST))
        flags = "-s -w -buildid= -extldflags=-Wl,-z,max-page-size=16384"      # Android 15 has pages of that size
        going.append((kind, subprocess.Popen(["go", "build", "-buildmode=c-shared", "-trimpath", "-buildvcs=false", "-ldflags", flags, "-o", os.path.join(OUT, "lib", kind, "libiter.so"), "./cmd/lib"], cwd=HERE, env=env)))
    for kind, p in going:
        if p.wait():
            sys.exit("STOPPED: the library for " + kind)


page = os.path.join(ROOT, "app", "Iter.html")
if not os.path.exists(page):
    sys.exit("STOPPED: run build.py in the folder above first")
sdk = os.environ.get("ANDROID_HOME", "")
tools = given("--tools", newest(os.path.join(sdk, "build-tools", "*"))); platform = given("--platform", os.path.join(sdk, "platforms", "android-%d" % MEANT, "android.jar"))
ndk = given("--ndk", os.environ.get("ANDROID_NDK_HOME", "")); kinds = given("--only", ",".join(KINDS)).split(",")
for what in (tools, platform, ndk):
    if not os.path.exists(what):
        sys.exit("STOPPED: not here: " + (what or "one of Android's tools"))
NUMBER = re.search(r'^BUILD = "(\d+)"', open(os.path.join(ROOT, "build.py"), encoding="utf-8").read(), 8)[1]
shutil.rmtree(OUT, ignore_errors=True); os.makedirs(os.path.join(OUT, "assets")); os.makedirs(os.path.join(OUT, "classes")); os.makedirs(os.path.join(OUT, "dex"))
shutil.copyfile(page, os.path.join(OUT, "assets", "Iter.html"))
shutil.copyfile(os.path.join(ROOT, "app", "native.json"), os.path.join(ROOT, "core", "internal", "native", "native.json"))
shutil.copyfile(os.path.join(ROOT, "src", "data", "relays.json"), os.path.join(ROOT, "core", "internal", "relays", "relays.json"))
libraries(kinds, ndk)

# what Android itself reads: the manifest, the seal, the icons
icons = os.path.join(OUT, "icons"); os.makedirs(icons)
for d in glob.glob(os.path.join(ROOT, "assets", "icons", "fire", "mipmap-*")):
    shutil.copytree(d, os.path.join(icons, os.path.basename(d)))
bare = os.path.join(OUT, "bare.apk")
for name, folder in (("res", os.path.join(HERE, "res")), ("icons", icons)):
    run(os.path.join(tools, "aapt2"), "compile", "--dir", folder, "-o", os.path.join(OUT, name + ".zip"))
run(os.path.join(tools, "aapt2"), "link", "-o", bare, "-I", platform, "--manifest", os.path.join(HERE, "AndroidManifest.xml"), os.path.join(OUT, "res.zip"), os.path.join(OUT, "icons.zip"),
    "-A", os.path.join(OUT, "assets"), "--java", os.path.join(OUT, "gen"), "--min-sdk-version", str(OLDEST), "--target-sdk-version", str(MEANT), "--version-code", NUMBER, "--version-name", VERSION + " build " + NUMBER)

# the half in Java, held against Android's own classes and nothing else (-parameters: an older d8 stumbles over a newer javac's nameless ones)
java = glob.glob(os.path.join(HERE, "src", "**", "*.java"), recursive=True) + glob.glob(os.path.join(OUT, "gen", "**", "*.java"), recursive=True)
run("javac", "-source", "8", "-target", "8", "-parameters", "-Xlint:all,-options,-deprecation,-serial", "-Werror", "-encoding", "UTF-8", "-bootclasspath", platform, "-d", os.path.join(OUT, "classes"), *java)
run(os.path.join(tools, "d8"), "--release", "--min-api", str(OLDEST), "--lib", platform, "--output", os.path.join(OUT, "dex"), *glob.glob(os.path.join(OUT, "classes", "**", "*.class"), recursive=True))

with zipfile.ZipFile(bare, "a", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
    for name, path in [("classes.dex", os.path.join(OUT, "dex", "classes.dex"))] + [("lib/%s/libiter.so" % k, os.path.join(OUT, "lib", k, "libiter.so")) for k in kinds]:
        i = zipfile.ZipInfo(name, (1981, 1, 1, 1, 1, 2)); i.compress_type = zipfile.ZIP_DEFLATED; i.external_attr = 0o644 << 16
        z.writestr(i, open(path, "rb").read(), compresslevel=9)
run(os.path.join(tools, "zipalign"), "-p", "-f", "4", bare, os.path.join(OUT, "Iter.apk"))

with zipfile.ZipFile(os.path.join(OUT, "Iter.apk")) as z:                   # what went in is what came out
    for name, path in [("assets/Iter.html", page)] + [("lib/%s/libiter.so" % k, os.path.join(OUT, "lib", k, "libiter.so")) for k in kinds]:
        assert z.read(name) == open(path, "rb").read(), name
    for i in z.infolist():
        print("%-46s %8.1f KB  (%.1f)" % (i.filename, i.file_size / 1e3, i.compress_size / 1e3))
for n in ("bare.apk", "res.zip", "icons.zip"):
    os.remove(os.path.join(OUT, n))
for n in ("assets", "classes", "dex", "gen", "icons", "lib"):
    shutil.rmtree(os.path.join(OUT, n))
b = open(os.path.join(OUT, "Iter.apk"), "rb").read(); print("Iter.apk, not yet signed: %.2f MB  sha256 %s" % (len(b) / 1e6, hashlib.sha256(b).hexdigest()))
