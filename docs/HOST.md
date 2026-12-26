# The page and the program around it

Iter's page (`app/Iter.html`, built by `build.py`) is the same on every device. It never opens a tunnel, never reads a file and never
sees a key. The program around it does those things, in each device's own way, and the two speak in short JSON messages.

The program serves the page from a fixed address of its own (Windows: a virtual host of WebView2; Apple: a scheme of its own;
the Fire tablet: the asset loader), never straight from a file: a browser may forget what a page opened from a file has kept.

## How a message travels

- Page to program: one JSON string, through the first channel that exists: `webkit.messageHandlers.iter.postMessage` (Apple),
  `IterHost.post` (Android), `chrome.webview.postMessage` (Windows). With none of them, it waits in the array `__iterMail`.
- Program to page: `Iter.hear(message)`, with the message as JSON text or as an object.
- In the preview there is no program: the tunnel is acted inside the page, and the page says so.

## What the page says

| `t` | With | Means |
| --- | --- | --- |
| `hello` | `build` | The page is ready; the program answers with `device`, `files`, `wifi`, `servers` and `state` |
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
| `seal` | `on` | Keep the tunnel's key sealed in the device's own keychain, or only until the program closes |
| `show` | `what`, `on` | Show or hide `tray` (the seal by the clock) or `dot` (the dot in the other apps) |
| `forget` | | Clear the last country and its time |

## What the page hears

| `t` | With | Means |
| --- | --- | --- |
| `state` | `state`, `country`, `since`, `err` | How the tunnel stands: `off`, `opening`, `on`, `closing` or `lost`. `since` in milliseconds; `err` names one of the page's own lines, never words to show |
| `files` | `list` of `id`, `company`, `country` | The files kept. Never their contents |
| `wifi` | `name`, `own` | The network the device is on, and the person's own networks |
| `servers` | `company`, `date`, `codes` | The countries the company serves, and the day the list was read |
| `device` | `platform`, `sealed`, `can` | `win`, `mac`, `ios` or `fire`; whether keys can be sealed |
| `said` | `what` | `loaded`, `removed`, `bad` (not a WireGuard file) or `nolist` |

Everything the page hears is taken as data: a country must be one the page knows, names of networks are shown as words, and
nothing is ever read as markup or run as code (`tests/t_tunnel.js` checks this).
