#!/bin/bash
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Whether a way of holding the internet also holds what a Mac's own network library has open. Apple's library goes past the packet filter:
# its connections run on a fast road of their own. One way a machine, because what a filter changes there lasts until the next restart:
#    reach.sh rules     the packet filter's rules alone
#    reach.sh switch    the fast road switched off as the block begins, then the rules
#    reach.sh forget    the rules; the router's own entry forgotten and the default route away for as long as the block stands
#    reach.sh start     the fast road switched off before anything is open (as at the start of the computer), then the rules
# It changes nothing for good, and is never shipped.
WAY=$1; ROAD=net.link.generic.system.enable_netagent; A=com.apple/000.Iter; S="$(mktemp -d)"; cd "$(dirname "$0")" || exit 1
part() { printf '\n================ %s\n' "$*"; }
now() { perl -MTime::HiRes=time -e 'printf "%.3f\n", time'; }
flows() { sudo skywalkctl flow -n 2>&1 | grep -v "CLOSED *CLOSED" | awk 'NR == 1 || /en0/' | cut -c1-215 | head -${1:-14}; sysctl $ROAD; }
IF=$(route -n get default | awk '/interface/ {print $2}'); GW=$(route -n get default | awk '/gateway/ {print $2}'); ME=$(ipconfig getifaddr "$IF")
sw_vers | tr '\n' ' '; uname -m; echo "$ME on $IF by $GW"; sysctl $ROAD
swiftc -O -o "$S/reach" reach.swift || exit 1
sed -n '/^cat > "\$S\/rules"/,/^X$/p' look.sh | sed '1d;$d' > "$S/rules"
begin() {
  case $WAY in
    rules|start) ;;
    switch) sudo sysctl $ROAD=0;;
    forget) FORGET=1;;
  esac
  sudo pfctl -a $A -f "$S/rules" 2>&1 | grep -v "^$\|ALTQ\|Use of -f\|present in the main\|See /etc"; T=$(sudo pfctl -E 2>&1 | awk '/^Token/ {print $3}')
  [ -z "$FORGET" ] || { sudo arp -d "$GW"; sudo route -q -n delete default; }
}
finish() { sudo pfctl -a $A -F rules 2>/dev/null; sudo pfctl -X "$T" 2>/dev/null; [ -z "$FORGET" ] || sudo route -q -n add default "$GW"; }
round() {
  part "$WAY, $1"
  "$S/reach" 24 > "$S/said" 2>&1 & R=$!
  sleep 7; echo "--- the fast road before"; flows
  sudo tcpdump -n -i "$IF" -w "$S/wire" "ip and src host $ME and not dst net 10.0.0.0/8 and not dst net 172.16.0.0/12 and not dst net 192.168.0.0/16 and not dst net 169.254.0.0/16 and not dst net 224.0.0.0/4 and not dst host 255.255.255.255" 2> /dev/null & sleep 1
  now > "$S/a"; begin; now >> "$S/a"
  sleep 3; echo "--- the fast road while held"; flows 30; netstat -rn -f inet | awk '/^default/'; sleep 5
  now > "$S/b"; finish
  wait $R 2>/dev/null; sudo pkill tcpdump; sleep 1
  A0=$(head -1 "$S/a"); A1=$(tail -1 "$S/a"); B=$(cat "$S/b"); echo "held from $A0 ($A1) to $B"
  awk -v a="$A1" -v b="$B" '{ w = $1 < a ? "1 before" : $1 < b ? "2 held" : "3 after"; if ($3 == "heard") h[$2 "  " w]++ } END { for (k in h) print "heard: " k "  " h[k] }' "$S/said" | sort
  tcpdump -n -tt -r "$S/wire" 2>/dev/null | awk -v a="$A1" -v b="$B" '$1 < b { print ($1 > a + .3 ? "held" : $1 > a ? "just" : "before"), $1 - a, $0 }' > "$S/out"
  echo "sent past the block, from 0.3 s after it stood: $(grep -c ^held "$S/out")"; echo "in its first 0.3 s: $(grep -c ^just "$S/out")"; grep "^held" "$S/out" | cut -c1-190 | head -40
  echo "--- by whom"; grep "^held" "$S/out" | awk '{print $7}' | sort | uniq -c | sort -rn | head -12
}
[ "$WAY" != start ] || sudo sysctl $ROAD=0
round "the first time"
echo "--- once it has let go"; sudo pfctl -a com.apple -s Anchors 2>/dev/null; sudo pfctl -s info 2>/dev/null | head -1; sysctl $ROAD
round "a second time on the same machine"
echo "--- once it has let go"; sudo pfctl -a com.apple -s Anchors 2>/dev/null; sysctl $ROAD
