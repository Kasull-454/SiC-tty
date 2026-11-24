//go:build !linux

package main

import "github.com/egoist/mygo"

// roundsWindows tells that the windows are transparent and the view draws
// their rounded shape: elsewhere the system rounds them.
func roundsWindows() bool { return false }

// newWindow makes a window with framed's options.
func newWindow(o mygo.WindowOptions) *mygo.Window { return mygo.NewWindow(framed(o)) }
