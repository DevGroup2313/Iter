#!/bin/bash
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Asks a Mac how it does the things Iter's tunnel program will need. It changes nothing for good, and is never shipped.
part() { printf '\n================ %s\n' "$*"; }
S="$(mktemp -d)"
part the machine
sw_vers; uname -a; id; sysctl -n hw.ncpu hw.memsize; xcodebuild -version; swiftc --version; which pkgbuild productbuild codesign lipo tcpdump; ls ~/hostedtoolcache/go 2>/dev/null; go version
part network
netstat -rn; ifconfig -a | head -120
part scutil
scutil --nwi; scutil --dns | head -60
scutil <<'X'
list
show State:/Network/Global/IPv4
show State:/Network/Global/IPv6
show State:/Network/Global/DNS
show Setup:/Network/Global/IPv4
X
for k in $(echo "list" | scutil | sed -n 's/.*= \(S[a-z]*:\/Network\/\(Service\|Interface\)\/.*\)$/\1/p' | head -60); do echo "--- $k"; echo "show $k" | scutil; done
part "scutil: an empty word, and a made-up service"
sudo scutil <<'X'
d.init
d.add ServerAddresses * 203.0.113.5 203.0.113.6
d.add SupplementalMatchDomains * ""
set State:/Network/Service/app.iter.look/DNS
show State:/Network/Service/app.iter.look/DNS
X
scutil --dns | head -30
echo "remove State:/Network/Service/app.iter.look/DNS" | sudo scutil
part pf
cat /etc/pf.conf; ls -la /etc/pf.anchors /dev/pf; sudo pfctl -s info 2>&1 | head -12; sudo pfctl -s rules; sudo pfctl -s Anchors; sudo pfctl -v -s Anchors; launchctl print system/com.apple.pfctl 2>&1 | head -20
GW=$(route -n get default | awk '/gateway/ {print $2}'); IF=$(route -n get default | awk '/interface/ {print $2}'); echo "gateway $GW on $IF"
cat > "$S/rules" <<X
pass quick on lo0 all no state
pass out quick proto udp from any to 8.8.8.8 port = 53 user = 0 no state
pass in quick proto udp from 8.8.8.8 port = 53 to any no state
block return out quick proto { tcp, udp } from any to any port { 53, 853 }
pass quick inet proto udp from any port { 67, 68 } to any port { 67, 68 } no state
pass quick inet6 proto udp from any port { 546, 547 } to any port { 546, 547 } no state
pass quick inet6 proto ipv6-icmp all icmp6-type { 133, 134, 135, 136, 137 } no state allow-opts
pass out quick from any to { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255, fe80::/10, fc00::/7, ff00::/8 } no state allow-opts
pass in quick from { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255, fe80::/10, fc00::/7, ff00::/8 } to any no state allow-opts
block return out quick all
block drop in quick all
X
echo "--- read only:"; sudo pfctl -nvf "$S/rules"; echo "=> $?"
echo "--- in the anchor, with the internet held for some seconds:"
sudo tcpdump -n -i "$IF" -w "$S/wire.pcap" "not net 10.0.0.0/8 and not net 192.168.0.0/16 and not net 172.16.0.0/12 or port 53" 2>/dev/null & sleep 1.5
(
  sudo pfctl -a com.apple/000.Iter -f "$S/rules"; echo "=> loaded $?"; sudo pfctl -E; echo "=> on $?"; date +%s.%N; perl -MTime::HiRes=time -e 'printf "held at %.3f\n", time'
  sudo pfctl -s info | head -4; sudo pfctl -a com.apple/000.Iter -s rules; sudo pfctl -s Anchors; sudo pfctl -a com.apple -s Anchors
  for i in 1 2 3; do perl -MTime::HiRes=time -e '$a=time; $r=`curl -s -o /dev/null -m 5 -w "%{http_code} %{errormsg}" https://1.1.1.1/`; printf "a call from a person: %s after %.3f s\n", $r, time-$a'; done
  perl -MTime::HiRes=time -e '$a=time; $r=`dig +time=2 +tries=1 +short \@8.8.8.8 apple.com 2>&1`; printf "a name asked by a person: %s after %.3f s\n", $r, time-$a'
  perl -MTime::HiRes=time -e '$a=time; $r=`sudo dig +time=2 +tries=1 +short \@8.8.8.8 apple.com 2>&1`; printf "a name asked by root: %s after %.3f s\n", $r, time-$a'
  perl -MTime::HiRes=time -e '$a=time; $r=`dig +time=2 +tries=1 +short apple.com 2>&1`; printf "a name asked of the network: %s after %.3f s\n", $r, time-$a'
  ping -c 1 -t 2 "$GW"; ping -c 1 -t 2 1.1.1.1; ping6 -c 1 2606:4700:4700::1111
  sudo pfctl -a com.apple/000.Iter -vs rules; perl -MTime::HiRes=time -e 'printf "let go at %.3f\n", time'
  sudo pfctl -a com.apple/000.Iter -F rules; echo "=> $?"
) > "$S/held.txt" 2>&1
T=$(awk '/^Token/ {print $3}' "$S/held.txt"); sudo pfctl -X "$T"; echo "=> $? for the token $T"; sudo pfctl -s info | head -2; sudo pkill tcpdump; sleep 1
cat "$S/held.txt"; echo "--- on the card meanwhile:"; tcpdump -n -tt -r "$S/wire.pcap" 2>/dev/null | head -80
part "the System keychain, without a word on a command line"
sudo security list-keychains; sudo security -i <<'X'
add-generic-password -a iter -s "Iter look" -D "sealing key" -w 00112233445566778899aabbccddeeff /Library/Keychains/System.keychain
X
echo "=> $?"; sudo security find-generic-password -a iter -s "Iter look" -w /Library/Keychains/System.keychain; echo "=> $?"; security find-generic-password -a iter -s "Iter look" -w /Library/Keychains/System.keychain; echo "=> a person: $?"
sudo security delete-generic-password -a iter -s "Iter look" /Library/Keychains/System.keychain > /dev/null; echo "=> $?"
part "a pair of made-up cards, and other things"
sudo ifconfig feth7 create; sudo ifconfig feth8 create; sudo ifconfig feth7 peer feth8; ifconfig feth7; sudo ifconfig feth7 destroy; sudo ifconfig feth8 destroy
ls /Library/LaunchDaemons /Library/LaunchAgents /Library/PrivilegedHelperTools 2>/dev/null; man pf.conf 2>/dev/null | col -b | grep -n -i -A12 "allow-opts\|no state\|flags any\|^ *user <" | head -90
