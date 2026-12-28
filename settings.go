package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"

	"sictty/internal/konsole"
	"sictty/internal/store"
	"sictty/locales"
)

// appIcon is SiC-tty's icon, as the About page shows it.
//
//go:embed assets/icons/icon.png
var appIcon []byte

var appIconImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(appIcon)
	if err != nil {
		return nil
	}
	return img
})

type settingsPage struct {
	id    string
	title func() string
	icon  *ui.SVG
}

var settingsPages = []settingsPage{
	{id: "general", title: locales.PageGeneral, icon: gearIcon},
	{id: "appearance", title: locales.PageAppearance, icon: paintbrushIcon},
	{id: "terminal", title: locales.PageTerminal, icon: terminalIcon},
	{id: "about", title: locales.PageAbout, icon: infoIcon},
}

// settingsState is the settings window's: the page it shows, and where
// each page scrolled to.
type settingsState struct {
	page   string
	scroll map[string]*ui.ScrollState
}

func (s *settingsState) scrollOf(id string) *ui.ScrollState {
	if s.scroll == nil {
		s.scroll = map[string]*ui.ScrollState{}
	}
	sc := s.scroll[id]
	if sc == nil {
		sc = &ui.ScrollState{}
		s.scroll[id] = sc
	}
	return sc
}

// settingsValues are the settings a change applies, comparable as a set.
type settingsValues struct {
	appearance, theme string
	fontFamily        string
	fontSize          float64
	cursor            string
	noBlink           bool
	language          string
	noVibrancy        bool
	windowButtons     string
	closeBehavior     string
	noRestore         bool
	stopBoxes         bool
	groupStopped      bool
	shell             string
	konsoleProfile    string
	opacity           int
}

func valuesOf(s store.State) settingsValues {
	return settingsValues{
		appearance: s.Appearance, theme: s.Theme, fontFamily: s.FontFamily,
		fontSize: s.FontSize, cursor: s.Cursor, noBlink: s.NoBlink, language: s.Language,
		noVibrancy: s.NoVibrancy, windowButtons: s.WindowButtons, closeBehavior: s.CloseBehavior,
		noRestore: s.NoRestore, stopBoxes: s.StopBoxes, groupStopped: s.GroupStoppedBoxes, shell: s.Shell, konsoleProfile: s.KonsoleProfile,
		opacity: s.Opacity,
	}
}

func localeTag(language string) string {
	if language == "system" {
		return ""
	}
	return language
}

func (a *App) openSettings() {
	if a.setWin != nil {
		a.setWin.Focus()
		return
	}
	a.colorMode = "theme"
	if a.state.Theme == themeKonsoleDefault {
		a.colorMode = "konsole"
	} else {
		a.lastTheme = a.state.Theme
	}
	a.shellPick, a.profilePick = "", ""
	a.profiles = konsole.Profiles()
	a.fontPick = fontLabel(a.state.FontFamily)
	a.ghosttyPick = ""
	if strings.HasPrefix(a.state.Theme, ghosttyPrefix) {
		a.ghosttyPick = strings.TrimPrefix(a.state.Theme, ghosttyPrefix)
	}
	forgetExternalThemes()
	a.setWin = a.newSettingsWindow()
	a.setSquare = a.setWin.IsMaximized()
	trackSquare(a.setWin, &a.setSquare)
	a.setWin.OnClosed(func() { a.setWin, a.setGlass, a.kset = nil, nil, nil })
}

