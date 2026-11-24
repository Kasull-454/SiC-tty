package main

import (
	"fmt"
	"log"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// On Linux MyGo rounds no window: a frameless one gets the GTK theme's
// corners, and GTK3 does not clip the GL area that draws the content to
// them. SiC-tty's windows are transparent instead, and the view draws
// their rounded shape; GTK decorates them still, for the shadow and the
// edges that resize, with that radius and nothing painted under the view.

var gtkCorners struct {
	once sync.Once
	ok   bool

	setTitlebar  func(win, titlebar uintptr)
	setDecorated func(win uintptr, decorated bool)
	boxNew       func(orientation int32, spacing int32) uintptr
	styleContext func(widget uintptr) uintptr
	addClass     func(context uintptr, class string)
}

// windowClass marks SiC-tty's windows for the style below, which leaves the
// system's dialogs as they are.
const windowClass = "sictty"

func loadGTKCorners() bool {
	g := &gtkCorners
	g.once.Do(func() {
		gtk, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("sic-tty: window corners: %v", err)
			return
		}
		purego.RegisterLibFunc(&g.setTitlebar, gtk, "gtk_window_set_titlebar")
		purego.RegisterLibFunc(&g.setDecorated, gtk, "gtk_window_set_decorated")
		purego.RegisterLibFunc(&g.boxNew, gtk, "gtk_box_new")
		purego.RegisterLibFunc(&g.styleContext, gtk, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&g.addClass, gtk, "gtk_style_context_add_class")

		var (
			providerNew  func() uintptr
			loadFromData func(provider uintptr, data string, length int, err uintptr) bool
			addProvider  func(screen, provider uintptr, priority uint32)
			screenOf     func() uintptr
		)
		purego.RegisterLibFunc(&providerNew, gtk, "gtk_css_provider_new")
		purego.RegisterLibFunc(&loadFromData, gtk, "gtk_css_provider_load_from_data")
		purego.RegisterLibFunc(&addProvider, gtk, "gtk_style_context_add_provider_for_screen")
		purego.RegisterLibFunc(&screenOf, gtk, "gdk_screen_get_default")
		screen := screenOf()
		if screen == 0 {
			return
		}
		css := fmt.Sprintf(`window.%[1]s, window.%[1]s.background { background: transparent; }
window.%[1]s decoration, .%[1]s decoration { border-radius: %[2]dpx; }`, windowClass, cardRadius)
		provider := providerNew()
		if !loadFromData(provider, css, len(css), 0) {
			return
		}
		// GTK_STYLE_PROVIDER_PRIORITY_APPLICATION: over the theme.
		addProvider(screen, provider, 600)
		g.ok = true
	})
	return g.ok
}

// roundsWindows tells that the windows are transparent and the view draws
// their rounded shape.
func roundsWindows() bool { return gtkCorners.ok }

// newWindow makes a window with framed's options, rounded as the card.
func newWindow(o mygo.WindowOptions) *mygo.Window {
	o = framed(o)
	show := !o.Hidden
	ok := loadGTKCorners()
	if ok {
		o.Transparent = true
		o.Hidden = true
	}
	w := mygo.NewWindow(o)
	if !ok {
		return w
	}
	if win := w.NativeHandle(); win != 0 {
		g := &gtkCorners
		g.addClass(g.styleContext(win), windowClass)
		// An empty title bar, as MyGo gives the windows it has GTK
		// decorate: GTK then draws the shadow, resizes at the edges, and
		// tells the compositor the window decorates itself.
		g.setDecorated(win, true)
		g.setTitlebar(win, g.boxNew(0, 0))
	}
	if show {
		w.Show()
	}
	return w
}
