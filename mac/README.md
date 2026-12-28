ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

# Iter for the Mac

One installer, Iter-Mac.pkg, for Macs with Apple silicon and Intel, macOS 12 and later. It needs no signing through the Apple
Developer Program: the owner's choice of 28 December 2026 ("Build with Mac password").

## What it puts on the Mac

- **The window**, /Applications/Iter.app: the page of every device, in the Mac's own web view, and Iter's seal in the menu bar,
  drawn for Day and for Night (`app/main.swift`).
- **The helper**, /Library/PrivilegedHelperTools/app.iter.tunnel, which the Mac starts as its administrator
  (/Library/LaunchDaemons/app.iter.tunnel.plist). It holds the tunnel: the shared core (`../core`) and wireguard-go on a tunnel card
  of its own (`cmd/iterd`, `internal/machine`). The window speaks with it through a socket that answers the administrator and the
  window alone (`internal/sock`).
- **Iter's folder**, /Library/Application Support/Iter, the administrator's alone: the sealed files of the servers, and the key that
  seals them (`internal/seal`), with uninstall.sh.

The installer asks for the Mac's password once, to put the helper in place.

## How it holds the Mac

While Iter holds the Mac, two things keep everything inside the tunnel (`internal/block`):

1. the packet filter's rules, in an anchor of Iter's own: the tunnel card, the tunnel's servers, the home network and the Mac's own
   address service pass; everything else is blocked, names asked of other servers included;
2. the road to the router is taken away: the Mac's default routes and the router's entry among its neighbours, given back when Iter
   lets go.

Names are asked of Iter's own resolver, which the Mac asks first for every name. If the helper fails, the Mac starts it again and the
block stands throughout; if it is asked to stop, it gives the Mac back, as Windows' service does.

**A limit, measured, and told of.** When Iter takes hold, connections macOS had already opened (Apple's own iCloud ones, which
have a quicker way out than the packet filter and the routes can stop) can go on sending a few encrypted packets outside the tunnel
until they close. In the trials of 28 December most stopped within the first second; in some, one or two of Apple's connections sent
a packet now and then for the first 25 seconds. Neither taking away the Mac's cached roads nor taking its card down and up stopped them,
and the second left a Mac without its road back. Only Apple's own packet tunnel, which needs the Apple Developer Program's signing,
could stop them. The owner's word (28 December 2026), told of this: "Publish with the limit". Every connection opened after Iter takes
hold goes through the tunnel; the trial fails on any packet that would open one outside it (a SYN, a QUIC handshake, a name asked, a
greeting), and lists the others as this limit.

## The trial (`cmd/trial`, `.github/workflows/mac.yml`)

On GitHub's Macs (macOS 15 with Apple silicon and with Intel, and macOS 26), the installer is put in as a person would, a made-up
server stands in for a VPN company (`../core/world`), and a watch is kept on the Mac's own network card all the while. The trial
loads three servers' files, connects, asks names and greets the internet through the tunnel, moves to another country, lets the
server fall silent, ends the helper as a failure would, and turns Iter off; it then checks that the Mac has its routes, its resolver
and its internet back, and that the key cannot be read without the administrator's rights. A build is published only once every
check is right.

## To take it off

    sudo sh "/Library/Application Support/Iter/uninstall.sh"
