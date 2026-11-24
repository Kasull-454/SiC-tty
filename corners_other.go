//go:build !linux

package main

import "github.com/egoist/mygo"

// roundCorners leaves the corners to the system, which rounds them where
// the window's options ask it to.
func roundCorners(*mygo.Window) {}
