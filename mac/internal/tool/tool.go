// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package tool runs the Mac's own tools: what Iter changes on a Mac, it changes with them, and no person or shell stands between.
package tool

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Run runs a tool by its whole path, with text for it to read, and gives what it wrote.
func Run(text string, name string, args ...string) (string, error) {
	c, stop := context.WithTimeout(context.Background(), 12*time.Second)
	defer stop()
	x := exec.CommandContext(c, name, args...)
	x.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=C"}
	x.Stdin = strings.NewReader(text)
	x.WaitDelay = time.Second
	b, err := x.CombinedOutput()
	if err != nil {
		if len(b) > 300 {
			b = b[len(b)-300:]
		}
		err = fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(b)))
		return string(b), err
	}
	return string(b), nil
}
