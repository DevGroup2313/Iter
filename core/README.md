# What every device shares

One module in Go, used by the Windows programs (`../windows`) and the Fire tablet's app (`../fire`), so that a decision tried on one device
is the same on all. It knows nothing of any device: what a device does for it is behind an interface (`brain.Machine`, `keep.Sealer`).

| Folder | What it does |
| --- | --- |
| `internal/wgfile` | reads a WireGuard file strictly: one server, everything through it, names looked up inside it |
| `internal/relays` | Mullvad's public list of servers: carried, and read again when asked |
| `internal/keep` | what is kept: the last country and when it connected, the settings, and the files, sealed by the device's key store |
| `internal/brain` | the decisions: open, move, lose, try again, connect by itself |
| `internal/desk` | the page's messages (`docs/HOST.md`) |
| `internal/native` | the few words a program says itself, in eight languages (`native.json`, written by the build) |
| `internal/world` | the made-up server of the trials; never part of a program that is released |

    cd core && go vet ./... && go test ./...

The tests need `internal/native/native.json`: run `python3 -I build.py` in the folder above first, then the device's own build.
