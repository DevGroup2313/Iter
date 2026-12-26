// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// The made-up server of the tablet's trial, which runs beside the emulator (fire/trial). It is never shipped.
//
//	world keys FOLDER ADDRESS   makes its keys, and the files a person would load
//	world run FOLDER            is the server
package main

import (
	"os"
	"path/filepath"
	"strings"

	"iter/internal/world"
)

func main() {
	a := os.Args[1:]
	switch {
	case len(a) == 3 && a[0] == "keys":
		if err := world.Keys(a[1], a[2]); err != nil {
			panic(err)
		}
	case len(a) == 2 && a[0] == "run":
		b, err := os.ReadFile(filepath.Join(a[1], "peer.txt"))
		if err != nil {
			panic(err)
		}
		world.Run(strings.Fields(string(b)))
	default:
		os.Exit(2)
	}
}
