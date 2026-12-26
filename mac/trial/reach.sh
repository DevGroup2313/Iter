#!/bin/bash
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Whether pf holds what a Mac's own network library has open. It changes nothing for good, and is never shipped.
part() { printf '\n================ %s\n' "$*"; }
now() { perl -MTime::HiRes=time -e 'printf "%.3f\n", time'; }
S="$(mktemp -d)"; A=com.apple/000.Iter; cd "$(dirname "$0")" || exit 1
IF=$(route -n get default | awk '/interface/ {print $2}'); GW=$(route -n get default | awk '/gateway/ {print $2}')
swiftc -O -o "$S/reach" reach.swift || exit 1
sed -n '/^cat > "\$S\/rules"/,/^X$/p' look.sh | sed '1d;$d' > "$S/rules"; wc -l "$S/rules"
round() { # NAME, what else is done as the block begins
  part "$1"
  "$S/reach" 22 > "$S/said" 2>&1 &
  sleep 7; echo "--- flows before"; sudo skywalkctl flow -n 2>&1 | head -40; sysctl net.link.generic.system.enable_netagent
  sudo tcpdump -n -i "$IF" -w "$S/wire" "host 1.1.1.1 or host 1.0.0.1 or net 162.159.200.0/24 or (udp port 443) or host cloudflare-quic.com" 2> /dev/null & sleep 1
  now > "$S/a"; sudo pfctl -a $A -f "$S/rules" 2>&1 | grep -v "^$\|ALTQ\|Use of -f\|present in the main\|See /etc"; T=$(sudo pfctl -E 2>&1 | awk '/^Token/ {print $3}'); eval "$2"; now >> "$S/a"
  sleep 3; echo "--- flows while held"; sudo skywalkctl flow -n 2>&1 | head -40; sysctl net.link.generic.system.enable_netagent; sleep 4
  now > "$S/b"; sudo pfctl -a $A -F rules 2>/dev/null; sudo pfctl -X "$T" 2>/dev/null; eval "$3"
  wait %1 2>/dev/null; sudo pkill tcpdump; sleep 1
  A0=$(head -1 "$S/a"); A1=$(tail -1 "$S/a"); B=$(cat "$S/b"); echo "held from $A0 ($A1) to $B"
  awk -v a="$A1" -v b="$B" '{ w = $1 < a ? "before" : $1 < b ? "held" : "after"; if ($3 == "heard") h[$2 "  " w]++ } END { for (k in h) print "heard: " k "  " h[k] }' "$S/said" | sort
  echo "--- said while held"; awk -v a="$A0" -v b="$B" '$1 >= a && $1 <= b + 1' "$S/said" | cut -c1-200 | head -70
  echo "--- on the card while held (from 0.2 s after the rules stood)"; tcpdump -n -tt -r "$S/wire" 2>/dev/null | awk -v a="$A1" -v b="$B" '$1 > a + .2 && $1 < b' > "$S/out"; grep -c . "$S/out"; cut -c1-170 "$S/out" | head -30
  sleep 1
}
round "the rules alone" ":" ":"
round "the rules, and the default route taken away for a moment" 'sudo route -q -n delete default; sleep .2; sudo route -q -n add default "$GW"' ":"
