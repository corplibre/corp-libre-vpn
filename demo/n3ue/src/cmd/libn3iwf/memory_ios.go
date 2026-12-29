//go:build ios

package main

import "runtime/debug"

// A tunnel extension is killed when it grows past a small limit: collect early.
func init() {
	debug.SetGCPercent(25)
	debug.SetMemoryLimit(24 << 20)
}
