package main

// SiC-tty's windows are kiriGO's (libchiyuki): Kirigami's
// application window, with the global drawer as the sidebar and a row of
// pages, in the style the user chose for libchiyuki's apps (Breeze,
// Darkly, Aurora…), translucent where that style is.
//
// The main window's drawer holds the tabs, the SSH hosts and the
// distroboxes, each with its context menu; its one page is the selected
// tab's terminal, bare, under a header with the tab's name and the "+".

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"

	"sictty/internal/distrobox"
	"sictty/internal/store"
	"sictty/locales"
)

// newMainWindow makes the main window, a kiriGO app.
func (a *App) newMainWindow() *mygo.Window {
	return a.mainApp().NewWindow(mygo.WindowOptions{
		Title:     "SiC-tty",
		Width:     1100,
		Height:    720,
		MinWidth:  560,
		MinHeight: 380,
		StateKey:  "main",
	})
}

// mainApp is the main window's kiriGO app.
func (a *App) mainApp() *kirigo.App {
	k := &kirigo.App{Title: "SiC-tty", AppID: store.Edition}
	// The collapse button goes at the top, after the window's buttons of
	// KWin's layout, which stay there while the sidebar is collapsed to
	// its icons: then as wide as they are. It is the logo, the terminal's
	// icon, as in libchiyuki's apps, and the app's menu is at the start of the page's
	// header, the hamburger of libchiyuki's apps. The sidebar is as wide
	// as kiriGO's.
	k.Sidebar = kirigo.Sidebar{
		Collapsible: true, ToggleAt: kirigo.ToggleLogo,
		LogoIcons: []string{"utilities-terminal"}, Logo: terminalIcon,
		KeepButtons: true, Collapsed: a.state.SidebarHidden, Footer: a.drawerFooter,
	}
	k.MenuAtStart = true
	a.kpage = &kirigo.Page{Key: "terminal", Bare: true, Content: a.terminalView}
	k.Pages.ReplaceAll(a.kpage)
	k.Frame = a.mainFrame
	k.Overlay = func(c *ui.Context) { a.dialogs(c, paletteFor(c)) }
	k.Menu = a.buildMenu()
	k.Settings = a.settingsWindow()
	a.kmain, a.kCollapsed = k, a.state.SidebarHidden
	return k
}

// mainFrame sets the drawer and the page for what the window shows now.
func (a *App) mainFrame(c *ui.Context) {
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.shortcuts(c)
	k := a.kmain
	// The sidebar collapses to its icons where Ctrl+Shift+B, the View menu
	// or its own button asks.
	switch {
	case a.state.SidebarHidden != a.kCollapsed:
		k.Sidebar.Collapsed = a.state.SidebarHidden
	case k.Sidebar.Collapsed != a.state.SidebarHidden:
		a.state.SidebarHidden = k.Sidebar.Collapsed
		a.saveState()
		a.updateSidebarMenu()
	}
	a.kCollapsed = a.state.SidebarHidden
	k.Drawer = a.drawerActions()
	a.refreshMenu()

	pg := a.kpage
	// The terminal's background under the header too, one surface: as
	// opaque as the style's page and the terminal over it would be, so that
	// the text reads on the glass.
	op := k.Opacity()
	pg.Background = paletteFor(c).Card.Alpha(1 - (1-op)*(1-op))
	pg.Title = "SiC-tty"
	pg.Actions = pg.Actions[:0]
	if t := a.selectedTab(); t != nil {
		pg.Title = a.tabName(t)
		if t.exited && t.label == "" {
			pg.Actions = append(pg.Actions, kirigo.Action{Text: locales.ActionRestart(), Icon: "view-refresh", Do: func() { a.restartTab(t) }})
		}
	}
	pg.Actions = append(pg.Actions, kirigo.Action{Text: locales.ActionNewTab(), Icon: "list-add", Menu: a.newTabMenu})
}

