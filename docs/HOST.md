# The page and the program around it

Iter's page (`app/Iter.html`, built by `build.py`) is the same on every device. It never opens a tunnel, never reads a file and never
sees a key. The program around it does those things, in each device's own way, and the two speak in short JSON messages.

The program serves the page from a fixed address of its own (Windows: `https://iter.localhost/`, answered inside the program; Apple: a scheme of its own;
the Fire tablet: the asset loader), never straight from a file: a browser may forget what a page opened from a file has kept. The
address may end in a language (`#ht`), the one chosen while installing: the page opens in it until another is chosen in the page.

## How a message travels

- Page to program: one JSON string, through the first channel that exists: `webkit.messageHandlers.iter.postMessage` (Apple),
  `IterHost.post` (Android), `chrome.webview.postMessage` (Windows). With none of them, it waits in the array `__iterMail`.
- Program to page: `Iter.hear(message)`, with the message as JSON text or as an object.
- `Iter.back()` is for a device with a key of its own for going back (Android): what lies on top of the page closes first, and it says
  whether there was anything. If not, the program leaves the page.
- In the preview there is no program: the tunnel is acted inside the page, and the page says so.

## What the page says

| `t` | With | Means |
| --- | --- | --- |
| `hello` | `build` | The page is ready; the program answers with `device`, `files`, `wifi`, `servers` and `state` |
| `page` | `lang`, `look`, `country`, `company` | How the page stands: its language, `day` or `night`, and where it would connect. Said after `hello` and whenever one of them changes, so that the program's own window and menu follow it |
| `agreed` | `version` | The person has read and accepted the terms, in that version |
| `connect` | `country`, `company` | Open the tunnel to that country, or move to it. Company: `mullvad`, `proton` or `own` |
| `off` | | Turn the tunnel off (also while it is still opening) |
| `unblock` | | After a dropped connection: let the internet through again without the tunnel |
| `load` | `company`, `country` | Ask the person for a WireGuard file, check it, and keep it for that company (and country) |
| `remove` | `id` | Forget that file and its key |
| `list` | `company` | Read the company's public list of countries again |
| `when` | `when` | When to connect: `press`, `signin` or `wifi` |
| `wifi-add` | | Mark the network the device is on as the person's own |
| `wifi-drop` | `name` | Forget that network |
| `wifi-ask` | | Ask the person for whatever this device wants before it tells the network's name (Android: the location permission) |
| `seal` | `on` | Keep the tunnel's key sealed in the device's own keychain, or only until the program closes |
| `show` | `what`, `on` | Show or hide `tray` (the seal by the clock) or `dot` (the dot in the other apps) |
| `forget` | | Clear the last country and its time |
| `quit` | | Close the tunnel and end the program (the person has been asked) |

## What only the Mac's window says

On the Mac the window and the part that owns the tunnel are two programs, which speak in these same messages, one a line, over a socket. Two more
pass between them, and the page never sees them:

| `t` | From | With | Means |
| --- | --- | --- | --- |
| `here` | the window | `quiet` | The window has come. `quiet`: the person signed in, and did not open it. The answer is the state |
| `ssid` | the helper | | Say again what the Wi-Fi network is called |
| `ssid` | the window | `name`, `ask` | What it is called; `ask`: the Mac would tell it if the person allowed that |

## What the page hears

| `t` | With | Means |
| --- | --- | --- |
| `state` | `state`, `country`, `since`, `err` | How the tunnel stands: `off`, `opening`, `on`, `closing` or `lost`. `since` in milliseconds; `err` names one of the page's own lines, never words to show |
| `files` | `list` of `id`, `company`, `country` | The files kept. Never their contents |
| `wifi` | `name`, `own`, `ask`, `always` | The network the device is on, and the person's own networks. `ask`: the device keeps the name to itself, or would while the page is closed, until a person allows it; `always`: the device's own word for the choice that allows both |
| `servers` | `company`, `date`, `codes` | The countries the company serves, and the day the list was read |
| `device` | `platform`, `sealed`, `seal`, `when`, `tray`, `dot`, `can` | `win`, `mac`, `ios` or `fire`; whether keys can be sealed; how the program is set, which the page takes over; and in `can` what this device has not (`tray` or `dot`: `false`), which the page then does not offer |
| `look` | `night` | Whether the device itself is set to its dark look, for a web view that does not know it |
| `said` | `what` | `loaded`, `removed`, `bad` (not a WireGuard file), `nodns` (it names no DNS server), `other` (not that company's) or `nolist` |
| `ask` | `what`: `quit` | Ask the person whether to quit, if the tunnel is open; the answer yes is `quit` |
| `pick` | `country` | Another app asks for a country: it is chosen, never connected |

Everything the page hears is taken as data: a country must be one the page knows, names of networks are shown as words, and
nothing is ever read as markup or run as code (`tests/t_tunnel.js` checks this).
