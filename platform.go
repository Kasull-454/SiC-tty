package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/glass"
	"github.com/Kasull-454/libchiyuki/kde"

	"sictty/internal/store"
	"sictty/locales"
)

// opaque reports whether the windows are opaque, as libchiyuki's
// transparency says (chiyukiappsrc, for SiC-tty or for all Chiyuki apps).
func opaque() bool { return kde.Current().Transparency == kde.TransparencyOpaque }

// windowAlpha is how opaque window g draws its background: full where the
// windows are opaque or KWin does not blur behind them, else as kiriGO's
// style draws its pages.
func (a *App) windowAlpha(g *glass.Window) float32 {
	if g == nil || a.kmain == nil || opaque() || !g.Blurred() {
		return 1
	}
	return a.kmain.CurrentStyle().ViewOpacity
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

// controlScale is the scale of the window controls: chiyukiappsrc's
// Scale for SiC-tty ([App][sic-tty]), else for all Chiyuki apps.
func (a *App) controlScale() float32 {
	if s, ok := controls.Scales[kde.Current().Prefs(store.Edition).Scale]; ok {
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
	return b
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