func (a *App) settingsView(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(borderless(c, pal))
	if a.toast != "" && a.win == nil {
		c.Toast(a.toast)
		a.toast = ""
	}
	shape := ui.Column(c).Fill()
	alpha := a.windowAlpha(a.setGlass)
	if roundsWindows() && !a.setSquare {
		c.Root().Background(ui.Transparent)
		shape.Radius(cardRadius).Clip().LinearGradient(fade(lookFor(c).base, alpha))
	} else if roundsWindows() {
		c.Root().Background(ui.Transparent).LinearGradient(fade(lookFor(c).base, alpha))
	} else {
		c.Root().LinearGradient(lookFor(c).base)
	}
	shape.Children(func() {
		row := ui.Row(c).Fill().AlignItems(ui.Stretch).LinearGradient(lookFor(c).glow)
		row.Children(func() {
			top := float32(18)
			if !ownControls {
				top = topBar
			}
			ui.Column(c).Width(212).Shrink(0).Padding(top, 10, 12, 10).Gap(2).DragWindow().Children(func() {
				ui.Text(c, locales.SettingsTitle()).FontSize(15).FontWeight(650).TextColor(pal.Text).Padding(0, 10, 10, 10)
				for _, p := range settingsPages {
					a.settingsNav(c, pal, p)
				}
				ui.Spacer(c)
			})
			ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
				card := paned(ui.Column(c).Grow(1).MinHeight(0).Radius(cardRadius).Background(pal.Card), pal).Clip()
				card.Children(func() {
					page := a.currentSettingsPage()
					bar := a.bar(pal, a.setWin)
					bar.Header(c, 24, 10).Children(func() {
						bar.Left(c)
						ui.Text(c, page.title()).FontSize(15).FontWeight(650).TextColor(pal.Text)
						ui.Spacer(c)
						bar.Right(c)
					})
					ui.Scroll(c.Key("page-"+page.id)).Grow(1).MinHeight(0).Padding(16, 24, 28, 24).
						TrackScroll(a.ss.scrollOf(page.id)).Children(func() {
						ui.Column(c).Gap(22).MaxWidth(660).Children(func() {
							switch page.id {
							case "general":
								a.generalPage(c, pal)
							case "appearance":
								a.appearancePage(c, pal)
							case "terminal":
								a.terminalPage(c, pal)
							case "about":
								a.aboutPage(c, pal)
							}
						})
					})
				})
			})
		})
	})
	a.applySettings()
}

func (a *App) currentSettingsPage() settingsPage {
	for _, p := range settingsPages {
		if p.id == a.ss.page {
			return p
		}
	}
	return settingsPages[0]
}

func (a *App) settingsNav(c *ui.Context, pal *palette, p settingsPage) {
	sel := a.currentSettingsPage().id == p.id
	item := ui.Row(c.Key("nav-"+p.id)).Height(32).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8).
		Cursor(ui.CursorPointer)
	if pal.Dark {
		item.Border(1, ui.Transparent)
	}
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.RowSelected
		chosen(item, pal)
	case item.Hovered():
		bg = pal.RowHover
	}
	item.Background(item.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (item.Pressed() || item.Clicked()) && !sel {
		a.ss.page = p.id
	}
	item.Children(func() {
		ic := ui.Icon(c, p.icon).Size(15, 15).TextColor(pal.TextMuted)
		if sel {
			ic.TextColor(pal.Accent)
		}
		ui.Text(c, p.title()).FontSize(13.5).TextColor(pal.Text).SingleLine()
	})
}

func groupTitle(c *ui.Context, pal *palette, title string) {
	ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Padding(0, 4)
}

// groupRows counts the rows of the group being built, so that a divider
// goes between them.
var groupRows int

func settingsGroup(c *ui.Context, pal *palette, title, note string, fn func()) {
	if f := settingsForm; f != nil {
		// In kiriGO's form: a section's title over its rows.
		if title != "" {
			f.Section(title)
		}
		if fn != nil {
			fn()
		}
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(pal.TextFaint).LineHeight(1.4)
		}
		return
	}
	ui.Column(c).Gap(8).Children(func() {
		if title != "" {
			groupTitle(c, pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column(c).Radius(12).Background(pal.Chip).Padding(4, 16).Children(fn)
		}
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(pal.TextFaint).LineHeight(1.4).Padding(0, 4)
		}
	})
}

