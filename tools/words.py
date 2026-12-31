#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Reads Iter's words (src/words/*.txt) and checks them. build.py lays them into the page; run alone, it checks and counts.

    python3 -I tools/words.py            checks every line and prints a count
    python3 -I tools/words.py fr         prints every line in one language beside its English, to be read by a person
    python3 -I tools/words.py --json     prints the whole table, for the tests

A line of the app is a block: its name in square brackets, then its words in the eight languages, one language to a line, in the
family's order. The check stops at anything a reader would notice: a language missing or twice, blanks ({country}, {n}) that differ
from the English, a dash used as punctuation, a sentence that lost its full stop, a stray space, or a sign the page must not carry."""
import glob, os, re, sys, unicodedata

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LANGS = ["en", "fr", "ht", "es", "pt", "it", "nl", "de"]
# Iter is written in British English. English (US) is the same lines in American spelling: whole words only, and only those that Iter
# uses or may come to use. What a person writes, and the text of the licence, keep their own spelling.
AMERICAN = {"centre": "center", "centres": "centers", "centred": "centered", "licence": "license", "licences": "licenses", "colour": "color", "colours": "colors", "coloured": "colored",
            "favourite": "favorite", "favourites": "favorites", "grey": "gray", "honour": "honor", "neighbour": "neighbor", "neighbours": "neighbors", "programme": "program", "programmes": "programs",
            "recognise": "recognize", "recognised": "recognized", "organise": "organize", "organised": "organized", "customise": "customize", "synchronise": "synchronize", "minimise": "minimize",
            "maximise": "maximize", "cancelled": "canceled", "cancelling": "canceling", "travelled": "traveled", "travelling": "traveling", "traveller": "traveler", "travellers": "travelers",
            "catalogue": "catalog", "dialogue": "dialog", "defence": "defense", "metre": "meter", "metres": "meters", "whilst": "while", "learnt": "learned", "judgement": "judgment", "cheque": "check"}


class WordsError(Exception):
    pass


def french(s):
    """In French a colon, a semicolon, a question mark and an exclamation mark have a space before them that must not break."""
    return re.sub(r" ([:;?!»])", "\u00a0\\1", s).replace("« ", "«\u00a0")


def american(s):
    """An English line as the United States spell it."""
    def one(m):
        w = AMERICAN.get(m[0].lower())
        return m[0] if not w else w.upper() if m[0].isupper() else w[0].upper() + w[1:] if m[0][0].isupper() else w
    return re.sub(r"[A-Za-z]+", one, s)


def read(folder=None):
    table, where = {}, {}
    for path in sorted(glob.glob(os.path.join(folder or os.path.join(HERE, "src", "words"), "*.txt"))):
        name, key = os.path.basename(path), None
        for n, line in enumerate(open(path, encoding="utf-8").read().split("\n"), 1):
            at = "%s, line %d" % (name, n)
            if line.startswith("#") or not line.strip():
                key = None if not line.strip() else key
                continue
            m = re.match(r"^\[([A-Za-z0-9.]+)\]$", line)
            if m:
                key = m.group(1)
                if key in table:
                    raise WordsError("%s: [%s] is already in %s" % (at, key, where[key]))
                table[key], where[key] = {}, at
                continue
            m = re.match(r"^([a-z]{2}) (.+)$", line)
            if not key or not m or m.group(1) not in LANGS:
                raise WordsError("%s: not a line of words: %r" % (at, line[:60]))
            if m.group(1) in table[key]:
                raise WordsError("%s: %s is given twice for [%s]" % (at, m.group(1), key))
            s = unicodedata.normalize("NFC", m.group(2))
            table[key][m.group(1)] = french(s) if m.group(1) == "fr" else s
    return table


def check(table):
    bad = []
    for key, row in table.items():
        if list(row) != LANGS:
            bad.append("[%s] must have the eight languages in order; it has %s" % (key, " ".join(row)))
            continue
        blanks = sorted(re.findall(r"\{[a-z]+\}", row["en"]))
        for l, s in row.items():
            say = lambda what: bad.append("[%s] %s: %s: %s" % (key, l, what, s[:90]))
            if sorted(re.findall(r"\{[a-z]+\}", s)) != blanks or s.count("{") != len(blanks):
                say("its blanks differ from the English")
            if re.search("[\u2010-\u2015]|--| - ", s):
                say("a dash")
            if s != s.strip() or "  " in s or re.search("[<>\u0000-\u001f\u200b-\u200f\u2028\u2029\ufeff]", s):
                say("a stray space or sign")
            if l != "fr" and "\u00a0" in s:
                say("a space that does not break, outside French")
            if re.search(r"[.!?…]$", row["en"]) and not re.search(r"[.!?…»]$", s):
                say("its last sign is missing")
            if not re.search(r"[.!?…]$", row["en"]) and re.search(r"[.!]$", s):
                say("a full stop the English does not have")
            if s.count("{") != s.count("}"):
                say("a blank left open")
    return bad


def main():
    table = read()
    bad = check(table)
    if bad:
        print("\n".join(bad))
        sys.exit("%d lines to put right" % len(bad))
    if "--json" in sys.argv:
        import json
        print(json.dumps({k: [r[l] for l in LANGS] for k, r in table.items()}, ensure_ascii=False))
        return
    if len(sys.argv) > 1:
        l = sys.argv[1]
        for k, r in table.items():
            print("%s\n   %s\n   %s" % (k, r["en"], r[l]))
        return
    n = sum(len(s.split()) for r in table.values() for s in r.values())
    print("words: %d lines in %d languages, %d words in all; nothing to put right" % (len(table), len(LANGS), n))
    same = {l: [k for k, r in table.items() if r[l] == r["en"] and not k.startswith("lang.")] for l in LANGS[1:]}
    for l, ks in same.items():
        print("   the same as the English in %s: %s" % (l, ", ".join(ks) or "none"))


if __name__ == "__main__":
    try:
        main()
    except WordsError as e:
        sys.exit(str(e))
