#!/usr/bin/env python3
"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
Iter's icons, all from the approved globe standing open (assets/icons/globe-day.png and globe-night.png, 1024 points, on nothing).
The owner's rule for every app: the emblem alone, filling its place, with no plate or white square round it.

  windows/iter.ico             16 to 256 points: the Night globe, whose lit windows read best on any taskbar
  windows/tray-*.ico           the seal by the clock: by Day and by Night, off (whole colours, dimmed) and on (a fine golden ring)
  mac/iter.icns, bar-*.png     the globe alone, edge to edge; the seal in the menu bar, off and on, by Night and by Day (bar-day-*)
  ios/*.png                    Apple always draws a rounded square and paints what is empty, so the square is filled edge to edge: the dark
                               library blue by Day and by Night alike (the owner's word, 26 December 2026), and its grey form, which
                               Apple colours itself, for the tinted look
  fire/mipmap-*/               the globe alone

Run: python3 -I tools/make_icons.py"""
import io, os, struct
import numpy as np
from PIL import Image, ImageDraw, ImageFilter, ImageEnhance

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "assets", "icons")


def master(look):
    return Image.open(os.path.join(OUT, "globe-%s.png" % look)).convert("RGBA")


def small(im, n):
    """a smaller copy, its colours weighted by how solid they are; the smallest get more light and contrast, so that the break, the gold
    and the blue still read"""
    a = np.asarray(im).astype(np.float32) / 255; a = a.copy(); a[..., :3] *= a[..., 3:]
    c = [np.asarray(Image.fromarray(a[..., k]).resize((n, n), Image.LANCZOS)) for k in range(4)]
    al = np.clip(c[3], 0, 1); rgb = np.clip(np.stack(c[:3], -1) / np.maximum(al, 1e-3)[..., None], 0, 1)
    o = Image.fromarray((np.concatenate([rgb, al[..., None]], -1) * 255 + .5).astype(np.uint8), "RGBA"); r = o.convert("RGB")
    if n <= 64:
        k = (64 - n) / 48.0; r = ImageEnhance.Color(r).enhance(1.05 + .28 * k); r = ImageEnhance.Brightness(r).enhance(1.05 + .20 * k); r = ImageEnhance.Contrast(r).enhance(1.03 + .15 * k)
    r = r.filter(ImageFilter.UnsharpMask(.7 if n < 100 else .9, 70 if n < 100 else 45, 0)); r.putalpha(o.getchannel("A")); return r


def ico(path, pics):
    """an .ico of PNG pictures (Windows reads them at every size since Vista); the first is the largest"""
    data = []
    for im in pics:
        b = io.BytesIO(); im.save(b, "PNG", optimize=True); data.append((im.size[0], b.getvalue()))
    head = struct.pack("<HHH", 0, 1, len(data)); at = 6 + 16 * len(data); body = b""
    for n, d in data:
        head += struct.pack("<BBBBHHII", n % 256, n % 256, 0, 0, 1, 32, len(d), at + len(body)); body += d
    open(path, "wb").write(head + body)


def icns(path, im):
    out = b""
    for kind, n in ((b"icp4", 16), (b"icp5", 32), (b"ic11", 32), (b"ic12", 64), (b"ic07", 128), (b"ic13", 256), (b"ic08", 256), (b"ic14", 512), (b"ic09", 512), (b"ic10", 1024)):
        b = io.BytesIO(); (im if n == 1024 else small(im, n)).save(b, "PNG", optimize=True); d = b.getvalue(); out += kind + struct.pack(">I", len(d) + 8) + d
    open(path, "wb").write(b"icns" + struct.pack(">I", len(out) + 8) + out)


def tray(look, on, n):
    s = 8; big = Image.new("RGBA", (n * s, n * s), (0, 0, 0, 0)); d = ImageDraw.Draw(big); pad = 1.0 if n >= 20 else .6
    if on:      # a fine golden ring, lit
        d.ellipse((0, 0, n * s - 1, n * s - 1), fill=(255, 212, 122, 255)); d.ellipse((s * .45, s * .45, n * s - 1 - s * .45, n * s - 1 - s * .45), fill=(238, 184, 86, 255)); pad = 1.55 if n >= 20 else 1.25
    ring = big.resize((n, n), Image.LANCZOS); g = small(master(look), max(8, int(round((n - 2 * pad) * 1.0))))
    if not on:
        r = ImageEnhance.Color(g.convert("RGB")).enhance(.62); r.putalpha(g.getchannel("A")); g = r
    ring.alpha_composite(g, ((n - g.size[0]) // 2, (n - g.size[1]) // 2)); return ring


def square():
    n = 1024; y, x = np.mgrid[0:n, 0:n].astype(np.float32) / (n - 1)
    def mix(a, b, t): return a + (b - a) * t[..., None]
    c = mix(np.array([.055, .060, .125]), np.array([.105, .070, .125]), np.clip(y * 1.05, 0, 1)); g = np.exp(-(((x - .5) ** 2 + (y - .5) ** 2) / .16)); c = mix(c, np.array([.135, .215, .47]), g * .85); h = np.exp(-((np.sqrt((x - .5) ** 2 + (y - .5) ** 2) - .43) / .030) ** 2); c = c + h[..., None] * np.array([.30, .21, .09]) * .75
    bg = Image.fromarray((np.clip(c, 0, 1) * 255 + .5).astype(np.uint8)).convert("RGBA"); m = 884; g = small(master("night"), m); at = (n - m) // 2
    sh = Image.new("RGBA", (n, n), (0, 0, 0, 0)); sh.paste((0, 0, 0, 170), (at, at + 26), g.getchannel("A")); bg.alpha_composite(sh.filter(ImageFilter.GaussianBlur(26))); bg.alpha_composite(g, (at, at - 4)); return bg.convert("RGB")


def main():
    for d in ("windows", "mac", "ios", "fire"):
        os.makedirs(os.path.join(OUT, d), exist_ok=True)
    night, day = master("night"), master("day"); assert night.size == day.size == (1024, 1024)
    ico(os.path.join(OUT, "windows", "iter.ico"), [small(night, n) for n in (256, 128, 96, 64, 48, 40, 32, 24, 20, 16)])
    for look in ("day", "night"):
        for on in (False, True):
            ico(os.path.join(OUT, "windows", "tray-%s-%s.ico" % (look, "on" if on else "off")), [tray(look, on, n) for n in (64, 48, 40, 32, 28, 24, 20, 16)])
    icns(os.path.join(OUT, "mac", "iter.icns"), night)
    for on in (False, True):      # the menu bar: 18 points, at one, two and three times; by Night (bar-*) and by Day (bar-day-*, 28 December 2026)
        for k in (1, 2, 3): tray("night", on, 18 * k).save(os.path.join(OUT, "mac", "bar-%s@%dx.png" % ("on" if on else "off", k)), optimize=True)
        for k in (1, 2, 3): tray("day", on, 18 * k).save(os.path.join(OUT, "mac", "bar-day-%s@%dx.png" % ("on" if on else "off", k)), optimize=True)
    dark = square(); dark.save(os.path.join(OUT, "ios", "icon.png"), optimize=True); dark.convert("L").save(os.path.join(OUT, "ios", "icon-tinted.png"), optimize=True)
    for name, n in (("mdpi", 48), ("hdpi", 72), ("xhdpi", 96), ("xxhdpi", 144), ("xxxhdpi", 192)):
        os.makedirs(os.path.join(OUT, "fire", "mipmap-" + name), exist_ok=True); small(night, n).save(os.path.join(OUT, "fire", "mipmap-" + name, "ic_launcher.png"), optimize=True)
    for look in ("day", "night"): small(master(look), 96).save(os.path.join(OUT, "fire", "seal_%s.png" % look), optimize=True)
    print("icons written:", sum(len(f) for _, _, f in os.walk(OUT)), "files,", sum(os.path.getsize(os.path.join(d, x)) for d, _, f in os.walk(OUT) for x in f) // 1024, "KB")


if __name__ == "__main__":
    main()
