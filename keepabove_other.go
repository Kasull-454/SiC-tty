//go:build !linux

package main

// toggleKeepAbove leaves keeping the window above to the window's own
// setting, which the system applies.
func toggleKeepAbove() bool { return false }
