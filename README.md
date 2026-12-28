# Iter

Iter opens a private tunnel, a VPN, from a device to a server in the country a person chooses. The sites they visit then see
that country, and the network they are on sees only the tunnel. Iter is the companion of Clavis: Clavis Travel will gain a key
that opens it, and after a change of country, Clavis's Check will show the new one.

## Download

The files are on the [Releases page](https://github.com/DevGroup2313/Iter/releases/latest), under "Iter (latest build)", with
their notes and SHA-256 sums.

- **Windows 10 and 11:** [Iter-Windows-Setup.exe](https://github.com/DevGroup2313/Iter/releases/latest/download/Iter-Windows-Setup.exe).
  Double-click it; Windows asks once for an administrator's yes. If Windows shows "Windows protected your PC": More info, Run anyway.
- **The Fire tablet (Fire OS 7 and 8):** [Iter-Android-Fire.apk](https://github.com/DevGroup2313/Iter/releases/latest/download/Iter-Android-Fire.apk).
  Download it on the tablet (or copy it into its Download folder), open Files, tap it, then Install. The first time, allow apps
  from unknown sources; the first time it connects, the tablet asks whether Iter may set up a VPN.
- **The Mac, Apple silicon and Intel (macOS 12 and later):** [Iter-Mac.pkg](https://github.com/DevGroup2313/Iter/releases/latest/download/Iter-Mac.pkg).
  Double-click it. The first time, macOS says it cannot check it: open System Settings, Privacy & Security, scroll down, click Open
  Anyway, then Open. The installer asks for your Mac's password once, because the part that owns the tunnel runs as the Mac's
  administrator. To take it off: `sudo sh "/Library/Application Support/Iter/uninstall.sh"`. A limit: connections macOS had
  already opened before Iter connects (Apple's own iCloud ones) can go on sending a few encrypted packets outside the tunnel until
  they close; every connection opened after goes through the tunnel (`mac/README.md`).
- **iPhone and iPad:** not built yet. Apple runs their tunnel only in an app signed through the Apple Developer Program.

## Devices

- Windows 10 and 11: a program with its own tunnel service (`windows/README.md`).
- The Fire tablet: an app with its own tunnel library (`fire/README.md`).
- The Mac: Apple silicon and Intel.
- iPhone and iPad.

## How the tunnel works

Iter speaks WireGuard, the open tunnel protocol, and takes the standard WireGuard files that VPN companies give. What decides, keeps the
files and speaks with the page is one and the same on every device (`core`). The tunnel itself is WireGuard's own software:

- Windows: Iter's own service, built from the packages of WireGuard for Windows (MIT licence), with WireGuard's signed network driver
  (`wireguard.dll`, from WireGuard's download server, checked by its SHA-256).
- The Fire tablet: the system's VPN service, with Iter's own library around wireguard-go, WireGuard's tunnel in the Go language (MIT
  licence).
- The Mac: Iter's own helper, which the Mac runs as its administrator once the installer has had your password, around wireguard-go
  (MIT licence) on a tunnel card of its own (`mac/README.md`). The owner chose this way on 28 December 2026 ("Build with Mac
  password"), so that the Mac needs no signing through the Apple Developer Program.
- iPhone and iPad: a packet tunnel (Apple's Network Extension), with WireGuardKit (MIT licence). Apple lets such a tunnel run only
  when the app is signed through the Apple Developer Program, so these builds run once they are signed.

## What it offers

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

## Its own Author Studio (from build 3)

The owner's words (27 December 2026): "I want each app to have their own independant Author Studio that just works and behaves in the same
manner as the one from the Author Studio", and "I want my apps to not have any dependencies on any other apps, not even the ones that I
make." Of its preview, by Day and by Night and in French: "Build Iter studio". Iter had no studio before; this one is its own.

- **Its key** is the round key with the pen at the end of the top bar. The studio opens beside the screen, under the top bar.
- **The page.** Point at a part of the top bar or of the screen and it lifts; press it, and a bar beside it rewrites it, copies, cuts or
  pastes it, deletes it, moves it, adds your own words after it, or changes its look (its size, weight and alignment, and its colour in
  Iter's ink, gold, lapis blue or soft ink). A key pressed is chosen, and does not do its own work.
- **Every language.** The studio speaks Iter's eight languages (`src/words/9-author.txt`). It knows a part by its English words, read
  through Iter's own words (`I.keys`), so a change holds in every language; a rewriting is shown in the language it was written in, and
  Iter's own words stand in the others.
- **Changes** lists every change with its time, each one taken back with one press; **Versions** keeps the studio as it stands, to come
  back to it (the last twelve).
- **What it never changes.** The countries, their flags, the globe, the counts, the search and the tunnel's state, and every field.
- **Data, never code.** A short list kept on this device (`iter_author_v1`), checked field by field, laid on the top bar and the screen
  as Iter draws them. No markup is ever read from a string, and the page's rules are as strict as before.
- **Its look.** Iter's own colours, by day and by night. Its keys lie flat at rest, rise under the pointer and sink when pressed; it makes
  no sound.
- **Its files.** `src/js/24-author.js`, `src/css/50-author.css` and `src/words/9-author.txt`; its test is `tests/t_studio.js`.

## Licence

Iter belongs to its owner alone: see `LICENCE.txt`. The work of others that Iter's programs and apps carry is listed, with each
licence, in `THIRD_PARTY_NOTICES.txt`.