func settingRow(c *ui.Context, pal *palette, label, detail string, control func()) {
	if f := settingsForm; f != nil {
		// In kiriGO's form: the label beside the control, the detail under
		// it.
		f.Row(label, func() {
			ui.Column(c.Key("row-" + label)).Gap(4).AlignItems(ui.Start).Shrink(1).MinWidth(0).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(control)
				if detail != "" {
					ui.Text(c, detail).FontSize(12).TextColor(settingsMuted).LineHeight(1.35)
				}
			})
		})
		return
	}
	if groupRows++; groupRows > 1 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.Text.Alpha(0.07))
	}
	row := ui.Row(c.Key("row-"+label)).Padding(11, 0).Gap(16).AlignItems(ui.Center)
	row.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).TextColor(pal.Text)
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(pal.TextMuted).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// segmented chooses one of ids into value: a soft track, the choice a
// lighter fill raised a hair.
func segmented(c *ui.Context, key string, value *string, ids, labels []string) {
	pal := paletteFor(c)
	i := max(slices.Index(ids, *value), 0)
	track, thumb := ui.RGBA(0, 0, 0, 0.06), ui.Hex("#ffffff")
	if pal.Dark {
		track, thumb = ui.RGBA(255, 255, 255, 0.07), ui.RGBA(255, 255, 255, 0.2)
	}
	seg := ui.SegmentedBase(c.Key(key), &i, len(labels))
	seg.Track.Height(24).Padding(2).Radius(7).Background(track).AlignItems(ui.Center).Children(func() {
		for n, label := range labels {
			if n > 0 {
				sep := ui.Box(c).Width(1).Height(12).Shrink(0)
				if n != i && n-1 != i {
					sep.Background(pal.Text.Alpha(0.14))
				}
			}
			s := seg.Segment(n).FillHeight().Padding(0, 12).Radius(5).Center().Cursor(ui.CursorPointer)
			if n == i {
				s.Background(thumb)
				if pal.Dark {
					s.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.25))
				} else {
					s.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.04))
				}
			}
			s.Children(func() {
				ui.Text(c, label).FontSize(12.5).SingleLine().TextColor(pal.Text)
			})
		}
	})
	// The choice lands after this runs: take it then.
	seg.Track.OnChange(func() { *value = ids[i] })
}

// --- General ---

func (a *App) generalPage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, locales.GroupStartup(), "", func() {
		settingRow(c, pal, locales.SetRestoreTabs(), locales.SetRestoreTabsDetail(), func() {
			on := !a.state.NoRestore
			if toggle(c.Key("restore-tabs"), &on, pal).Changed() {
				a.state.NoRestore = !on
			}
		})
	})
	settingsGroup(c, pal, locales.GroupWindow(), "", func() {
		settingRow(c, pal, locales.SetCloseBehavior(), locales.SetCloseBehaviorDetail(), func() {
			segmented(c, "close-behavior", &a.state.CloseBehavior,
				[]string{"quit", "tray"},
				[]string{locales.CloseQuit(), locales.CloseTray()})
		})
	})
	settingsGroup(c, pal, locales.GroupBoxes(), "", func() {
		settingRow(c, pal, locales.SetStopBoxes(), locales.SetStopBoxesDetail(), func() {
			toggle(c.Key("stop-boxes"), &a.state.StopBoxes, pal)
		})
		settingRow(c, pal, locales.SetGroupStoppedBoxes(), locales.SetGroupStoppedBoxesDetail(), func() {
			toggle(c.Key("group-stopped-boxes"), &a.state.GroupStoppedBoxes, pal)
		})
	})
	if dir, err := store.Dir(); err == nil {
		settingsGroup(c, pal, locales.GroupStorage(), "", func() {
			settingRow(c, pal, locales.SetSettingsFolder(), homeShort(dir), func() {
				if button(c, "open-settings-dir", locales.ActionOpen(), "", false, pal) {
					mygo.Shell.OpenPath(dir)
				}
			})
		})
	}
}

// --- Appearance ---

