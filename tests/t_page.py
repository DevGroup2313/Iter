#!/usr/bin/env python3
"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
The built page itself, read as a file: its policy, its one script, no outside address, no code read from a string, and colours that
can be read by Day and by Night."""
import base64, hashlib, json, os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
bad, n = [], 0


def ok(v, what):
    global n
    n += 1
    if not v:
        bad.append(what)


for f in ("app/Iter.html", "preview/Iter_preview.html"):
    s = open(os.path.join(ROOT, f), encoding="utf-8").read()
    js = re.findall(r"<script>(.*?)</script>", s, re.S); csp = re.search(r'Content-Security-Policy" content="([^"]+)"', s)[1]
    ok(len(js) == 1 and s.count("<script") == 1, f + ": one script")
    ok("'sha256-%s'" % base64.b64encode(hashlib.sha256(js[0].encode()).digest()).decode() in csp, f + ": the policy names the script by its hash")
    ok("default-src 'none'" in csp and "connect-src 'none'" in csp and "unsafe-eval" not in csp and "script-src 'sha256-" in csp and "'unsafe-inline'" not in csp.split("script-src")[1].split(";")[0], f + ": the policy is strict")
    ok(not re.search(r"@@", re.sub(r"[A-Za-z0-9+/=]{200,}", "", s)), f + ": nothing left to fill in")
    ok(not re.search(r'\b(?:src|href|action)\s*=\s*["\'](?!data:)', re.sub(r"<script>.*?</script>", "", s, flags=re.S)), f + ": no file or address asked for")
    ok(('I.PREVIEW = "1"' in js[0]) == ("preview" in f), f + ": only the preview acts its tunnel")
    ok(len(s) < 3.6e6, f + ": under 3.6 MB")
sha = open(os.path.join(ROOT, "app", "Iter.html.sha256")).read().split()[0]
ok(sha == hashlib.sha256(open(os.path.join(ROOT, "app", "Iter.html"), "rb").read()).hexdigest(), "the hash beside the page is its own")


def lum(h):
    c = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]; c = [x / 12.92 if x <= .03928 else ((x + .055) / 1.055) ** 2.4 for x in c]
    return .2126 * c[0] + .7152 * c[1] + .0722 * c[2]


def ratio(a, b):
    a, b = sorted((lum(a), lum(b)), reverse=True); return (a + .05) / (b + .05)


css = open(os.path.join(ROOT, "src", "css", "00-base.css"), encoding="utf-8").read()
for look, block in (("Day", re.search(r':root, :root\[data-look="day"\] \{(.*?)\n\}', css, re.S)[1]), ("Night", re.search(r':root\[data-look="night"\] \{(.*?)\n\}', css, re.S)[1])):
    v = dict(re.findall(r"--([a-zA-Z0-9]+): (#[0-9a-f]{6})", block))
    for ink, on, least in (("ink", "A", 7), ("ink", "B", 7), ("ink", "ground", 7), ("ink2", "A", 4.5), ("ink2", "B", 4.5), ("ink2", "ground", 4.5), ("ink2", "well", 4.5), ("ink2", "well2", 4.5), ("alert", "ground", 4.5), ("alert", "B", 4.5), ("lap", "A", 3), ("lap", "B", 3)):
        r = ratio(v[ink], v[on]); ok(r >= least, "%s: %s on %s is %.2f, less than %.1f" % (look, ink, on, r, least))
    for on in ("lapA", "lapB"):
        r = ratio("#fdf8ea", v[on]); ok(r >= 4.5, "%s: the main key's words on %s are %.2f" % (look, on, r))
# titles are set in ordinary letters: the capitals are for the name Iter alone
rules = "".join(re.sub(r"/\*.*?\*/", "", open(os.path.join(ROOT, "src", "css", f), encoding="utf-8").read(), flags=re.S) for f in sorted(os.listdir(os.path.join(ROOT, "src", "css"))))
caps = sorted(m[1].strip() for m in re.finditer(r"([^{};]+)\{[^{}]*var\(--caps\)[^{}]*\}", rules))
ok(caps == ["#veil b", ".cap", ".mark b"], "only the name Iter is set in capitals, not " + ", ".join(caps))
ok(not re.search(r"text-transform:\s*uppercase|small-caps", rules), "nothing is turned into capitals")
print("\n".join("  WRONG: " + b for b in bad)) if bad else None
print(("FAILED" if bad else "passed") + " the page as a file: %d right, %d wrong" % (n - len(bad), len(bad)))
sys.exit(1 if bad else 0)
