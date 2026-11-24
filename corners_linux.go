package main

import (
	"fmt"
	"log"
	"math"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// On Linux MyGo leaves a window's corners to the GTK theme: the client-side
// decorations of a frameless window round the shadow with the theme's
// radius, and nothing rounds the content, which GTK3 does not clip to
// them. SiC-tty rounds both with the card's radius: a style for the
// decorations, and a clip on the window's drawing, which GTK3 composites
// the GL area into with cairo.

var corners struct {
	once sync.Once
	ok   bool

	connect     func(instance uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64
	binChild    func(bin uintptr) uintptr
	allocation  func(widget uintptr, alloc *gtkAllocation)
	gdkWindow   func(widget uintptr) uintptr
	windowState func(window uintptr) uint32

	newPath   func(cr uintptr)
	rectangle func(cr uintptr, x, y, w, h float64)
	clip      func(cr uintptr)

	children    func(container uintptr) uintptr
	isA         func(instance, gtype uintptr) bool
	containerT  func() uintptr
	glAreaT     func() uintptr
	setHasAlpha func(area uintptr, alpha bool)
	listLen     func(list uintptr) uint32
	listNth     func(list uintptr, n uint32) uintptr
	listFree    func(list uintptr)

	draw uintptr // the "draw" handler
}

type gtkAllocation struct{ X, Y, W, H int32 }

// GdkWindowState bits whose window has no rounded corners.
const squareStates = 1<<2 | 1<<4 | 1<<8 // maximized, fullscreen, tiled

func loadCorners() bool {
	corners.once.Do(func() {
		gtk, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("sic-tty: window corners: %v", err)
			return
		}
		cairo, err := purego.Dlopen("libcairo.so.2", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("sic-tty: window corners: %v", err)
			return
		}
		c := &corners
		purego.RegisterLibFunc(&c.connect, gtk, "g_signal_connect_data")
		purego.RegisterLibFunc(&c.binChild, gtk, "gtk_bin_get_child")
		purego.RegisterLibFunc(&c.allocation, gtk, "gtk_widget_get_allocation")
		purego.RegisterLibFunc(&c.gdkWindow, gtk, "gtk_widget_get_window")
		purego.RegisterLibFunc(&c.windowState, gtk, "gdk_window_get_state")
		purego.RegisterLibFunc(&c.newPath, cairo, "cairo_new_path")
		purego.RegisterLibFunc(&c.rectangle, cairo, "cairo_rectangle")
		purego.RegisterLibFunc(&c.clip, cairo, "cairo_clip")
		purego.RegisterLibFunc(&c.children, gtk, "gtk_container_get_children")
		purego.RegisterLibFunc(&c.isA, gtk, "g_type_check_instance_is_a")
		purego.RegisterLibFunc(&c.containerT, gtk, "gtk_container_get_type")
		purego.RegisterLibFunc(&c.glAreaT, gtk, "gtk_gl_area_get_type")
		purego.RegisterLibFunc(&c.setHasAlpha, gtk, "gtk_gl_area_set_has_alpha")
		purego.RegisterLibFunc(&c.listLen, gtk, "g_list_length")
		purego.RegisterLibFunc(&c.listNth, gtk, "g_list_nth_data")
		purego.RegisterLibFunc(&c.listFree, gtk, "g_list_free")
		c.draw = purego.NewCallback(clipCorners)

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
		if screen := screenOf(); screen != 0 {
			css := fmt.Sprintf("decoration, window.csd decoration { border-radius: %dpx; }", cardRadius)
			provider := providerNew()
			if loadFromData(provider, css, len(css), 0) {
				// GTK_STYLE_PROVIDER_PRIORITY_APPLICATION: over the theme,
				// under the user's own gtk.css.
				addProvider(screen, provider, 600)
			}
		}
		c.ok = true
	})
	return corners.ok
}

// roundCorners rounds a window's corners with the card's radius. Call it on
// the main thread, once the window is made.
func roundCorners(w *mygo.Window) {
	if w == nil || !loadCorners() {
		return
	}
	if win := w.NativeHandle(); win != 0 {
		corners.connect(win, "draw", corners.draw, 0, 0, 0)
		// A GL area without an alpha channel is copied onto the window
		// whole, past any clip; with one GTK blends it as a texture, inside
		// the clip.
		glAreas(win, func(area uintptr) { corners.setHasAlpha(area, true) })
	}
}

// glAreas calls fn with each GL area inside a widget.
func glAreas(widget uintptr, fn func(uintptr)) {
	c := &corners
	if c.isA(widget, c.glAreaT()) {
		fn(widget)
		return
	}
	if !c.isA(widget, c.containerT()) {
		return
	}
	list := c.children(widget)
	for i := range c.listLen(list) {
		glAreas(c.listNth(list, i), fn)
	}
	c.listFree(list)
}

// clipCorners is the window's "draw" handler, which runs before GTK draws
// the window: it leaves out of the drawing the corners of the content,
// outside its rounded rectangle, and lets GTK draw the rest. A window with
// a GL area paints with GL, which takes a clip of rectangles only, so the
// clip is rectangles: the window less the content's corners, and each
// corner a row of pixels at a time along the arc.
func clipCorners(widget, cr, _ uintptr) uintptr {
	c := &corners
	if gw := c.gdkWindow(widget); gw == 0 || c.windowState(gw)&squareStates != 0 {
		return 0
	}
	child := c.binChild(widget)
	if child == 0 {
		return 0
	}
	var a, box gtkAllocation
	c.allocation(widget, &a)
	c.allocation(child, &box)
	x, y, w, h := float64(box.X-a.X), float64(box.Y-a.Y), float64(box.W), float64(box.H)
	r := math.Floor(math.Min(float64(cardRadius), math.Min(w, h)/2))
	if r <= 0 {
		return 0
	}
	ww, wh := float64(a.W), float64(a.H)
	c.newPath(cr)
	rect := func(rx, ry, rw, rh float64) {
		if rw > 0 && rh > 0 {
			c.rectangle(cr, rx, ry, rw, rh)
		}
	}
	// Around the content: the shadow and the edges that resize.
	rect(0, 0, ww, y)
	rect(0, y+h, ww, wh-y-h)
	rect(0, y, x, h)
	rect(x+w, y, ww-x-w, h)
	// The content less its four corner squares.
	rect(x+r, y, w-2*r, h)
	rect(x, y+r, r, h-2*r)
	rect(x+w-r, y+r, r, h-2*r)
	// The corner squares, row by row inside the arc.
	for i := 0.0; i < r; i++ {
		dy := r - i - 0.5
		inset := math.Round(r - math.Sqrt(r*r-dy*dy))
		rect(x+inset, y+i, r-inset, 1)     // top left
		rect(x+w-r, y+i, r-inset, 1)       // top right
		rect(x+inset, y+h-1-i, r-inset, 1) // bottom left
		rect(x+w-r, y+h-1-i, r-inset, 1)   // bottom right
	}
	c.clip(cr)
	return 0
}