func (a *App) appearancePage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, locales.SetLanguage(), "", func() {
			segmented(c, "language", &a.state.Language,
				[]string{"system", "it", "en"},
				[]string{locales.LanguageSystem(), "Italiano", "English"})
		})
		// The windows are as translucent as kiriGO's style makes them
		// (chiyukiappsrc, Chiyuki MakeUp): no setting of SiC-tty's own.

		// The window buttons' size is SiC-tty's choice in chiyukiappsrc
		// ([App][sic-tty] Scale), as Chiyuki MakeUp writes it: "" inherits
		// the choice for every app ([General]), else KDE's.
		if ownControls {
			settingRow(c, pal, locales.SetWindowButtons(), locales.SetWindowButtonsDetail(), func() {
				was := appPref("Scale")
				now := was
				segmented(c, "window-buttons", &now,
					[]string{"", "s", "m", "l", "xl"}, []string{locales.PrefInherit(), "S", "M", "L", "XL"})
				if now != was {
					a.writeAppPref("Scale", now)
				}
			})
		}
	})
	a.colorsSection(c, pal)
}

// appPref is SiC-tty's own value of key in chiyukiappsrc ([App][sic-tty]),
// "" where it inherits.
func appPref(key string) string {
	v, _ := kde.ReadConfig(kde.PrefsFile).Get(prefsGroup, key)
	return strings.ToLower(strings.TrimSpace(v))
}

// writeAppPref sets key in SiC-tty's group of chiyukiappsrc, or removes it
// for "", and says where that failed.
func (a *App) writeAppPref(key, value string) {
	if err := kde.WritePref(prefsGroup, key, value); err != nil {
		a.toast = err.Error()
	}
	if a.win != nil {
		a.win.Invalidate()
	}
}

// prefsGroup is SiC-tty's group of chiyukiappsrc, as kde.Config names it.
const prefsGroup = "App][" + store.Edition

// --- Colors ---

// colorsSection chooses the terminal's colors: those of the Konsole
// profile SiC-tty follows, or a theme from the gallery below.
func (a *App) colorsSection(c *ui.Context, pal *palette) {
	// The choice the segmented control made, applied to the theme: back
	// to "theme" picks the theme chosen before following Konsole.
	switch {
	case a.colorMode == "konsole" && a.state.Theme != themeKonsoleDefault:
		a.lastTheme = a.state.Theme
		a.state.Theme = themeKonsoleDefault
	case a.colorMode == "theme" && a.state.Theme == themeKonsoleDefault:
		a.state.Theme = a.lastTheme
		if a.state.Theme == "" || a.state.Theme == themeKonsoleDefault {
			a.state.Theme = themeIDs[0]
		}
	}
	settingsGroup(c, pal, locales.GroupColors(), "", func() {
		detail := locales.SetColorsThemeDetail()
		if a.colorMode == "konsole" {
			profile := "Konsole"
			if p, err := konsoleProfile(); err == nil {
				profile = p.Name
			}
			detail = locales.SetColorsKonsoleDetail(konsoleDefaultName(), profile)
		}
		settingRow(c, pal, locales.SetColors(), detail, func() {
			segmented(c, "colors", &a.colorMode,
				[]string{"konsole", "theme"},
				[]string{locales.ColorsKonsole(), locales.ColorsTheme()})
		})
	})
	if a.colorMode == "theme" {
		a.themeGallery(c, pal)
	}
}

