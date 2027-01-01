#!/usr/bin/env python3
"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
Joins src/ and assets/ into one page that needs nothing from outside:
  app/Iter.html                 what every device's program shows
  preview/Iter_preview.html     the same page, with a tunnel that is only acted (it says so)
It stops if a word is missing in any of the eight languages, if the code reads markup from a string or runs a string as code, or if
an outside address stands in it. The page's own policy names the one script it may run, by its SHA-256.
python3 -I build.py [--date 2026-12-26]"""
import base64, hashlib, json, os, re, sys

ROOT = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(ROOT, "tools"))
import words as W  # noqa: E402

BUILD = "4"
DATE = sys.argv[sys.argv.index("--date") + 1] if "--date" in sys.argv else "2027-01-01"
path = lambda *p: os.path.join(ROOT, *p)
text = lambda *p: open(path(*p), encoding="utf-8").read()
b64 = lambda *p: base64.b64encode(open(path(*p), "rb").read()).decode()
faults = []


def js(x):
    """a value as JavaScript may carry it inside a page"""
    return json.dumps(x, ensure_ascii=False, separators=(",", ":")).replace("<", "\\u003c").replace("\u2028", "\\u2028").replace("\u2029", "\\u2029")


def folder(d, end):
    return "\n".join(text("src", d, f) for f in sorted(os.listdir(path("src", d))) if f.endswith(end))


# ---------- the words ----------
rows = W.read()
faults += W.check(rows) or []
WORDS = {k: [v.get(l, "") for l in W.LANGS] for k, v in rows.items() if not k.startswith("ins.")}   # "ins.": the installers'
AMERICAN = {k: W.american(v[0]) for k, v in WORDS.items() if W.american(v[0]) != v[0]}               # the lines English (US) spells otherwise
code, css = folder("js", ".js"), folder("css", ".css")
used = set(re.findall(r'I\.t\("([a-z0-9.\-]+)"', code)) | set(re.findall(r'"((?:st|key|home|set|when|wifi|co|safe|show|keep|calm|g|guide|terms|theme|disp|about|news|foot|ctl)\.[a-z0-9.]+)"', code))
NEWS = json.loads(text("src", "news.json"))
used |= {k for n in NEWS for k in n["keys"]}
faults += ["the code asks for a word that is not written: " + k for k in sorted(used) if k not in WORDS and not k.endswith(".") and k + ".h" not in WORDS]

# ---------- what the code may not do ----------
for name, pat in {"eval": r"\beval\s*\(", "new Function": r"new\s+Function\b", "innerHTML": r"\binnerHTML\b", "outerHTML": r"\bouterHTML\b", "insertAdjacentHTML": r"\binsertAdjacentHTML\b",
                  "document.write": r"document\.write", "a timer given a string": r"set(?:Timeout|Interval)\s*\(\s*[\"'`]", "a fetch": r"\bfetch\s*\(|XMLHttpRequest|WebSocket|EventSource|sendBeacon"}.items():
    for m in re.finditer(pat, code):
        faults.append("the code uses %s: %s" % (name, code[max(0, m.start() - 40):m.end() + 30].replace("\n", " ")))
for m in re.finditer(r"(?:https?:)?//[a-z0-9.\-]+\.[a-z]{2,}[^\s\"')]*", re.sub(r"(?m)^\s*/\*.*?\*/", "", code + css)):
    if m[0] != "http://www.w3.org/2000/svg":
        faults.append("an outside address: " + m[0])

# ---------- the data ----------
C = json.loads(text("src", "data", "countries.json"))["names"]
SERVERS = json.loads(text("src", "data", "servers.json"))
FLAGS = json.loads(text("src", "data", "flags.json"))
PLACES = json.loads(text("src", "data", "places.json"))
SHAPES = json.loads(text("assets", "globe", "countries.json"))
for c in SERVERS["mullvad"]["codes"]:
    if c not in C or c not in FLAGS["codes"] or c not in PLACES or c not in SHAPES["codes"]:
        faults.append("a country with a server lacks its name, flag, place or shape: " + c)
if any(len(v) != 8 or not all(v) for v in C.values()):
    faults.append("a country's name is missing in one of the languages")
PICS = {n[:-5]: b64("assets", "globe", n) for n in sorted(os.listdir(path("assets", "globe"))) if n.endswith(".webp")}
PICS["flags"] = b64("assets", "flags.webp")

if faults:
    print("\n".join("STOPPED: " + f for f in faults)); sys.exit(1)

css = re.sub(r"@@FONT:([a-z0-9\-]+)@@", lambda m: "data:font/woff2;base64," + b64("assets", "fonts", m[1] + ".woff2"), css)
assert "@@" not in css, re.search(r"@@.{0,40}", css)[0]
css = re.sub(r"/\*.*?\*/", "", css, flags=re.S)
css = re.sub(r"\binset:\s*([^;}\s]+)\s*(?=[;}])", r"top: \1; right: \1; bottom: \1; left: \1", css)      # as an older web view reads it (a tablet's)
assert not re.search(r"\binset:", css), "an inset with more than one value"
FILL = {'"@@WORDS@@"': js(WORDS), '"@@AMERICAN@@"': js(AMERICAN), '"@@COUNTRIES@@"': js(C), '"@@PICTURES@@"': js(PICS), '"@@FLAGS@@"': js(FLAGS), '"@@PLACES@@"': js(PLACES), '"@@SHAPES@@"': js({"w": SHAPES["w"], "h": SHAPES["h"], "codes": SHAPES["codes"]}),
        '"@@SERVERS@@"': js(SERVERS), '"@@IDS@@"': js(b64("assets", "globe", "countries.bin")), '"@@LICENCE@@"': js(text("LICENCE.txt")), '"@@NOTICES@@"': js(text("THIRD_PARTY_NOTICES.txt")), '"@@NEWS@@"': js(NEWS),
        '"/*@@BUILD@@*/"': js(BUILD), '"/*@@DATE@@*/"': js(DATE)}


def page(preview):
    s = code
    for k, v in dict(FILL, **{'"@@PREVIEW@@"': js("1" if preview else "0")}).items():
        assert s.count(k) == 1, (k, s.count(k)); s = s.replace(k, v)
    assert "@@" not in re.sub(r"[A-Za-z0-9+/=]{200,}", "", s), re.search(r"@@.{0,30}", s)[0]
    s = "\n" + s + "\n"
    h = base64.b64encode(hashlib.sha256(s.encode("utf-8")).digest()).decode()
    csp = "default-src 'none'; script-src 'sha256-%s'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'" % h
    return ('<!DOCTYPE html>\n<!-- ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt. -->\n<html lang="en" data-look="day">\n<head>\n<meta charset="utf-8">\n'
            '<meta http-equiv="Content-Security-Policy" content="%s">\n<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">\n<meta name="theme-color" content="#f4f1f9">\n<meta name="referrer" content="no-referrer">\n<title>Iter</title>\n'
            '<style>%s</style>\n</head>\n<body>\n<div id="sky"></div>\n<div id="app"></div>\n<div id="veil"><span class="seal"></span><b>Iter</b></div>\n<script>%s</script>\n</body>\n</html>\n') % (csp, css, s)


os.makedirs(path("app"), exist_ok=True); os.makedirs(path("preview"), exist_ok=True)
for name, p in ((path("app", "Iter.html"), page(False)), (path("preview", "Iter_preview.html"), page(True))):
    b = p.encode("utf-8"); open(name, "wb").write(b)
    print("%-44s %.2f MB  sha256 %s" % (os.path.relpath(name, ROOT), len(b) / 1e6, hashlib.sha256(b).hexdigest()))
open(path("app", "Iter.html.sha256"), "w").write(hashlib.sha256(open(path("app", "Iter.html"), "rb").read()).hexdigest() + "  Iter.html\n")
# what the programs around the page say themselves: the menu by the clock, the notices of the system, the list of services
SAYS = ["st.off", "st.on", "st.opening", "st.closing", "st.lost", "st.lost.p", "key.stop", "key.again", "key.unblock", "err.win", "err.other", "cancel", "co.load"] + sorted(k for k in WORDS if re.match(r"(tray|win|file|menu|mac)\.", k))
json.dump({"langs": W.LANGS, "words": {k: WORDS[k] for k in SAYS}, "countries": C}, open(path("app", "native.json"), "w", encoding="utf-8"), ensure_ascii=False, separators=(",", ":"), sort_keys=True)
print(len(WORDS), "lines of words in 8 languages;", len(C), "countries;", len(SERVERS["mullvad"]["codes"]), "with a server")
