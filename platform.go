package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/glass"
	"github.com/Kasull-454/libchiyuki/kde"

	"sictty/locales"
)

// vibrancy is the window material the settings choose.
func (a *App) vibrancy() mygo.Vibrancy {
	if a.state.NoVibrancy {
		return mygo.VibrancyNone
	}
	return mygo.VibrancySidebar
}

// opacity is how opaque the settings make the windows, from 0.3 to 1.
func (a *App) opacity() float32 {
	if a.state.Opacity <= 0 || a.state.Opacity >= 100 {
		return 1
	}
	return max(float32(a.state.Opacity)/100, 0.3)
}

// translucent reports whether the windows are translucent, KWin blurring
// behind them.
func (a *App) translucent() bool { return a.opacity() < 1 }

// windowAlpha is how opaque window g draws its background: the settings'
// opacity, and no less than 0.9 where KWin does not blur behind it (its
// blur effect off, or another compositor), so that the text reads, as
// kiriGO does.
func (a *App) windowAlpha(g *glass.Window) float32 {
	op := a.opacity()
	switch {
	case g == nil || op >= 1:
		return 1
	case !g.Blurred():
		return max(op, 0.9)
	}
	return op
}

// opacityDetail says, under the opacity's setting, whether KWin blurs.
func (a *App) opacityDetail() string {
	if a.translucent() && a.winGlass != nil && !a.winGlass.Blurred() {
		return locales.SetOpacityNoBlur()
	}
	return locales.SetOpacityDetail()
}

// applyOpacity has KWin blur behind the windows while they are
// translucent, and draws them again.
func (a *App) applyOpacity() {
	on := a.translucent()
	for _, g := range []*glass.Window{a.winGlass, a.setGlass} {
		if g != nil {
			g.SetBlurBehind(on)
			g.Invalidate()
		}
	}
}

// fade is gradient g at alpha a.
func fade(g ui.LinearGradient, a float32) ui.LinearGradient {
	if a >= 1 {
		return g
	}
	g.From, g.To = g.From.Alpha(a), g.To.Alpha(a)
	if len(g.Stops) > 0 {
		stops := make([]ui.GradientStop, len(g.Stops))
		for i, st := range g.Stops {
			stops[i] = ui.GradientStop{Color: st.Color.Alpha(a), At: st.At}
		}
		g.Stops = stops
	}
	return g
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
			Muted: pal.TextMuted, Text: pal.Text, Hover: pal.RowHover,
			Accent: pal.Accent, Danger: pal.Danger,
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
