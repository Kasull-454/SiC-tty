package main

// The surfaces and the windows are libchiyuki's, shared with Beauty
// BlackBird and Moissanite Tuner: packages look and frame. SiC-tty keeps
// its own themes (theme.go), whose palette embeds look's.

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/frame"
	"github.com/Kasull-454/libchiyuki/glass"
	liblook "github.com/Kasull-454/libchiyuki/look"
)

// windowStyle is the frame of SiC-tty's windows.
var windowStyle = frame.Style{Class: "sictty", Radius: cardRadius, BarMid: barMid}

var (
	raised   = liblook.Raised
	paned    = liblook.Paned
	chosen   = liblook.Chosen
	floating = liblook.Floating
	face     = liblook.Face

	fieldFace       = liblook.FieldFace
	focusEdge       = liblook.FocusEdge
	button          = liblook.Button
	defaultButton   = liblook.DefaultButton
	dangerButton    = liblook.DangerButton
	toggle          = liblook.Toggle
	iconButton      = liblook.IconButton
	plainIconButton = liblook.PlainIconButton
	quietIconButton = liblook.QuietIconButton

	ownControls = frame.OwnControls
	trackSquare = frame.TrackSquare
)

// newWindow makes a window of the app: a rounded card, with its buttons.
// On Linux it is libchiyuki's glass window: transparent, rounded by the
// view, and blurred behind by KWin while translucent asks (the settings'
// opacity below 100%), with the strength of KWin's blur effect, as every
// translucent window of Plasma.
func newWindow(o mygo.WindowOptions, translucent bool) *glass.Window {
	if runtime.GOOS != "linux" {
		return &glass.Window{Window: frame.New(o, windowStyle)}
	}
	g := glass.NewWindow(frame.Options(o, windowStyle), glass.Options{Radius: cardRadius, NoBlur: !translucent})
	if g.Radius() > 0 {
		windowsRound = true
	}
	return g
}

// windowsRound is set once a window has rounded corners the view draws.
var windowsRound bool

// roundsWindows reports whether the view draws the windows' rounded
// corners (on Linux, where they are glass windows).
func roundsWindows() bool { return windowsRound }

// addButton is iconButton with a plus, for something new.
func addButton(c *ui.Context, key string, label string, pal *palette, fn func()) {
	iconButton(c, key, plusIcon, label, pal, fn)
}
