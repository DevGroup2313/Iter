# Iter: working notes

These notes record what Iter is to be, what has been done, and what has been checked, so that any session can carry on. They
are public: they name no person, plan or key beyond what Iter itself needs.

## In progress

Iter 1.0 build 4 (1 January 2027), on Windows, the Mac and the Fire tablet: the three programs are out, each tried first on GitHub's own
machines with a real tunnel to a made-up server (`windows/README.md`, `mac/README.md`, `fire/README.md`). `EDITIONS.md` says which build
each device has. Clavis Travel's key to Iter is out in Clavis 224 (1 January 2027). Next: iPhone and iPad, compiled unsigned until the
owner has Apple's paid membership; then the optional dot in the owner's other apps.

A commit whose message holds `[trial]` does everything but publish: every change without a new build number carries it. `windows.yml`,
`mac.yml` and `fire.yml` each start when the page, the core, the licences or `release/publish.py` change; each also when its own folder does.

## What the owner decided (25 December 2026)

1. The name: Iter.
2. The emblem and the main control: a globe of gold lands and deep blue seas, the same deep blue by Day and by Night, that
   opens on a green and hidden world with its waterfall, its trees and its lit windows (approved on 26 December 2026). No
   medallion, no stand, and no water falling outside the globe.
3. The two other controls, in Settings under "Main control": the switch with the list of countries, and the dial. In both the
   globe itself is the moving part.
4. Sounds: soft mechanical clicks, silent under Calm.
5. Languages: the eight of Lakay and Ingenium (English, French, Haitian Creole, Spanish, Portuguese as Brazil writes it,
   Italian, Dutch, German), and English in its UK and US spellings (28 December 2026).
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
18. Apple: the Mac, iPhone and iPad get the full tunnel. The Mac has it without Apple's signing, through a helper that the Mac runs as its
    administrator (28 December 2026: "Build with Mac password"). On iPhone and iPad only Apple's packet tunnel can be one, and Apple lets it
    run only in builds signed through the Apple Developer Program, so these builds compile unsigned on GitHub and run once they are signed.
19. Devices: Windows, the Fire tablet, the Mac (Apple silicon and Intel builds), iPhone and iPad.
20. This public repository, with every device's build, released from GitHub as Lakay is.
21. Terms and a privacy notice: short and plain, agreed once.

## Stages

- Iter 1: previews of the emblem and the controls. Done: chosen and approved on 26 December 2026.
- Iter 2: this repository: licence, notes, the page. Done.
- Iter 3: each device's program with its tunnel, and its build on GitHub: Windows (Iter's own service, from the packages of WireGuard for
  Windows; released), the Fire tablet (Android's VpnService with Iter's own library around wireguard-go; released), the Mac (Iter's own
  helper around wireguard-go; released), iPhone and iPad (packet tunnel; they run once signed).
- Iter 4: providers, settings, the Clavis Travel key, the dot in the other apps, terms and privacy, tests, release.

## The page

`python3 -I build.py` joins `src/` and `assets/` into `app/Iter.html` and `preview/Iter_preview.html` (neither is kept in the
repository: the same sources always give the same page). It stops when a word is missing in any of the eight languages, when the code
reads markup from a string or runs a string as code, and when an outside address stands in it. The page's policy allows one script,
named by its SHA-256, and no connection at all.

- `src/js`: `00-core` (drawing, what is kept, who tells whom), `01-words`, `02-look` (Day, Night, Auto), `03-sound`, `03-sky`,
  `04-motion` (the lift, springs, one clock), `05-globe` (the shader), `06-data`, `07-tunnel` (docs/HOST.md), `08-earth` (the live
  globe under the hand), `09-tips`, `10-stage`, `12-switch`, `13-dial`, `20-lang`, `21-sheet`, `22-settings`, `23-texts`, `90-start`.
- `src/words`: every line of the app in eight languages, one block a line. `tools/words.py` checks them, and makes the American spelling
  from the British one. No lawyer has read the terms.
- `src/data`: names of countries (CLDR; the Kreyol names were written for Iter), where each lies, the flags' order, and the countries
  Mullvad serves, with the day its list was read.
- `assets/globe`: heights of the coasts and mountains, the borders, two balls of light for the gold and the sea by Day and by Night, the
  hidden world by Day and by Night with its depth and its water, the seals, and the numbers of the countries.

The globe is whole while Iter is off, so that a country can be chosen on it. When the tunnel opens, the globe opens on the hidden world;
when a hand turns it, it closes, comes back and opens again. After half a minute without a touch the water slows to rest and nothing
more is drawn. Under Calm it only changes. Where there is no WebGL 2, a picture stands in its place.

## Tests

`tests/run.sh` (Playwright, three at a time): the built file, every page in every language on a computer and a phone (nothing left in
English, nothing cut), the messages of each device, the door, the keyboard, the three controls, what is kept, the page opened as a file, the
sizes of windows and tablets it must fit, the globe under a hand, its opening, its rest, Calm, and the picture that stands in for it. All
passed on 26 December 2026. The page was also tried by hand in the Chromium of 2018 and of 2020, as older tablets have it.

Beside it: `go test -race ./...` in `core`, `windows` (on Windows) and `fire`; `windows/trial` and `windows/cmd/trial` on GitHub's Windows
machine; `fire/trial` on GitHub's made-up tablets.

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
  one more permit rule, for the private address ranges: Iter has its own copy of these files (`windows/internal/firewall`).
- Iter does not use `tunnel.dll`: it is a C library that needs cgo and keeps the file on the disk. Iter's service calls the same
  packages itself.

### Mullvad's countries (read 25 December 2026)

Mullvad's public list of its WireGuard servers (`api.mullvad.net/www/relays/wireguard/`) held 563 servers in 49 countries,
among them the six that come first. It has no server in Haiti. The app will read the list again; it changes.
