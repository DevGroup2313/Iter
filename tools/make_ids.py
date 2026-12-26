"""The countries of the live globe as one picture of numbers: each point's country (Natural Earth 1:50m, by way of world-atlas),
and a list from number to country code. Written as raw bytes, deflated; the page inflates it, colours by it and finds what was tapped.
python3 -I make_ids.py <countries-50m.json> <countries.json of Iter> <land.png> <out.bin> <out.json> [width]"""
import json, sys, zlib
import numpy as np
from PIL import Image, ImageDraw
from scipy import ndimage as ndi

TOPO, NAMES, LANDP, OUTB, OUTJ = sys.argv[1:6]
W = int(sys.argv[6]) if len(sys.argv) > 6 else 4096
H = W // 2
Image.MAX_IMAGE_PIXELS = None
t = json.load(open(TOPO, encoding="utf-8"))
(sx, sy), (tx, ty) = t["transform"]["scale"], t["transform"]["translate"]
arcs = []
for a in t["arcs"]:
    x = y = 0
    pts = []
    for dx, dy in a:
        x += dx; y += dy
        pts.append((x * sx + tx, y * sy + ty))
    arcs.append(pts)


def ring(idx):
    out = []
    for i in idx:
        p = arcs[i] if i >= 0 else arcs[~i][::-1]
        out.extend(p if not out else p[1:])
    return out


# Natural Earth names a country by its ISO number; the few without one are read by name
NUM = json.load(open(sys.argv[7])) if len(sys.argv) > 7 else None
geoms = t["objects"]["countries"]["geometries"]
print(len(geoms), "shapes; without a number:", [g["properties"]["name"] for g in geoms if not g.get("id")])
num2 = {}
import os
for line in open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "iso_num.txt")):
    a, n = line.split()
    num2[n] = a
byname = {"Kosovo": "XK", "N. Cyprus": "CY", "Somaliland": "SO", "Siachen Glacier": None, "Indian Ocean Ter.": "CC", "Ashmore and Cartier Is.": "AU"}
codes, img = ["--"], Image.new("I", (W * 2, H * 2), 0)
dr = ImageDraw.Draw(img)
order = []
for g in geoms:
    c = num2.get(str(g.get("id", "")).zfill(3)) if g.get("id") else byname.get(g["properties"]["name"], "??")
    if c == "??" or (g.get("id") and c is None):
        print("no code for", g.get("id"), g["properties"]["name"]); continue
    if c is None:
        continue
    if c not in codes:
        codes.append(c)
    order.append((codes.index(c), g))
sc = lambda p: ((p[0] + 180) / 360 * W * 2, (90 - p[1]) / 180 * H * 2)
for n, g in order:
    polys = [g["arcs"]] if g["type"] == "Polygon" else g["arcs"] if g["type"] == "MultiPolygon" else []
    for poly in polys:
        rs = [ring(r) for r in poly]
        dr.polygon([sc(p) for p in rs[0]], fill=n)
        for hole in rs[1:]:                                       # a country within another is drawn over its hole in its own turn
            dr.polygon([sc(p) for p in hole], fill=0)
for n, g in order:                                                # small countries last, so that none is lost under its neighbour
    polys = [g["arcs"]] if g["type"] == "Polygon" else g["arcs"] if g["type"] == "MultiPolygon" else []
    for poly in polys:
        r0 = [sc(p) for p in ring(poly[0])]
        xs, ys = [p[0] for p in r0], [p[1] for p in r0]
        if (max(xs) - min(xs)) * (max(ys) - min(ys)) < 5000:
            dr.polygon(r0, fill=n, outline=n)
a = np.asarray(img)[::2, ::2].astype(np.uint8)
assert len(codes) < 256
land = np.asarray(Image.open(LANDP).convert("L").resize((W, H), Image.BILINEAR)) > 100
none = a == 0                                                     # every piece of land belongs to its nearest country, and no sea to any but near a coast
d, (iy, ix) = ndi.distance_transform_edt(none, return_indices=True)
near = a[iy, ix]
a = np.where(none & (d < 5), near, a)                             # a little past the coast, so that the coast itself is coloured
a = np.where(~land & (ndi.distance_transform_edt(~land) > 4), 0, a).astype(np.uint8)
raw = a.tobytes()
# each row as its difference from the row above: long runs of nought, which deflate packs well
up = np.vstack([a[:1], a[1:] - a[:-1]]).astype(np.uint8)
best = min((zlib.compress(x.tobytes(), 9, ) for x in (a, up)), key=len)
co = zlib.compressobj(9, zlib.DEFLATED, -15, 9)
z = co.compress(up.tobytes()) + co.flush()
open(OUTB, "wb").write(z)
json.dump({"w": W, "h": H, "codes": codes}, open(OUTJ, "w"))
print(len(codes) - 1, "countries;", len(z), "bytes")
names = json.load(open(NAMES, encoding="utf-8"))["names"]
print("codes not in the names:", [c for c in codes[1:] if c not in names])
print("names without a shape:", [c for c in names if c not in codes])
Image.fromarray(a).save(OUTB + ".png")
