#!/usr/bin/env python3
"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
The two pictures of the Windows installer, by Day and by Night, from the approved globe: the globe alone, on nothing, in the corner of
each page, and the same globe on nothing at the side of the last page, with its light on the ground below it. No plate, no square.

Run: python3 -I tools/make_setup_art.py"""
import os
import numpy as np
from PIL import Image, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "assets", "icons", "windows")


def down(im, n):
    """a smaller copy whose edges carry no dark rim: colours are weighted by how solid they are"""
    a = np.asarray(im).astype(np.float32) / 255; a = a.copy(); a[..., :3] *= a[..., 3:]
    c = [np.asarray(Image.fromarray(a[..., k]).resize((n, n), Image.LANCZOS)) for k in range(4)]
    al = np.clip(c[3], 0, 1); rgb = np.clip(np.stack(c[:3], -1) / np.maximum(al, 1e-3)[..., None], 0, 1)
    return Image.fromarray((np.concatenate([rgb, al[..., None]], -1) * 255 + .5).astype(np.uint8), "RGBA")


for look, shade, much in (("day", (58, 66, 140), .34), ("night", (0, 0, 0), .62)):
    globe = Image.open(os.path.join(ROOT, "assets", "icons", "globe-%s.png" % look)).convert("RGBA")
    small = down(globe, 126); r = small.convert("RGB").filter(ImageFilter.UnsharpMask(.8, 55, 0)); r.putalpha(small.getchannel("A"))
    corner = Image.new("RGBA", (159, 159), (0, 0, 0, 0)); corner.paste(r, (5, 22)); corner.save(os.path.join(OUT, "setup-corner-%s.png" % look), optimize=True)      # with air above it and at its right
    W, H, N = 534, 1022, 452
    side = Image.new("RGBA", (W, H), (0, 0, 0, 0)); x, y = (W - N) // 2, 214
    yy, xx = np.mgrid[0:H, 0:W].astype(np.float32); d = ((xx - W / 2) / (N * .32)) ** 2 + ((yy - (y + N + 34)) / 17.0) ** 2     # its shadow, on the ground,
    side_way = np.clip((W / 2 - np.abs(xx - W / 2) - 8) / 120, 0, 1); side_way = side_way * side_way * (3 - 2 * side_way)          # gone before the picture's edges
    s = np.zeros((H, W, 4), np.uint8); s[..., :3] = shade; s[..., 3] = (np.exp(-d * .9) * side_way * 255 * much).astype(np.uint8)
    side = Image.alpha_composite(side, Image.fromarray(s, "RGBA").filter(ImageFilter.GaussianBlur(5)))
    side.alpha_composite(down(globe, N), (x, y)); side.save(os.path.join(OUT, "setup-side-%s.png" % look), optimize=True)
for n in sorted(os.listdir(OUT)):
    if n.startswith("setup-"):
        print(n, Image.open(os.path.join(OUT, n)).size, os.path.getsize(os.path.join(OUT, n)))
