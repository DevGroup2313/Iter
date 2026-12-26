#!/usr/bin/env python3
"""ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
Mullvad's public list of servers, as the programs carry it (each reads it again when the person asks).

Run: python3 -I tools/make_relays.py <relays.json from https://api.mullvad.net/www/relays/wireguard/> <YYYY-MM-DD>
Writes src/data/relays.json: the day, and for each working server its country, name, two addresses and public key. The page's own list
of countries (src/data/servers.json) must agree, and this stops if it does not."""
import json, os, re, sys
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
raw, day = json.load(open(sys.argv[1], encoding="utf-8")), sys.argv[2]; assert re.fullmatch(r"\d{4}-\d\d-\d\d", day)
out = [[r["country_code"].upper(), r["hostname"], r["ipv4_addr_in"], r.get("ipv6_addr_in") or "", r["pubkey"]] for r in raw if r["active"] and r["type"] == "wireguard"]
out.sort(); codes = sorted({r[0] for r in out}); page = json.load(open(os.path.join(ROOT, "src", "data", "servers.json"), encoding="utf-8"))["mullvad"]
assert sorted(page["codes"]) == codes and page["date"] == day, "the page's list of countries is not this one"
with open(os.path.join(ROOT, "src", "data", "relays.json"), "w", encoding="utf-8") as f:
    f.write('{"date":"%s","relays":[\n' % day + ",\n".join(json.dumps(r, separators=(",", ":")) for r in out) + "\n]}\n")
print(len(out), "servers in", len(codes), "countries")
