# Iter: working notes

These notes record what Iter is to be, what has been done, and what has been checked, so that any session can carry on. They
are public: they name no person, plan or key beyond what Iter itself needs.

## In progress

Iter 1: the owner chooses one of three emblems and one of three main controls, from previews by Day and by Night (sent on
25 December 2026). Iter 2 and Iter 3 go on meanwhile, with the recommended choices (the Roman arch and the brass toggle) until
the owner chooses.

## What the owner decided (25 December 2026)

1. The name: Iter.
2. The emblem: a raised seal by Day and by Night; previews of three (a Roman arch with a small keyhole in its keystone, a
   compass rose, a globe with one bright meridian) for the owner to choose.
3. The main control: previews of three (a brass toggle switch with a list of countries and their flags, a rotary dial with a
   soft click at each country, a globe that turns to the country chosen) for the owner to choose.
4. Sounds: soft mechanical clicks, silent under Calm.
5. Languages: the eight of Lakay and Ingenium (English, French, Haitian Creole, Spanish, Portuguese as Brazil writes it,
   Italian, Dutch, German).
6. Providers: all three built in, chosen in the app: Mullvad, Proton VPN, and servers of the owner's own (each set up only
   with the owner's word).
7. Countries: the United States, Canada, France, the United Kingdom, Spain and Germany first, then every other country the
   provider has.
8. If the tunnel drops: the internet is blocked until it is back.
9. Printers and other devices at home: reached directly, outside the tunnel.
10. Names of sites (DNS): through the tunnel, by the VPN company's own servers.
11. When it connects: all three, as a setting: only when pressed (the first setting); at every sign in, to the last country;
    when the device joins a Wi-Fi network not marked as the owner's own.
12. What goes through: every app.
13. A small seal in the Mac's menu bar and in Windows' tray, opening its window.
14. Clavis Travel gains a key that opens Iter; after a change, Clavis's Check shows the new country.
15. A small dot in the top bar of Ingenium, Phaistos and Lakay while Iter is on, as a setting that can be turned on and off.
16. The tunnel's key: both, as a setting: sealed in the device's own keychain (the first setting), or loaded again at each
    start.
17. What it keeps: only the last country and when it connected.
18. Apple: the Mac, iPhone and iPad get the full tunnel (a packet tunnel network extension). Apple lets it run only in builds
    signed through the Apple Developer Program, so these builds compile unsigned on GitHub and run once they are signed.
19. Devices: Windows, the Fire tablet, the Mac (Apple silicon and Intel builds), iPhone and iPad.
20. This public repository, with every device's build, released from GitHub as Lakay is.
21. Terms and a privacy notice: short and plain, agreed once.

## Stages

- Iter 1: previews of the emblems and the controls. Sent 25 December 2026; the owner's choice awaited.
- Iter 2: this repository: licence, notes, the page, the shells for each device, a build for each device on GitHub.
- Iter 3: the tunnels: Windows (WireGuard's embeddable service), the Fire tablet (Android's VpnService with WireGuard's
  library), the Mac, iPhone and iPad (packet tunnel with WireGuardKit; they run once signed).
- Iter 4: providers, settings, the Clavis Travel key, the dot in the other apps, terms and privacy, tests, release.

## Checked facts

### WireGuard for Windows (read 25 December 2026)

Read from the module `golang.zx2c4.com/wireguard/windows` version v1.1.1, through the Go module mirror:

- `embeddable-dll-service/README.md`: `tunnel.dll` runs a tunnel as a Windows service named `WireGuardTunnel$<name>`, own
  process, automatic start, depending on `Nsi` and `TcpIp`, with SID type `SERVICE_SID_TYPE_UNRESTRICTED` ("absolutely
  essential"), started as `<program> /service <config file>`. It needs `wireguard.dll` from WireGuard's download server
  (`download.wireguard.com/wireguard-nt/`).
- `embeddable-dll-service/main.go`: exports `WireGuardTunnelService(confFile)` and `WireGuardGenerateKeypair`. MIT licence.
- `embeddable-dll-service/build.bat`: `go build -buildmode c-shared` with cgo and a MinGW compiler, for x86, amd64 and arm64.
- `go.mod`: needs Go 1.25.0 or newer.
- `conf/store.go`: reads configuration files ending in `.conf.dpapi`, sealed with Windows' DPAPI.
- `tunnel/addressconfig.go`: the firewall restricts traffic only when the configuration has one peer whose allowed addresses
  include a /0 route (and the routing table is not turned off).
- `tunnel/firewall/blocker.go`: when it restricts, it permits WireGuard's service, the loopback, the tunnel itself, DHCP and
  neighbour discovery, then blocks everything else. The home network is blocked too. Decisions 8 and 9 together therefore need
  one more permit rule, for the private address ranges, in Iter's own build of `tunnel.dll` (Iter 3).

### Mullvad's countries (read 25 December 2026)

Mullvad's public list of its WireGuard servers (`api.mullvad.net/www/relays/wireguard/`) held 563 servers in 49 countries,
among them the six that come first. It has no server in Haiti. The app will read the list again; it changes.