// themeGallery lists the themes to choose from: SiC-tty's, Konsole's
// schemes and, by name, Ghostty's.
func (a *App) themeGallery(c *ui.Context, pal *palette) {
	ui.Column(c).Gap(8).Children(func() {
		groupTitle(c, pal, locales.ThemesOwn())
		ui.Row(c).Gap(12).Wrap().Children(func() {
			for _, id := range themeIDs {
				a.themeTile(c, pal, id)
			}
		})
	})
	schemes := allKonsoleSchemes()
	ui.Column(c).Gap(8).Children(func() {
		groupTitle(c, pal, locales.ThemesKonsole())
		ui.Row(c).Gap(12).Wrap().Children(func() {
			for _, s := range schemes {
				a.themeTile(c, pal, konsolePrefix+s.Name)
			}
		})
		if len(schemes) == 0 {
			ui.Text(c, locales.ThemesKonsoleNone(strings.Join(konsole.Dirs()[:1], ""))).FontSize(12).TextColor(pal.TextFaint).Padding(0, 4)
		}
	})
	ui.Column(c).Gap(8).Children(func() {
		groupTitle(c, pal, locales.ThemesGhostty())
		names := terminal.GhosttyThemes()
		ui.Row(c).Gap(12).AlignItems(ui.End).Children(func() {
			ui.Column(c).Gap(5).Width(300).Children(func() {
				comboField(c, "ghostty-theme", locales.ThemesGhosttyPick(strconv.Itoa(len(names))), "Catppuccin Mocha", &a.ghosttyPick, names, pal)
			})
		})
		if pick := strings.TrimSpace(a.ghosttyPick); pick != "" {
			id := ghosttyPrefix + pick
			if _, ok := externalTheme(id); ok {
				ui.Row(c).Gap(12).Wrap().Children(func() { a.themeTile(c, pal, id) })
			} else {
				ui.Text(c, locales.ThemesGhosttyMissing()).FontSize(12).TextColor(pal.TextFaint).Padding(0, 4)
			}
		}
	})
}

func themeName(id string) string {
	switch id {
	case "rex":
		return locales.ThemePetal()
	case "mist":
		return locales.ThemeMist()
	case "meadow":
		return locales.ThemeMeadow()
	case "dusk":
		return locales.ThemeDusk()
	case "tide":
		return locales.ThemeTide()
	case "apricot":
		return locales.ThemeApricot()
	case "aurora":
		return locales.ThemeAurora()
	case "dune":
		return locales.ThemeDune()
	}
	return id
}

// themeTile previews a theme, choosing it on a click.
func (a *App) themeTile(c *ui.Context, pal *palette, id string) {
	var l *look
	if th, ok := externalTheme(id); ok {
		l = termLook(th)
	} else if isExternal(id) {
		return
	} else {
		l = themeLook(id, c.Theme().Dark)
	}
	sel := a.state.Theme == id
	name := themeLabel(id)
	tile := ui.ButtonBase(c.Key("theme-" + id)).Column().Width(124).Gap(8).AlignItems(ui.Stretch).
		Label(name).Cursor(ui.CursorPointer).Tooltip(name)
	if tile.Clicked() {
		a.state.Theme = id
	}
	tile.Children(func() {
		th := l.term
		ui.Box(c).Children(func() {
			sw := raised(ui.Box(c).Size(124, 80).Radius(12), pal).Clip()
			sw.LinearGradient(l.base)
			sw.Children(func() {
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).LinearGradient(l.glow)
				ui.Column(c).Absolute().Top(8).Left(8).Right(8).Bottom(8).Radius(8).Background(th.Background).
					Padding(8, 9).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
						ui.Text(c, "Aa").FontSize(17).TextColor(th.Foreground).Grow(1)
						ui.Box(c).Radius(4).Padding(1, 4).Background(th.Selection).Children(func() {
							ui.Text(c, "~").Font("monospace").FontSize(10).TextColor(th.Foreground)
						})
						ui.Box(c).Size(6, 13).Radius(1.5).Background(th.Cursor)
					})
					ui.Row(c).Gap(3).Children(func() {
						for i := range 8 {
							ui.Box(c).Size(8, 8).Radius(4).Background(th.Palette[i])
						}
					})
				})
			})
			if sel {
				ui.Box(c).Absolute().Top(-5).Left(-5).Right(-5).Bottom(-5).Radius(17).Border(2, l.pal.Accent)
			}
		})
		lbl := ui.Text(c, name).FontSize(12.5).TextColor(pal.TextMuted).TextAlign(ui.Center).SingleLine().Ellipsis("…")
		if sel {
			lbl.TextColor(pal.Text).FontWeight(600)
		}
	})
}

// --- Terminal ---