// drawerActions are the drawer's entries: the tabs, the SSH hosts and the
// distroboxes, under their sections' titles.
// drawerActions are the drawer's entries, tabs, hosts and boxes, one
// after the other as kiriGO spaces them, each one line high as kiriGO's
// plain entries. New tabs, hosts and boxes come from the page's "+"
// (newTabMenu).
func (a *App) drawerActions() []kirigo.Action {
	var acts []kirigo.Action
	for i, t := range a.tabs {
		acts = append(acts, kirigo.Action{
			Key:     "tab-" + itoa(t.id),
			Text:    a.tabName(t),
			Icon:    "utilities-terminal",
			SVG:     a.tabSVG(t),
			Checked: i == a.sel,
			Do:      func() { a.selectTab(i) },
			Menu:    func(m *ui.Menu) { a.tabMenu(m, t) },
		})
	}
	for _, h := range a.state.Hosts {
		acts = append(acts, kirigo.Action{
			Key: "host-" + h.ID, Text: h.Name,
			SVG:  osKindByID(h.OS).icon(),
			Do:   func() { a.openHost(h.ID) },
			Menu: func(m *ui.Menu) { a.hostMenu(m, h) },
		})
	}
	if !distrobox.Available() {
		return acts
	}
	// The running distroboxes first, then the stopped ones, each in their
	// order; these in one entry that opens and closes, where the settings
	// ask.
	var running, stopped []distrobox.Box
	for _, b := range a.boxes {
		if b.Running() {
			running = append(running, b)
		} else {
			stopped = append(stopped, b)
		}
	}
	box := func(b distrobox.Box) kirigo.Action {
		return kirigo.Action{
			Key: "box-" + b.Name, Text: b.Name,
			SVG:  a.boxMark(b),
			Do:   func() { a.openBox(b.Name) },
			Menu: func(m *ui.Menu) { a.boxMenu(m, b) },
		}
	}
	for _, b := range running {
		acts = append(acts, box(b))
	}
	if a.state.GroupStoppedBoxes && len(stopped) > 0 {
		acts = append(acts, kirigo.Action{
			Key: "stopped-boxes", Text: locales.SidebarStoppedBoxes(len(stopped)),
			SVG: underlined("stopped", []byte(stoppedBoxSVG), a.kmain.Palette().Accent.Alpha(0.4)),
			Do: func() {
				a.state.StoppedBoxesOpen = !a.state.StoppedBoxesOpen
				a.saveState()
			},
		})
		if !a.state.StoppedBoxesOpen {
			return acts
		}
	}
	for _, b := range stopped {
		acts = append(acts, box(b))
	}
	return acts
}

// tabSVG is the system's logo of an SSH or distrobox tab, nil for the
// others, which show the theme's terminal.
func (a *App) tabSVG(t *tab) *ui.SVG {
	if t.label != "" {
		return nil
	}
	if h, ok := a.tabHost(t); ok {
		return osKindByID(h.OS).icon()
	}
	if t.spec.Kind == store.KindBox {
		b, _ := a.box(t.spec.Box)
		return boxSVG(b)
	}
	return nil
}

// boxSVG is a distrobox's system logo, or the cube.
func boxSVG(b distrobox.Box) *ui.SVG {
	if k := osKindByID(b.OS()); k.svg != nil {
		return k.svg
	}
	return boxIcon
}

// boxMark is a distrobox's icon in the sidebar, underlined in the color of
// its state: Plasma's highlight where it runs, and where it is stopped the
// highlight passive, faded as Plasma fades an inactive window's. (A
// scheme's inactive selection, Colors:Selection BackgroundAlternate, is
// often the active one, as matugen's.)
func (a *App) boxMark(b distrobox.Box) *ui.SVG {
	line := a.kmain.Palette().Accent.Alpha(1)
	if !b.Running() {
		line = line.Alpha(0.4)
	}
	var src []byte
	if k := osKindByID(b.OS()); k.src != nil {
		src = k.src
	}
	return underlined(b.OS(), src, line)
}

