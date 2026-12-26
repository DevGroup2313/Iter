# Iter for Windows

Two programs, written in Go, and one driver:

- `Iter.exe`, the window and the seal by the clock (`cmd/iter`). It shows Iter's page in Microsoft's WebView2, at an address answered
  inside the program (`https://iter.localhost/`); every other address is refused, and no name can be looked up from it. It has no rights
  of its own. If it ends without warning, the tunnel stays as it is.
- `IterTunnel.exe`, two Windows services in one file (`cmd/itertunnel`): `Iter`, which decides, holds the internet and keeps the files
  (it starts with the computer), and `IterTunnel`, which is the tunnel and runs only while one is open.
- `wireguard.dll`, WireGuard's own signed driver, downloaded from its maker and checked by its SHA-256.

The window and the service speak through a named pipe that only an administrator can make (`internal/pipe`). The service answers nobody but
Iter's own window, from the folder it is in itself, and administrators. The messages are those of `docs/HOST.md`.

## The parts

What every device shares (reading the files, the decisions, the page's messages, what is kept) is in `../core`. What is Windows' own:

| Folder | What it does |
| --- | --- |
| `internal/firewall` | the block |
| `internal/tunnel` | the tunnel's service |
| `internal/machine` | what Windows is asked for: services, routes, networks, its key store |
| `internal/serve`, `pipe`, `setup` | the service's loop, its pipe, putting it in place and taking it off |
| `internal/win` | the window's calls to Windows |
| `cmd/trial`, `trial/` | what GitHub's Windows machine tries before a release; never shipped |

## The block

From the moment a tunnel begins to open until Iter is turned off, the service holds every connection that would leave outside the tunnel
(`internal/firewall/hold.go`, Windows Filtering Platform). Let through are: the tunnel's own sealed traffic, the service's own question for
the address of a server known by name, whatever goes through the tunnel, the computer's talk with itself, DHCP and neighbour discovery, and
the addresses of a home network (10/8, 172.16/12, 192.168/16, 169.254/16, multicast, and their IPv6 kin). Names (port 53) go only through
the tunnel, home or not. The rules belong to the service: if it is ended by force they go with it, and until Windows has started it again
the tunnel's own rules, which judge connections in the same way, are there.

The rules stand in two places. In the first (Windows calls it ALE) it is known which program speaks, but a connection is looked at only
when it is made, and once more after the rules have changed. Seen at the network card of GitHub's Windows machine, that is a moment too late
for some: a program that had kept a connection open since before Iter sent its next packet, 381 bytes, in the same instant in which Windows
ended that connection. So the same rules, without the programs, stand a second time where every packet passes on its way out (the outbound
transport layer): what goes neither to the tunnel's server, nor through the tunnel, nor to a device at home, stays in the computer, whatever
it belongs to.

Not held: traffic that Windows passes on for others, such as a virtual machine or WSL 2, does not go through these rules.

## Changed from WireGuard for Windows 1.1.1

`internal/firewall` and `internal/tunnel` began as WireGuard's files of the same names (MIT licence, copyright WireGuard LLC), and each says
so at its top. The changes:

- `firewall/blocker.go`: the rules' names and weights are given by the caller, so that two sets can stand side by side, and the devices at
  home are let through (`home.go`, new).
- `firewall/helpers.go`: one function made into two, so that a rule can name any service (`hold.go`, new, is the service's own block).
- `firewall/types_windows.go`: the names of two more places where rules can stand.
- `tunnel/service.go`: the file comes in the words the service is started with and never lies on the disk; no command written in it is ever
  run; nothing is written down unless Iter is being tested; the adapter has one name and one identity; the service says that it runs once
  both halves of the network, IPv4 and IPv6, are ready, not after the first of them.
- `tunnel/addressconfig.go`, `interfacewatcher.go`: they use Iter's copy of the firewall, and one written warning is left out.

As they were: `firewall/rules.go`, `types_windows_32.go`, `types_windows_64.go`, `syscall_windows.go`, `zsyscall_windows.go` and `tunnel/mtumonitor.go`.

Everything else of WireGuard for Windows is used as a module, unchanged.

## Building

    python3 -I build.py                 the page (in the folder above)
    python3 -I windows/build.py         both programs and the driver, into windows/out, on any computer that has Go

The installer is made by Inno Setup from `installer/iter.iss`, on GitHub's Windows machine, after the checks
(`.github/workflows/windows.yml`). It speaks the eight languages; the Kreyol lines of Inno Setup were written for Iter
(`installer/Kreyol.isl`) and have not been read by a native speaker yet.

A test may put an empty file named `diagnose` in `Data`: the services then write what they do beside it. No released copy has one, and
without it nothing is written.
