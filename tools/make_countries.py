#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Writes src/data/countries.json: every country and territory of ISO 3166-1 (and Kosovo) in Iter's eight languages.

    python3 -I tools/make_countries.py <cldr-localenames-full-NN.tgz> [wikidata.json]

Seven languages come from Unicode's CLDR (the npm package cldr-localenames-full, Unicode License v3), read from its archive as it
was fetched; Kreyòl, which CLDR lacks, from src/data/kreyol_countries.txt. Where CLDR has a shorter everyday name, that one is
taken. With the second file (Wikidata's answer for the Kreyòl labels), the differences are listed, for a person to read."""
import json, os, sys, tarfile, unicodedata

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LANGS = ["en", "fr", "ht", "es", "pt", "it", "nl", "de"]
SHORT = ["CC", "HK", "HM", "MM", "MO", "PN", "PS", "SH", "TF"]          # the everyday short name, where CLDR gives one


def kreyol():
    out, unsure = {}, set()
    for line in open(os.path.join(HERE, "src", "data", "kreyol_countries.txt"), encoding="utf-8"):
        line = line.rstrip("\n")
        if not line or line.startswith("#"):
            continue
        code, name = line.split(" ", 1)
        if name.endswith(" ?"):
            name = name[:-2]
            unsure.add(code)
        if len(code) != 2 or code in out or name != name.strip():
            sys.exit("not a line of names: %r" % line)
        out[code] = name
    return out, unsure


def main():
    ht, unsure = kreyol()
    table = {c: [None] * 8 for c in ht}
    with tarfile.open(sys.argv[1]) as t:
        version = json.load(t.extractfile("package/package.json"))["version"]
        for i, l in enumerate(LANGS):
            if l == "ht":
                continue
            terr = json.load(t.extractfile("package/main/%s/territories.json" % l))["main"][l]["localeDisplayNames"]["territories"]
            for c in table:
                n = (terr.get(c + "-alt-short") if c in SHORT else None) or terr[c]
                table[c][i] = unicodedata.normalize("NFC", n)
    for c, n in ht.items():
        table[c][2] = unicodedata.normalize("NFC", n)
    for c, row in table.items():
        assert all(isinstance(x, str) and x and "<" not in x for x in row), (c, row)
    for i, l in enumerate(LANGS):
        names = [r[i] for r in table.values()]
        twice = sorted({n for n in names if names.count(n) > 1})
        assert not twice, (l, twice)
    data = {"cldr": version, "langs": LANGS, "unsure_ht": sorted(unsure), "names": {c: table[c] for c in sorted(table)}}
    with open(os.path.join(HERE, "src", "data", "countries.json"), "w", encoding="utf-8", newline="\n") as f:
        f.write('{\n"cldr": %s,\n"langs": %s,\n"unsure_ht": %s,\n"names": {\n' % tuple(json.dumps(data[k]) for k in ("cldr", "langs", "unsure_ht")))
        f.write(",\n".join('%s: %s' % (json.dumps(c), json.dumps(r, ensure_ascii=False)) for c, r in data["names"].items()))
        f.write("\n}\n}\n")
    print("countries.json: %d names in 8 languages, CLDR %s; %d Kreyòl names marked uncertain" % (len(table), version, len(unsure)))
    if len(sys.argv) > 2:
        plain = lambda s: "".join(ch for ch in unicodedata.normalize("NFD", s.lower()) if ch.isalnum())
        seen = {}
        for b in json.load(open(sys.argv[2], encoding="utf-8"))["results"]["bindings"]:
            seen.setdefault(b["iso"]["value"], set()).update(x for x in (b.get("ht", {}).get("value"), b.get("wp", {}).get("value")) if x)
        same = [c for c in ht if any(plain(ht[c]) == plain(x) for x in seen.get(c, ()))]
        diff = ["%s: %s (Wikidata: %s)" % (c, ht[c], " / ".join(sorted(seen[c]))) for c in sorted(ht) if seen.get(c) and c not in same]
        none = [c for c in sorted(ht) if not seen.get(c)]
        print("same as Wikidata's label: %d; written otherwise: %d; no label there: %d" % (len(same), len(diff), len(none)))
        print("\n".join(diff)); print("no label:", " ".join("%s=%s" % (c, ht[c]) for c in none))


main()