// underlinedIcons are the underlined icons made, by system, source and color.
var underlinedIcons = map[string]*ui.SVG{}

// underlined is an icon made smaller over a rounded line of color: the
// SVG src, nil for boxIcon. id names src, for the cache.
func underlined(id string, src []byte, line ui.Color) *ui.SVG {
	color := fmt.Sprintf("#%02x%02x%02x", line.R, line.G, line.B)
	key := id + " " + color
	if svg, ok := underlinedIcons[key]; ok {
		return svg
	}
	inner := `<svg x="1.5" y="0" width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` + boxShapes + `</svg>`
	if src != nil {
		inner = nestedSVG(string(src), 1.5, 0, 13, 13)
	}
	opacity := float32(line.A) / 255
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">` + inner +
		fmt.Sprintf(`<rect x="2" y="13.8" width="12" height="2.2" rx="1.1" fill="%s" fill-opacity="%.2f"/></svg>`, color, opacity)))
	if err != nil {
		svg = boxIcon
	}
	underlinedIcons[key] = svg
	return svg
}

// nestedSVG is a whole SVG as an element of another, at x, y, w by h: its
// prolog and its own size left out, its viewBox kept.
func nestedSVG(src string, x, y, w, h float32) string {
	if i := strings.Index(src, "<svg"); i >= 0 {
		src = src[i:]
	}
	end := strings.Index(src, ">")
	if end < 0 {
		return ""
	}
	head := src[:end]
	if !strings.Contains(head, "viewBox") {
		// A size alone is the viewBox, as for Fedora's.
		size := map[string]string{}
		for _, m := range svgAttr.FindAllStringSubmatch(head, -1) {
			size[m[1]] = m[2]
		}
		if size["width"] != "" && size["height"] != "" {
			head += ` viewBox="0 0 ` + strings.TrimSuffix(size["width"], "px") + " " + strings.TrimSuffix(size["height"], "px") + `"`
		}
	}
	head = svgAttr.ReplaceAllString(head, "")
	return fmt.Sprintf(`<svg x="%g" y="%g" width="%g" height="%g"`, x, y, w, h) + head[len("<svg"):] + src[end:]
}

// svgAttr is the place and size attributes of an SVG's root.
var svgAttr = regexp.MustCompile(`\s(width|height|x|y)="([^"]*)"`)

// headButton is the side of the drawer header's buttons.
const headButton = 30

// headButton is a quiet button of the drawer with the theme's icon, else
// SiC-tty's own, in Plasma's text color.
func (a *App) headButton(c *ui.Context, key, icon string, own *ui.SVG, label string) ui.Element {
	p := a.kmain.Palette()
	b := ui.ButtonBase(c.Key(key)).Size(headButton, headButton).Radius(6).Center().Shrink(0).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b.Background(p.Text.Alpha(0.16))
	case b.Hovered():
		b.Background(p.Text.Alpha(0.1))
	}
	b.Children(func() {
		svg := kirigo.Icon(icon, 16)
		if svg == nil {
			svg = own
		}
		if svg != nil {
			ui.Icon(c, svg).Size(16, 16).TextColor(p.Text)
		}
	})
	return b
}

