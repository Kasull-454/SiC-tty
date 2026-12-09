package main

import (
	"math"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"sictty/locales"
)

// ownControls tells that sshgo draws the window controls itself: on
// Windows and Linux the card's header holds minimize, maximize and close.
// macOS keeps its traffic lights.
var ownControls = runtime.GOOS != "darwin"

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

// Window control sizes, at 100%: each button and its icon, the gap
// between buttons and the corner radius.
const (
	controlW, controlH = 28, 26
	controlIcon        = 16
	controlGap         = 2
	controlRadius      = 6
)

// headerEnd is the padding at the right of a header that ends with the
// window controls: the space above the buttons, so that close sits as far
// from the card's right edge as from its top, at every scale.
func headerEnd(scale float32) float32 {
	if !ownControls {
		return 10
	}
	return max(0, float32(headerH)-controlHeight(scale)) / 2
}

// controlHeight is the buttons' height at scale: their size rounded to a
// whole pixel of the header's parity, so that the space above them, and at
// their right, is a whole pixel too, the same on both sides at every scale.
func controlHeight(scale float32) float32 {
	h := int(math.Round(float64(controlH * scale)))
	if (headerH-h)%2 != 0 {
		h++
	}
	return float32(h)
}

// controlScales are the sizes the settings offer for the window controls.
var controlScales = map[string]float32{"s": 0.8, "m": 1, "l": 1.25, "xl": 1.5}

// controlScale is the scale of the window controls the settings choose.
func (a *App) controlScale() float32 {
	if s, ok := controlScales[a.state.WindowButtons]; ok {
		return s
	}
	return 1
}

// windowControls are a window's keep-above, minimize, maximize and close
// buttons, at the right of a header, at scale times their size.
func windowControls(c *ui.Context, pal *palette, w *mygo.Window, scale float32) {
	if !ownControls || w == nil {
		return
	}
	px := func(v float32) float32 { return float32(math.Round(float64(v * scale))) }
	control := func(key, label string, svg *ui.SVG) ui.Element {
		b := ui.ButtonBase(c.Key(key)).Size(px(controlW), controlHeight(scale)).Radius(px(controlRadius)).Center().
			TextColor(pal.textMuted).Label(label).Cursor(ui.CursorPointer)
		if b.Pressed() {
			b.Background(pal.rowHover.Alpha(0.12))
		} else if b.Hovered() {
			b.Background(pal.rowHover).TextColor(pal.text)
		}
		b.Children(func() { ui.Icon(c, svg).Size(px(controlIcon), px(controlIcon)) })
		return b
	}
	ui.Row(c.Key("window-controls")).Gap(px(controlGap)).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, 6).Children(func() {
		above := w.IsAlwaysOnTop()
		label := locales.WindowKeepAbove()
		if above {
			label = locales.WindowNoKeepAbove()
		}
		k := control("keep-above", label, keepAboveIcon).Tooltip(label)
		if above {
			k.TextColor(pal.accent)
		}
		if k.Clicked() {
			// Where GTK cannot keep the window above, KWin does it, and the
			// window's setting only records it, for the button to show.
			toggleKeepAbove()
			w.SetAlwaysOnTop(!above)
		}

		if b := control("minimize", locales.WindowMinimize(), minimizeIcon).Tooltip(locales.WindowMinimize()); b.Clicked() {
			w.Minimize()
		}

		maximized := w.IsMaximized()
		label, svg := locales.WindowMaximize(), maximizeIcon
		if maximized {
			label, svg = locales.WindowRestore(), restoreIcon
		}
		if m := control("maximize", label, svg).MaximizeButton(); m.Clicked() {
			if maximized {
				w.Unmaximize()
			} else {
				w.Maximize()
			}
		}

		b := ui.ButtonBase(c.Key("close-window")).Size(px(controlW), controlHeight(scale)).Radius(px(controlRadius)).Center().
			TextColor(pal.textMuted).Label(locales.WindowClose()).Tooltip(locales.WindowClose())
		if b.Hovered() || b.Pressed() {
			b.Background(pal.danger).TextColor(ui.RGB(255, 255, 255))
		}
		b.Children(func() { ui.Icon(c, closeIcon).Size(px(controlIcon), px(controlIcon)) })
		if b.Clicked() {
			w.Close()
		}
	})
}