func fontLabel(family string) string {
	if family == "" {
		return locales.FontSystem()
	}
	return family
}

// monoFamilies are the monospaced families the system has, asked once.
var monoFamilies = sync.OnceValue(func() []string {
	var out []string
	for _, f := range ui.FontFamilies() {
		if f.Monospaced && f.Name != "" {
			out = append(out, f.Name)
		}
	}
	return out
})

func (a *App) fontOptions() []string {
	out := append([]string{locales.FontSystem()}, monoFamilies()...)
	if f := a.state.FontFamily; f != "" && !slices.Contains(out, f) {
		out = append(out, f)
	}
	return out
}

// terminalPreview shows text as the terminals draw it.
func (a *App) terminalPreview(c *ui.Context, pal *palette) {
	light, dark := termThemes()
	th := light
	if pal.Dark {
		th = dark
	}
	font := a.state.FontFamily
	if font == "" {
		font = "monospace"
	}
	line := func(spans ...ui.Span) {
		for i := range spans {
			spans[i].Font, spans[i].Size, spans[i].Weight = font, float32(a.state.FontSize), 400
		}
		ui.RichText(c, spans...).LineHeight(1).SingleLine()
	}
	box := raised(ui.Column(c).Radius(12).Padding(16, 18).Gap(0).Background(th.Background), pal)
	box.Children(func() {
		// Nerd Fonts' icons: fonts without them show boxes, which is
		// worth knowing before picking one.
		line(ui.Span{Text: " ~/Progetti/SiC-tty ", Color: th.Palette[4]},
			ui.Span{Text: " main ", Color: th.Palette[5]},
			ui.Span{Text: "❯ ", Color: th.Palette[2]},
			ui.Span{Text: "distrobox enter fedora", Color: th.Foreground})
		line(ui.Span{Text: "modified:   ", Color: th.Foreground},
			ui.Span{Text: "view.go", Color: th.Palette[1]})
		line(ui.Span{Text: "func ", Color: th.Palette[5]},
			ui.Span{Text: "main", Color: th.Palette[4]},
			ui.Span{Text: "() { x := a != b && c >= d => ok }", Color: th.Foreground})
		ui.Row(c).Gap(4).Margin(10, 0, 0, 0).Children(func() {
			for i := range 16 {
				ui.Box(c).Size(16, 10).Radius(3).Background(th.Palette[i])
			}
		})
	})
}

func (a *App) terminalPage(c *ui.Context, pal *palette) {
	a.terminalPreview(c, pal)
	a.sessionSection(c, pal)
	settingsGroup(c, pal, "", "", func() {
		settingRow(c, pal, locales.SetFontFamily(), "", func() {
			cb := ui.Combobox(c.Key("font-"+a.state.Language), &a.fontPick, a.fontOptions()).
				Width(240).Label(locales.SetFontFamily())
			if cb.Changed() {
				a.state.FontFamily = ""
				if a.fontPick != locales.FontSystem() {
					a.state.FontFamily = a.fontPick
				}
			}
		})
		settingRow(c, pal, locales.SetFontSize(), "", func() {
			ui.Text(c, strconv.FormatFloat(a.state.FontSize, 'f', -1, 64)).FontSize(13).FontFeatures("tnum").TextColor(pal.Text)
			ui.Stepper(c, &a.state.FontSize, 8, 36, 0.5).Label(locales.SetFontSize())
		})
		if p, err := konsoleProfile(); err == nil && p.FontFamily != "" {
			settingRow(c, pal, locales.SetKonsoleFont(), locales.SetKonsoleFontDetail(p.FontFamily, strconv.FormatFloat(p.FontSize, 'f', -1, 64), p.Name), func() {
				if button(c, "konsole-font", locales.ActionUse(), "", false, pal) {
					a.state.FontFamily = p.FontFamily
					if p.FontSize > 0 {
						a.state.FontSize = p.FontSize
					}
					a.fontPick = fontLabel(p.FontFamily)
				}
			})
		}
		settingRow(c, pal, locales.SetCursor(), "", func() {
			segmented(c, "cursor", &a.state.Cursor,
				[]string{"block", "bar", "underline"},
				[]string{locales.CursorBlock(), locales.CursorBar(), locales.CursorUnderline()})
		})
		settingRow(c, pal, locales.SetCursorBlink(), "", func() {
			on := !a.state.NoBlink
			if toggle(c.Key("blink"), &on, pal).Changed() {
				a.state.NoBlink = !on
			}
		})
	})
	settingsGroup(c, pal, locales.GroupShortcuts(), "", func() {
		for _, s := range [][2]string{
			{locales.ShortcutNewTab(), "Ctrl+Shift+T"},
			{locales.ShortcutCloseTab(), "Ctrl+Shift+W"},
			{locales.ShortcutNextTab(), "Ctrl+PgDown · Ctrl+Tab"},
			{locales.ShortcutPrevTab(), "Ctrl+PgUp · Ctrl+Shift+Tab"},
			{locales.ShortcutMoveTab(), "Ctrl+Shift+PgUp/PgDown"},
			{locales.ShortcutGoTab(), "Alt+1…9"},
			{locales.ShortcutSidebar(), "Ctrl+Shift+B"},
		} {
			settingRow(c, pal, s[0], "", func() {
				ui.Text(c, s[1]).FontSize(12.5).Font("monospace").TextColor(pal.TextMuted)
			})
		}
	})
}

