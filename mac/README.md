ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

# Iter for the Mac

One installer, Iter-Mac.pkg, for Macs with Apple silicon and Intel, macOS 12 and later. It needs no signing through the Apple
Developer Program: the owner's choice of 28 December 2026 ("Build with Mac password").

## What it puts on the Mac

- **The window**, /Applications/Iter.app: the page of every device, in the Mac's own web view, in the page's colours by Day and by
  Night, and Iter's seal in the menu bar (`app/main.swift`). A Mac tells the name of a Wi-Fi network only to a program that its person has
  allowed to know where the Mac is, so the window asks for that when the key for it is pressed in Settings, and tells the helper the name.
- **The helper**, /Library/PrivilegedHelperTools/app.iter.tunnel, which the Mac starts as its administrator
  (/Library/LaunchDaemons/app.iter.tunnel.plist). It holds the tunnel: the shared core (`../core`) and wireguard-go on a tunnel card
  of its own (`cmd/iterd`, `internal/machine`). The window speaks with it through a socket that answers the administrator and the
  window alone (`internal/sock`).
- **The word that opens Iter when a person signs in**, /Library/LaunchAgents/app.iter.window.plist. Iter goes on only if that was chosen in
  Settings.
- **Iter's folder**, /Library/Application Support/Iter, the administrator's alone: the sealed files of the servers, and the key that
  seals them (`internal/seal`), with uninstall.sh.

The installer asks for the Mac's password once, to put the helper in place. It speaks the eight languages.

## How it holds the Mac

From the moment a tunnel begins to open until Iter is turned off, one and the same card of Iter's stands on the Mac, whatever country the
tunnel leads to, and while there is none (`../core/internal/front`). Four things keep everything inside it (`internal/hold`):

1. **The packet filter's rules**, in a place of Iter's own among the Mac's: Iter's card, the tunnel's own sealed packets, the home network
   and what keeps the Mac on that network pass; everything else is blocked, names asked of other servers included.
2. **Iter's ways** (`internal/road`), two halves of the internet that lead into the card, and so come before the Mac's ordinary way.
3. **Apple's fast road is switched off** for as long as Iter is on. Apple's own network library, and with it Safari and iCloud, has a road to
   the network card that goes past the packet filter; while it is off, those connections take the ordinary road, and go through the tunnel.
4. **The Mac's ordinary ways lead nowhere**, for as long as a connection that was opened on the fast road before is still alive. Such a
   connection has no other judge: it remembers the number of the router's own card, and goes on by it even when its way is taken away. So the
   Mac is told to forget that number, which makes every one of these connections forget it too, and in the same moment its way is led to a
   machine that is not there and has no number: what such a connection sends next is thrown away, however long it was silent. Only what the
   Mac had learnt by itself is forgotten; a router that someone wrote down by hand is written down again as it was. When none of these
   connections is left, the Mac has its ordinary ways again, and the first three go on holding it. The tunnel's server has a way of its own
   meanwhile.

Names are asked of Iter's own resolver, which the Mac asks first for every name (`internal/names`). The sealed packets are tied to the card
they leave by (`internal/pair`), so they never go into the tunnel itself, and they follow the Mac to another network. Programs that were
connected before are told at once that their old connection is over.

What would outlive the helper is written down before it is changed. If the helper fails, the Mac starts it again and the block stands
throughout; if a newer Iter is installed over it, the internet stays held in between; if it is asked to stop, it gives the Mac back, as
Windows' service does.

**What it does not hold.** The home network, by the owner's choice. A way to a part of the internet by another router on the same
network, which some offices hand out, is not turned, so a connection that was on the fast road by such a way before Iter is not stopped; an
ordinary program's is, by the packet filter.

**What the trial found, 1 January 2027.** Iter held the three Macs for 592 seconds in all, in five stretches on each, with up to 78
connections on the fast road when it took hold. Not one packet left beside the tunnel, neither by the real card nor by the made-up
network with IPv6. From the press of the key to the block it took 104 to 215 thousandths of a second, in which 0 to 3 packets still
left; where Iter connects as the person signs in, the block stood 1.6 to 1.8 seconds after Iter was started. Build 3 had let 3 to 17
packets out in the first second, and up to 2 later.

## The trial (`cmd/trial`, `.github/workflows/mac.yml`)

On GitHub's Macs (macOS 15 with Apple silicon and with Intel, and macOS 26), the installer is put in as a person would. Made-up servers stand
in for a VPN company (`../core/world`). Two watches count every packet that leaves the Mac, one on its real card and one on a made-up network
with IPv6, which GitHub's Macs do not have; from the moment the internet is held, one packet beside the tunnel is a fault. All the
while, a program speaks as Safari does, over connections it had open before Iter, some of them silent for twenty seconds at a time
(`trial/reach.swift`), and others try to get out by the names of the cards.

The trial loads the servers' files, connects, asks names and greets the internet through the tunnel, moves to another country, lets the server
fall silent, asks for servers beyond each router that never answer, ends the helper as a failure would, installs Iter over itself while
it is on, opens it as the Mac does when a person signs in, and turns Iter off; it then checks that the Mac has its ways, its resolver and its internet back as they were,
that the key cannot be read without the administrator's rights, and that nothing is left once Iter is taken off. A build is published only
once every check is right on every one of these Macs.

## To take it off

Put Iter in the Trash: a minute later its other parts take themselves off the Mac. Or, by hand:

    sudo sh "/Library/Application Support/Iter/uninstall.sh"
