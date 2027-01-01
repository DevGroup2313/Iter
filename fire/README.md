# Iter for the Fire tablet

One app for the Fire tablet and other Android tablets and phones, from Android 7 (a Fire tablet of 2017 or later runs it once its system is
Fire OS 6 or newer). Two halves in one file:

- **Java** (`src`): what only Android can do. `Front` is the window, Android's web view with Iter's page; `Tunnel` is the VPN service as
  Android knows it; `Hub` lays Iter's network, shows the seal at the top of the screen, watches the networks and keeps the key;
  `Woken` is what Android calls when the tablet is switched on, a network arrives or the app is updated; `Hand` is a second, very small
  process, which only holds that network too.
- **Go** (`internal/tablet`, `cmd/lib`), a library for each kind of processor: what decides, and the tunnel itself, wireguard-go. What every
  device shares (reading the files, the decisions, the page's messages, what is kept) is in `../core`.

The halves speak in short messages, `Core.give` and `Core.take`. The page speaks the messages of `docs/HOST.md`. It is answered from inside the
app, at an address of its own (`https://iter.localhost/`); every other address is refused, so the page itself can reach nothing.

## The block

From the moment a tunnel begins to open until Iter is turned off, one and the same network of Iter's own stands on the tablet. Whatever goes into
it goes either through the tunnel or nowhere.

It is the same one whatever country the tunnel leads to, and while there is none. Android 11 was seen to let a few packets of other apps out
beside a VPN, for about ten thousandths of a second, whenever an app lays a new network in the place of the old. So Android is told of one address
and of name servers of Iter's own choosing, once, and Iter itself changes them into what each server knows, and back (`../core/internal/front`).
After a move it also tells the apps that the connections they had made from the former country have ended, so that they make new ones at once and
no site sees one connection from two countries.

A network stands for as long as any process holds it. So `Hand` holds it too: if Android ends the app, or it fails, nothing gets out until it has
been started again and has taken the network back.

- Everything goes into it but the addresses of a home network (10/8, 172.16/12, 192.168/16, 169.254/16, multicast, and their IPv6 kin). An
  older Android cannot be told of a hole, so the rest is given to it in pieces (`internal/tablet/routes.go`).
- Names are looked up by the tunnel's own name server, even if its address is one of a home network. While no tunnel is open, nobody answers.
- If the tunnel has no IPv6, the apps are told so at once, and use IPv4.
- The tunnel's own sealed packets go out beside it (`VpnService.protect`), and so do Iter's own question for the address of a server known by
  name, and its reading of Mullvad's list, when asked for.

What Android decides and no VPN app can change, unless a person switches on Android's own lock, **Block connections without VPN**
(Settings, Network, VPN, the wheel beside Iter; Fire OS does not show it on every tablet):

- If a new version of Iter is installed, or both of its processes are ended at once, the block goes with them until Iter has begun again and
  taken up what was open. After an update Android itself starts it, mostly within a second or two. But Android only queues its order to end the
  old version, and on a busy tablet the order may come so late that it ends the new one too, and then nothing starts it. So Iter has Android
  look in on it: every five seconds in its first half minute, and every five minutes after that, as long as its tunnel is open
  (`Hub.mind`). The trial gives that late order on purpose.
- A connection that an app had opened before Iter was turned on may go on beside it.
- An app that names a network card itself is not held.
- Android's own questions whether a network has internet go beside every VPN, lock or not.

## What it keeps, and where

The files are sealed with a key that Android's key store has made and never gives out, in the app's own folder; so is nothing else but the
last country, when it connected, and the choices made in Settings. With "loaded again at each start", files are held in memory only. Nothing goes
into Android's backups. Removing the app removes everything.

## Permissions

The VPN itself, asked by Android the first time; showing the seal, from Android 13; and the location, only if a person presses the key for it in
Settings: Android tells the name of a Wi-Fi network to no app without it, and while the app's page is closed only with "all the time". Iter never
asks where the tablet is.

## Building

    python3 -I build.py                 the page (in the folder above)
    python3 -I fire/build.py            the app, into fire/out/Iter.apk, not yet signed

It needs Go, a Java compiler, Android's build tools, one platform and the NDK. Only Android's own classes are used, no other library.

## The trial

`trial/trial.py` holds an Android emulator as a person would hold a tablet: fingers on the page, and an answer to each of Android's questions.
The tunnel goes to a made-up server beside the emulator (`cmd/world`); inside, another app (`cmd/probe`) tries ten times a second to get out past
it, and the kernel counts what passes the real network cards. GitHub does this on Android 14, 11 (as Fire OS 8) and 9 (as Fire OS 7) before each
release (`.github/workflows/fire.yml`), with the same file that is released.

To see what Iter does on a tablet of one's own, before starting it: `adb shell setprop log.tag.Iter DEBUG`, then `adb logcat -s Iter`. Otherwise it
writes nothing down.
