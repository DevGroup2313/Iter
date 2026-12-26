// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// IterTunnel.exe is Iter's service: the part that owns the tunnel. Windows runs it, not the person.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/svc"

	"iter/internal/native"
	"iter/windows/internal/machine"
	"iter/windows/internal/serve"
	"iter/windows/internal/setup"
	"iter/windows/internal/tunnel"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	dir, role := filepath.Dir(exe), ""
	if len(os.Args) > 1 {
		role = os.Args[1]
	}
	switch role {
	case "/service":
		serve.Loud(dir, "service.log")
		err = svc.Run(machine.Service, &serve.Service{Dir: dir})
	case "/tunnel":
		err = svc.Run(machine.Tunnel, &tunnel.Service{Loud: serve.Loud(dir, "tunnel.log")})
	case "/install":
		lang := ""
		if len(os.Args) > 2 {
			lang = os.Args[2]
		}
		err = setup.Install(exe, native.Words(lang).Say("win.service"))
	case "/running": // the installer asks before it closes an open tunnel
		if !(&machine.Machine{}).Running() {
			os.Exit(3)
		}
	case "/stop": // so that the files can be changed
		err = setup.Stop()
	case "/uninstall":
		err = setup.Uninstall(dir)
	default:
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Iter:", err)
		os.Exit(1)
	}
}
