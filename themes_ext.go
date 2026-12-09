package main

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"sictty/internal/konsole"
)

// Theme ids beyond SiC-tty's own: the followed Konsole profile's scheme,
// a Konsole scheme by name, and a Ghostty theme by name.
const (
	themeKonsoleDefault = "konsole"
	konsolePrefix       = "konsole:"
	ghosttyPrefix       = "ghostty:"
)

// konsoleProfileName is the Konsole profile the settings choose, by file
// name; "" is Konsole's default profile.
var konsoleProfileName string

// konsoleProfile is the Konsole profile SiC-tty follows: the one the
// settings choose, or Konsole's default when that is gone.
func konsoleProfile() (konsole.Profile, error) {
	if konsoleProfileName != "" {
		if p, err := konsole.FindProfile(konsoleProfileName); err == nil {
			return p, nil
		}
	}
	return konsole.DefaultProfile()
}

// themeCache keeps the external themes read once, by id: their files do
// not change while the settings are open, and a frame must not read them.
var themeCache sync.Map // id → *terminal.Theme, or nil for one that failed

// externalTheme is the terminal theme an id of Konsole's or Ghostty's
// names.
func externalTheme(id string) (*terminal.Theme, bool) {
	if !isExternal(id) {
		return nil, false
	}
	if v, ok := themeCache.Load(id); ok {
		th, _ := v.(*terminal.Theme)
		return th, th != nil
	}
	th := loadExternal(id)
	themeCache.Store(id, th)
	return th, th != nil
}

func isExternal(id string) bool {
	return id == themeKonsoleDefault || strings.HasPrefix(id, konsolePrefix) || strings.HasPrefix(id, ghosttyPrefix)
}

// forgetExternalThemes drops the cached themes, for the settings to read
// the files again.
func forgetExternalThemes() {
	themeCache.Range(func(k, _ any) bool {
		themeCache.Delete(k)
		return true
	})
	konsoleSchemes.Delete("all")
}

func loadExternal(id string) *terminal.Theme {
	switch {
	case id == themeKonsoleDefault:
		p, err := konsoleProfile()
		if err != nil || p.ColorScheme == "" {
			// Konsole's own default is Breeze.
			s, err := konsole.Find(konsole.Dirs(), "Breeze")
			if err != nil {
				return konsoleTheme(konsoleBreeze())
			}
			return konsoleTheme(s)
		}
		s, err := konsole.Find(konsole.Dirs(), p.ColorScheme)
		if err != nil {
			return nil
		}
		return konsoleTheme(s)
	case strings.HasPrefix(id, konsolePrefix):
		s, err := konsole.Find(konsole.Dirs(), strings.TrimPrefix(id, konsolePrefix))
		if err != nil {
			return nil
		}
		return konsoleTheme(s)
	case strings.HasPrefix(id, ghosttyPrefix):
		th, err := terminal.GhosttyTheme(strings.TrimPrefix(id, ghosttyPrefix))
		if err != nil {
			return nil
		}
		return th
	}
	return nil
}

// konsoleBreeze is Konsole's default scheme, for a system without its
// files.
func konsoleBreeze() konsole.Scheme {
	s, _ := konsole.Parse(strings.NewReader("[Background]\nColor=35,38,39\n"))
	s.Name, s.Description = "Breeze", "Breeze"
	return s
}

// konsoleTheme is a Konsole scheme as the terminal's colors.
func konsoleTheme(s konsole.Scheme) *terminal.Theme {
	rgb := func(c konsole.RGB) ui.Color { return ui.RGB(c.R, c.G, c.B) }
	th := &terminal.Theme{Foreground: rgb(s.Foreground), Background: rgb(s.Background)}
	for i := range 16 {
		th.Palette[i] = rgb(s.Palette[i])
	}
	return th
}

// konsoleSchemes are the schemes the settings list, read once.
var konsoleSchemes sync.Map // "all" → []konsole.Scheme

func allKonsoleSchemes() []konsole.Scheme {
	if v, ok := konsoleSchemes.Load("all"); ok && v != nil {
		if s, ok := v.([]konsole.Scheme); ok {
			return s
		}
	}
	s := konsole.Schemes(konsole.Dirs())
	konsoleSchemes.Store("all", s)
	return s
}

// konsoleDefaultName is the scheme of Konsole's default profile, for the
// settings to say which one "As in Konsole" follows.
func konsoleDefaultName() string {
	p, err := konsoleProfile()
	if err != nil || p.ColorScheme == "" {
		return "Breeze"
	}
	if s, err := konsole.Find(konsole.Dirs(), p.ColorScheme); err == nil {
		return s.Title()
	}
	return p.ColorScheme
}

// themeDark reports whether a terminal theme's background is dark.
func themeDark(th *terminal.Theme) bool {
	l, _, _ := oklch(th.Background)
	return l < 0.6
}

// themeAppearance is the appearance a theme sets, "" for SiC-tty's own
// themes, which follow the appearance the settings choose.
func themeAppearance(id string) string {
	th, ok := externalTheme(id)
	if !ok {
		return ""
	}
	if themeDark(th) {
		return "dark"
	}
	return "light"
}

// termLook is the window's look around a terminal theme that is not
// SiC-tty's: the wash and the cards in the theme's background, the accent
// its most vivid of blue and magenta, as Chiyuki's is its magenta.
func termLook(src *terminal.Theme) *look {
	th := *src
	dark := themeDark(&th)
	accent := th.Palette[4]
	if dark {
		accent = th.Palette[12]
	}
	_, ca, _ := oklch(accent)
	for _, i := range []int{5, 13} {
		_, ch, _ := oklch(th.Palette[i])
		if ch > ca+0.015 {
			accent, ca = th.Palette[i], ch
		}
	}
	if th.Cursor == (ui.Color{}) {
		th.Cursor = accent
	}
	if th.Selection == (ui.Color{}) {
		th.Selection = accent.Mix(th.Background, 0.6)
		th.SelectionText = th.Foreground
	}
	l := &look{term: &th}
	l.pal = tinted(&th, accent, dark)
	bl, bc, bh := oklch(th.Background)
	stops := make([]ui.GradientStop, 3)
	for i := range stops {
		// The wash sits a little off the cards: darker under a dark theme,
		// lighter under a light one, in the background's hue.
		d := float32(i) * 0.008
		ll := bl - 0.045 + d
		if !dark {
			ll = min(bl+0.02-d, 0.99)
		}
		stops[i] = ui.GradientStop{Color: ui.Oklch(ll, min(bc*1.4, 0.05), bh), At: float32(i) / 2}
	}
	l.base = ui.LinearGradient{Angle: 180, Oklab: true, Stops: stops}
	l.glow = glowOf(accent.Alpha(0.16))
	return l
}

// themeLabel is the name the settings show for any theme id.
func themeLabel(id string) string {
	switch {
	case id == themeKonsoleDefault:
		return "Konsole · " + konsoleDefaultName()
	case strings.HasPrefix(id, konsolePrefix):
		name := strings.TrimPrefix(id, konsolePrefix)
		for _, s := range allKonsoleSchemes() {
			if s.Name == name {
				return s.Title()
			}
		}
		return name
	case strings.HasPrefix(id, ghosttyPrefix):
		return strings.TrimPrefix(id, ghosttyPrefix)
	}
	return themeName(id)
}

// validTheme keeps a theme id the app can show, and falls back to SiC-tty's
// first theme for one that is gone.
func validTheme(id string) string {
	if isExternal(id) {
		if _, ok := externalTheme(id); ok {
			return id
		}
		return "mist"
	}
	return knownTheme(id)
}