// drawerFooter is the drawer's bottom: the settings, and how many tabs.
func (a *App) drawerFooter(c *ui.Context, collapsed bool) {
	p := a.kmain.Palette()
	// The settings' button sits under the entries' icons, centered on
	// them, and alone in the middle of the collapsed sidebar.
	row := func() ui.Element {
		r := ui.Row(c).AlignItems(ui.Center).Gap(kirigo.DefaultUnits.SmallSpacing).Height(headButton)
		if collapsed {
			r.Justify(ui.Center).FillWidth()
		}
		return r
	}
	// The distroboxes' refresh, just above the settings.
	if distrobox.Available() {
		row().Children(func() {
			if a.headButton(c, "refresh-boxes", "view-refresh", nil, locales.ActionRefresh()).Clicked() {
				a.refreshBoxes()
			}
		})
	}
	row().Children(func() {
		if a.headButton(c, "settings", "configure", gearIcon, locales.ActionSettings()).Clicked() {
			a.openSettings()
		}
		if !collapsed {
			ui.Spacer(c)
			ui.Text(c, locales.SidebarTabCount(len(a.tabs))).FontSize(12).TextColor(p.Text.Alpha(0.7)).SingleLine().Padding(0, kirigo.DefaultUnits.SmallSpacing)
		}
	})
}

// terminalView is the page's content: the selected tab, on the page's
// background, the terminal's (mainFrame).
func (a *App) terminalView(c *ui.Context, pc *kirigo.PageContext) {
	pal := paletteFor(c)
	ui.Column(c.Key("terminal-page")).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		a.cardBody(c, pal)
	})
}

// The settings window is kiriGO's (settingsWindow): SiC-tty's sections are
// kiriGO's form, the rows that settingsGroup and settingRow add
// (settingsForm).

// settingsForm is the form the settings' page is building, nil outside it;
// settingsMuted the color of its rows' details, Plasma's text, fainter.
var (
	settingsForm  *kirigo.Form
	settingsMuted ui.Color
)

// settingsWindow is SiC-tty's settings in kiriGO's own window: Generale,
// then kiriGO's Aspetto (style, language, window buttons, transparency,
// the window's colors, as chiyukiappsrc has them for SiC-tty) with the
// terminal's colors after it, then Terminale, and Informazioni last. The
// sidebar's foot keeps SiC-tty's own button.
func (a *App) settingsWindow() *kirigo.Settings {
	s := &kirigo.Settings{NoSidebarEntry: true, Width: 920, Height: 680, Appearance: a.appearanceRows}
	a.localizeSettings(s)
	return s
}

// localizeSettings sets the settings' sections and About page in the
// language shown: again when it changes.
func (a *App) localizeSettings(s *kirigo.Settings) {
	s.Sections = []kirigo.SettingsSection{
		{Key: "general", Title: locales.PageGeneral(), Icon: "preferences-system", Content: a.settingsSection(a.generalPage)},
		{Key: "terminal", Title: locales.PageTerminal(), Icon: "utilities-terminal", Content: a.settingsSection(a.terminalPage)},
	}
	s.About = kirigo.About{
		Image:   appIconImage(),
		Name:    "SiC-tty",
		Tagline: locales.AboutTagline(),
		Website: "https://github.com/Kasull-454/SiC-tty",
		Credits: []kirigo.Credit{
			{Name: "sshgo", What: locales.AboutCreditSshgo(), URL: "https://github.com/rzh0504/sshgo"},
			{Name: "Ghostty", What: locales.AboutCreditGhostty(), URL: "https://github.com/ghostty-org/ghostty"},
			{Name: "distrobox", What: locales.AboutCreditDistrobox(), URL: "https://github.com/89luca89/distrobox"},
			{Name: "Dashboard Icons", What: locales.AboutCreditIcons(), URL: "https://github.com/homarr-labs/dashboard-icons"},
		},
	}
}

// settingsSection is a section of SiC-tty's own, in kiriGO's form: the rows
// settingsGroup and settingRow add (settingsForm); what it changed applies
// at once.
func (a *App) settingsSection(page func(c *ui.Context, pal *palette)) func(*ui.Context, *kirigo.PageContext) {
	return func(c *ui.Context, pc *kirigo.PageContext) {
		pal := paletteFor(c)
		kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
			settingsForm, settingsMuted = f, pc.Palette.Text.Alpha(0.65)
			defer func() { settingsForm = nil }()
			page(c, pal)
		})
		a.applySettings()
	}
}