// shells are the login shells /etc/shells lists, a program once: on
// systems where /bin is /usr/bin, by their /usr/bin path.
var shells = sync.OnceValue(func() []string {
	data, err := os.ReadFile("/etc/shells")
	if err != nil {
		return nil
	}
	var out []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		dir, err := filepath.EvalSymlinks(filepath.Dir(line))
		if err != nil {
			continue
		}
		path := filepath.Join(dir, filepath.Base(line))
		if fi, err := os.Stat(path); err != nil || fi.IsDir() || slices.Contains(out, path) {
			continue
		}
		out = append(out, path)
	}
	return out
})

// userShell is the name of the shell a tab runs by default.
func userShell() string {
	if sh := os.Getenv("SHELL"); sh != "" {
		return filepath.Base(sh)
	}
	return "sh"
}

// sessionSection chooses what a tab runs: the shell, and the Konsole
// profile whose colors and font SiC-tty follows.
func (a *App) sessionSection(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, locales.GroupSession(), "", func() {
		labels := append([]string{locales.ShellDefault(userShell())}, shells()...)
		if a.state.Shell != "" && !slices.Contains(labels, a.state.Shell) {
			labels = append(labels, a.state.Shell)
		}
		if !slices.Contains(labels, a.shellPick) {
			a.shellPick = labels[0]
			if a.state.Shell != "" {
				a.shellPick = a.state.Shell
			}
		}
		settingRow(c, pal, locales.SetShell(), locales.SetShellDetail(), func() {
			if ui.Select(c.Key("shell-"+a.state.Language), &a.shellPick, labels).Width(240).
				Label(locales.SetShell()).Changed() {
				a.state.Shell = ""
				if a.shellPick != labels[0] {
					a.state.Shell = a.shellPick
				}
			}
		})
		if len(a.profiles) == 0 {
			return
		}
		def := "Konsole"
		if name, err := konsole.DefaultProfileName(); err == nil {
			def = name
			for _, p := range a.profiles {
				if p.File == name {
					def = p.Name
				}
			}
		}
		labels = []string{locales.ProfileDefault(def)}
		files := []string{""}
		for _, p := range a.profiles {
			labels = append(labels, p.Name)
			files = append(files, p.File)
		}
		if i := slices.Index(labels, a.profilePick); i < 0 || files[i] != a.state.KonsoleProfile {
			a.profilePick = labels[0]
			if i := slices.Index(files, a.state.KonsoleProfile); i > 0 {
				a.profilePick = labels[i]
			}
		}
		settingRow(c, pal, locales.SetProfile(), locales.SetProfileDetail(), func() {
			if ui.Select(c.Key("profile-"+a.state.Language), &a.profilePick, labels).Width(240).
				Label(locales.SetProfile()).Changed() {
				if i := slices.Index(labels, a.profilePick); i >= 0 {
					a.state.KonsoleProfile = files[i]
				}
			}
		})
	})
}

