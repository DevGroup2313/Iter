# Iter

Iter opens a private tunnel, a VPN, from a device to a server in the country a person chooses. The sites they visit then see
that country, and the network they are on sees only the tunnel. Iter is the companion of Clavis: Clavis Travel will gain a key
that opens it, and after a change of country, Clavis's Check will show the new one.

Iter is being built. Its page is finished and tested; the programs for each device come next. There is no release yet (26 December 2026).

## Devices

- Windows: a program with its own tunnel service.
- The Mac: Apple silicon and Intel.
- iPhone and iPad.
- The Fire tablet.

## How the tunnel will work

Iter speaks WireGuard, the open tunnel protocol, and takes the standard WireGuard files that VPN companies give. On each device
it will use WireGuard's own tunnel software:

- Windows: WireGuard's embeddable tunnel service (`tunnel.dll`, built here from WireGuard for Windows, MIT licence), with
  WireGuard's signed network driver (`wireguard.dll`, from WireGuard's download server).
- The Fire tablet: the system's VPN service, with WireGuard's tunnel library for Android (Apache licence 2.0).
- The Mac, iPhone and iPad: a packet tunnel (Apple's Network Extension), with WireGuardKit (MIT licence). Apple lets such a
  tunnel run only when the app is signed through the Apple Developer Program, so these builds run once they are signed.

## What it will offer

- Three ways to the servers: Mullvad, Proton VPN, or servers of one's own.
- The countries a person uses most, one press away; then every other country the provider has.
- If the tunnel drops, the internet is blocked until it is back.
- Printers and other devices at home are reached directly, outside the tunnel.
- Names of sites are looked up through the tunnel, by the VPN company's own servers.
- Every app goes through the tunnel.
- It connects only when pressed, at every sign in, or on joining a Wi-Fi network not marked as one's own, as chosen.
- The tunnel's key is sealed in the device's own keychain, or loaded again at each start, as chosen.
- It keeps no history: only the last country and when it connected.
- A small seal in the Mac's menu bar and in Windows' tray opens its window.
- Soft mechanical clicks, silent under Calm.
- Eight languages: English, French, Haitian Creole, Spanish, Portuguese, Italian, Dutch and German.

## Licence

Iter belongs to its owner alone: see `LICENCE.txt`. The work of others that Iter's programs and apps carry is listed, with each
licence, in `THIRD_PARTY_NOTICES.txt`.
