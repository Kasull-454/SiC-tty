package main

import (
	"context"
	"runtime"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/kde"

	"sictty/locales"
)

// ownControls tells that sshgo draws the window controls itself: on
// Windows and Linux the card's header holds minimize, maximize and close.
// macOS keeps its traffic lights.
var ownControls = controls.Own

// framed sets a window's frame: the title bar hidden, under the traffic
// lights on macOS and without its buttons elsewhere, and the sidebar's
// material behind the window's wash. The material is always created, as
// Windows shows one only in a window created with one; a setting removes
// it when the window should stay opaque.
func framed(o mygo.WindowOptions) mygo.WindowOptions {
	o.Vibrancy = mygo.VibrancySidebar
	if runtime.GOOS == "linux" {
		// Frameless, as GTK draws a hidden title bar's window only where
		// the compositor leaves windows undecorated: KWin keeps its own
		// title bar, buttons and all, over the card's. A frameless window
		// on Wayland gets GTK's client-side shadow and resizing edges, and
		// KWin no title bar.
		o.Frameless = true
		o.AutoHideMenuBar = true
		return o
	}
	if ownControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		o.AutoHideMenuBar = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = topBar
	o.TrafficLightPosition = &mygo.Point{X: 18, Y: barMid - 7}
	return o
}

// vibrancy is the window material the settings choose.
func (a *App) vibrancy() mygo.Vibrancy {
	if a.state.NoVibrancy {
		return mygo.VibrancyNone
	}
	return mygo.VibrancySidebar
}

// applyVibrancy puts the settings' material behind the windows.
func (a *App) applyVibrancy() {
	v := a.vibrancy()
	if a.win != nil {
		a.win.SetVibrancy(v)
	}
	if a.setWin != nil {
		a.setWin.SetVibrancy(v)
	}
}

// controlScale is the scale of the window controls the settings choose.
func (a *App) controlScale() float32 {
	if s, ok := controls.Scales[a.state.WindowButtons]; ok {
		return s
	}
	return 1
}

// bar is a window's buttons (keep above, minimize, maximize, close…), in
// the order and on the sides of the KDE settings: libchiyuki draws them.
func (a *App) bar(pal *palette, w *mygo.Window) *controls.Bar {
	b := &controls.Bar{
		Scale:   a.controlScale(),
		HeaderH: headerH,
		Colors: controls.Colors{
			Muted: pal.textMuted, Text: pal.text, Hover: pal.rowHover,
			Accent: pal.accent, Danger: pal.danger,
		},
		Labels: windowLabels(),
	}
	if w != nil { // not a nil *mygo.Window in the interface
		b.Window = w
	}
	// The window menu has its place among the header's first buttons
	// (leadButtons), not where KWin's layout puts it.
	l := kde.Current().Layout
	l.Left, l.Right = withoutMenu(l.Left), withoutMenu(l.Right)
	b.Layout = &l
	return b
}

// withoutMenu returns buttons without the window menu.
func withoutMenu(buttons []kde.Button) []kde.Button {
	var out []kde.Button
	for _, b := range buttons {
		if b != kde.Menu {
			out = append(out, b)
		}
	}
	return out
}

// windowLabels are the buttons' tooltips: SiC-tty's own translations, and
// libchiyuki's for the buttons SiC-tty has no string for.
func windowLabels() *controls.Labels {
	l := *controls.DefaultLabels()
	l.Minimize, l.Maximize, l.Restore = locales.WindowMinimize(), locales.WindowMaximize(), locales.WindowRestore()
	l.Close = locales.WindowClose()
	l.KeepAbove, l.NoKeepAbove = locales.WindowKeepAbove(), locales.WindowNoKeepAbove()
	return &l
}

// watchKDE redraws the windows when the KDE settings the buttons follow
// change, as when their layout is changed in System Settings.
func (a *App) watchKDE() {
	kde.Watch(context.Background(), func(kde.Settings) {
		mygo.RunOnMain(func() {
			for _, w := range []*mygo.Window{a.win, a.setWin} {
				if w != nil {
					w.Invalidate()
				}
			}
		})
	})
}