// --- About ---

func (a *App) aboutPage(c *ui.Context, pal *palette) {
	ui.Column(c).Gap(10).AlignItems(ui.Center).Padding(24, 0).Children(func() {
		ui.Image(c, appIconImage()).Size(64, 64).Label("SiC-tty")
		ui.Text(c, "SiC-tty").FontSize(19).FontWeight(650).TextColor(pal.Text)
		ui.Text(c, locales.AboutTagline()).FontSize(13).TextColor(pal.TextMuted)
		ui.Text(c, mygo.App.Version()).FontSize(12).TextColor(pal.TextFaint)
	})
	settingsGroup(c, pal, locales.AboutCredits(), "", func() {
		creditRow(c, pal, "sshgo", locales.AboutCreditSshgo(), "github.com/rzh0504/sshgo")
		creditRow(c, pal, "MyGo", locales.AboutCreditMygo(), "github.com/egoist/mygo")
		creditRow(c, pal, "Ghostty", locales.AboutCreditGhostty(), "github.com/ghostty-org/ghostty")
		creditRow(c, pal, "distrobox", locales.AboutCreditDistrobox(), "github.com/89luca89/distrobox")
		creditRow(c, pal, "Dashboard Icons", locales.AboutCreditIcons(), "github.com/homarr-labs/dashboard-icons")
	})
}

func creditRow(c *ui.Context, pal *palette, name, license, repo string) {
	settingRow(c, pal, name, license, func() {
		ui.Link(c, repo, "https://"+repo).FontSize(12.5)
	})
}

// --- Applying ---

// applySettings makes what the settings window changed the app's, each
// change applied where it reaches.
func (a *App) applySettings() {
	now := valuesOf(a.state)
	old := a.applied
	if now == old {
		return
	}
	a.applied = now
	a.saveState()

	if old.konsoleProfile != now.konsoleProfile {
		konsoleProfileName = now.konsoleProfile
		forgetExternalThemes()
	}
	if old.theme != now.theme || (old.konsoleProfile != now.konsoleProfile && now.theme == themeKonsoleDefault) {
		setLooks(now.theme)
		light, dark := termThemes()
		for _, t := range a.tabs {
			if t.term != nil {
				t.term.SetTheme(light, dark)
			}
		}
		mygo.Theme.SetSource(a.themeSource())
	}
	if old.fontFamily != now.fontFamily || old.fontSize != now.fontSize {
		font := a.termFont()
		for _, t := range a.tabs {
			if t.term != nil {
				t.term.SetFont(font)
			}
		}
	}
	if old.cursor != now.cursor || old.noBlink != now.noBlink {
		seq := []byte(cursorSequence(now.cursor, now.noBlink))
		for _, t := range a.tabs {
			if t.term != nil {
				t.term.Feed(seq)
			}
		}
	}
	if old.appearance != now.appearance {
		mygo.Theme.SetSource(a.themeSource())
	}
	if old.noVibrancy != now.noVibrancy {
		a.applyVibrancy()
	}
	if old.opacity != now.opacity {
		a.applyOpacity()
	}
	if old.language != now.language {
		mygo.App.SetLocale(localeTag(now.language))
	}
	if old.closeBehavior != now.closeBehavior {
		a.applyCloseBehavior()
	}
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.setWin != nil {
		a.setWin.Invalidate()
	}
}

func cursorSequence(style string, noBlink bool) string {
	n := 1 // a blinking block
	switch style {
	case "bar":
		n = 5
	case "underline":
		n = 3
	}
	if noBlink {
		n++
	}
	return "\x1b[" + strconv.Itoa(n) + " q"
}
