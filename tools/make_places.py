"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
Where the globe turns to for each country: the middle of its largest piece of land (or, where that middle falls outside the land, its
most inland point), and how far that piece reaches, in degrees. Read from the picture of numbers that make_ids.py writes.
python3 -I tools/make_places.py <ids.bin.png> <ids.json> <out.json>"""
import json, sys
import numpy as np
from PIL import Image
from scipy import ndimage as ndi

Image.MAX_IMAGE_PIXELS = None
a = np.asarray(Image.open(sys.argv[1])).astype(np.uint8)
codes = json.load(open(sys.argv[2]))["codes"]
H, W = a.shape
lat = (0.5 - (np.arange(H) + 0.5) / H) * np.pi
lon = ((np.arange(W) + 0.5) / W - 0.5) * 2 * np.pi
out = {}
boxes = ndi.find_objects(a)
for n, c in enumerate(codes):
    if not n:
        continue
    b = boxes[n - 1]
    if b is None:
        print("nothing drawn for", c); continue
    wide = b[1].stop - b[1].start > W * 0.9                       # across the date line: turned half round before it is measured
    m = np.roll(a, W // 2, 1) == n if wide else a == n
    bb = ndi.find_objects(m.astype(np.uint8))[0]
    y0, x0 = bb[0].start, bb[1].start
    s = np.pad(m[bb], 1)
    lab, k = ndi.label(s, np.ones((3, 3)))
    area = ndi.sum(s * np.pad(np.cos(lat[bb[0]]), 1)[:, None], lab, range(1, k + 1))
    big = lab == int(np.argmax(area)) + 1
    yy, xx = np.nonzero(big)
    la = lat[np.clip(yy - 1 + y0, 0, H - 1)]
    lo = lon[(xx - 1 + x0 + (W // 2 if wide else 0)) % W]
    v = np.stack([np.cos(la) * np.cos(lo), np.cos(la) * np.sin(lo), np.sin(la)], -1)
    w = np.cos(la)[:, None]
    p = (v * w).sum(0); p /= np.linalg.norm(p)
    i = int(np.argmax(v @ p))
    if np.degrees(np.arccos(np.clip(v[i] @ p, -1, 1))) > 0.12:    # its middle is not on its land
        d = ndi.distance_transform_edt(big)
        i = int(np.argmax(d[yy, xx])); p = v[i]
    r = np.degrees(np.arccos(np.clip(v @ p, -1, 1)).max())
    out[c] = [round(float(np.degrees(np.arctan2(p[1], p[0]))), 2), round(float(np.degrees(np.arcsin(p[2]))), 2), round(float(r), 2)]
json.dump(out, open(sys.argv[3], "w"), separators=(",", ":"))
print(len(out), "places")
for c in "US CA FR GB ES DE HT NO HR CL JP SG HK LU NZ FJ RU ID CY XK".split():
    print(c, out.get(c), end="; ")
print()
