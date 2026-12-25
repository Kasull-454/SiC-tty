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
	// KWin's layout (its menu), which stay there while the sidebar is
	// collapsed to its icons: then as wide as they are (drawerHeader).
	k.Sidebar = kirigo.Sidebar{
		Collapsible: true, NoToggle: true, KeepButtons: true, Collapsed: a.state.SidebarHidden,
		Header: a.drawerHeader, Footer: a.drawerFooter,
	}
	k.DrawerWidth = a.sidebarWidth() / kirigo.DefaultUnits.GridUnit
	a.kpage = &kirigo.Page{Key: "terminal", Bare: true, Content: a.terminalView}
	k.Pages.ReplaceAll(a.kpage)
	k.Frame = a.mainFrame
	k.Overlay = func(c *ui.Context) { a.dialogs(c, paletteFor(c)) }
	k.Menu = a.buildMenu()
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
func (a *App) drawerActions() []kirigo.Action {
	acts := []kirigo.Action{{
		Key: "h-tabs", Text: locales.SidebarTabs(), Heading: true,
		Icon: "list-add", Subtitle: locales.ActionNewTab(), Do: a.openTabHere,
	}}
	for i, t := range a.tabs {
		acts = append(acts, kirigo.Action{
			Key:      "tab-" + itoa(t.id),
			Text:     a.tabName(t),
			Subtitle: a.tabSubtitle(t),
			Icon:     "utilities-terminal",
			SVG:      a.tabSVG(t),
			Checked:  i == a.sel,
			Do:       func() { a.selectTab(i) },
			Menu:     func(m *ui.Menu) { a.tabMenu(m, t) },
		})
	}
	acts = append(acts, kirigo.Action{
		Key: "h-hosts", Text: locales.SidebarHosts(), Heading: true,
		Icon: "list-add", Subtitle: locales.ActionAddHost(), Do: func() { a.openEditor("") },
	})
	for _, h := range a.state.Hosts {
		sub := h.Address()
		open, connected := a.hostTabs(h.ID)
		if connected > 0 {
			sub = locales.StatusConnected() + " · " + sub
		}
		if open > 0 {
			sub += " · " + locales.BoxTabs(open)
		}
		acts = append(acts, kirigo.Action{
			Key: "host-" + h.ID, Text: h.Name, Subtitle: sub,
			SVG:  osKindByID(h.OS).icon(),
			Do:   func() { a.openHost(h.ID) },
			Menu: func(m *ui.Menu) { a.hostMenu(m, h) },
		})
	}
	if !distrobox.Available() {
		return acts
	}
	acts = append(acts, kirigo.Action{
		Key: "h-boxes", Text: locales.SidebarBoxes(), Heading: true,
		Icon: "list-add", Subtitle: locales.ActionCreateBox(), Do: a.openCreateBox,
		Menu: func(m *ui.Menu) {
			it := m.Item(locales.ActionRefresh())
			menuIcon(it, "view-refresh")
			if it.Chosen() {
				a.refreshBoxes()
			}
		},
	})
	for _, b := range a.boxes {
		acts = append(acts, kirigo.Action{
			Key: "box-" + b.Name, Text: b.Name, Subtitle: a.boxStatus(b),
			SVG:  boxSVG(b),
			Do:   func() { a.openBox(b.Name) },
			Menu: func(m *ui.Menu) { a.boxMenu(m, b) },
		})
	}
	return acts
}

// tabSubtitle is the line under a tab's name: what went wrong, else its
// folder, else where its SSH connection stands.
func (a *App) tabSubtitle(t *tab) string {
	if t.err != "" {
		return t.err
	}
	if dir := tabDir(t); dir != "" {
		return dir
	}
	if t.spec.Kind == store.KindSSH && t.label == "" {
		return a.sshStatus(t)
	}
	return ""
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

// boxStatus is the line under a distrobox's name.
func (a *App) boxStatus(b distrobox.Box) string {
	status := locales.BoxStopped()
	_, starting := a.boxStarting[b.Name]
	switch {
	case b.Running():
		status = locales.BoxRunning()
	case starting:
		status = locales.BoxStarting()
	}
	if n := a.boxTabs(b.Name); n > 0 {
		status += " · " + locales.BoxTabs(n)
	}
	return status
}

// headButton is the side of the drawer header's buttons.
const headButton = 30

// drawerHeader is the drawer's top, after the window's buttons of the
// left side: the button that collapses the sidebar to its icons, or
// expands it.
func (a *App) drawerHeader(c *ui.Context, collapsed bool) {
	icon, label := "sidebar-collapse", locales.ToggleHideSidebar()
	if collapsed {
		icon, label = "sidebar-expand", locales.ToggleShowSidebar()
	}
	if a.headButton(c, "toggle-sidebar", icon, sidebarIcon, label).Clicked() {
		a.kmain.Sidebar.Toggle()
	}
}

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
		ui.Icon(c, svg).Size(16, 16).TextColor(p.Text)
	})
	return b
}

// drawerFooter is the drawer's bottom: the settings, and how many tabs.
func (a *App) drawerFooter(c *ui.Context, collapsed bool) {
	p := a.kmain.Palette()
	// The settings' button sits under the entries' icons, centered on
	// them, and alone in the middle of the collapsed sidebar.
	row := ui.Row(c).AlignItems(ui.Center).Gap(kirigo.DefaultUnits.SmallSpacing).Height(headButton)
	if collapsed {
		row.Justify(ui.Center).FillWidth()
	}
	row.Children(func() {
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

// The settings window, a kiriGO app too: the drawer lists the settings'
// pages, and the page shows the one chosen as kiriGO's form, the rows that
// settingsGroup and settingRow add (settingsForm).

// settingsForm is the form the settings' page is building, nil outside it;
// settingsMuted the color of its rows' details, Plasma's text, fainter.
var (
	settingsForm  *kirigo.Form
	settingsMuted ui.Color
)

// settingsIcons are the theme's icons of the settings' pages.
var settingsIcons = map[string]string{
	"general":    "preferences-system",
	"appearance": "preferences-desktop-theme",
	"terminal":   "utilities-terminal",
	"about":      "help-about",
}

// newSettingsWindow makes the settings' window.
func (a *App) newSettingsWindow() *mygo.Window {
	k := &kirigo.App{Title: locales.SettingsTitle(), AppID: store.Edition}
	page := &kirigo.Page{Key: "settings", Content: a.settingsContent}
	k.Pages.ReplaceAll(page)
	k.Frame = func(c *ui.Context) {
		if a.toast != "" && a.win == nil {
			c.Toast(a.toast)
			a.toast = ""
		}
		cur := a.currentSettingsPage()
		k.Title = locales.SettingsTitle()
		page.Title = cur.title()
		k.Drawer = k.Drawer[:0]
		for _, p := range settingsPages {
			k.Drawer = append(k.Drawer, kirigo.Action{
				Key: p.id, Text: p.title(), Icon: settingsIcons[p.id], Checked: p.id == cur.id,
				Do: func() { a.ss.page = p.id },
			})
		}
	}
	k.Overlay = func(*ui.Context) { a.applySettings() }
	a.kset = k
	return k.NewWindow(mygo.WindowOptions{
		Title:     locales.SettingsTitle(),
		Width:     920,
		Height:    680,
		MinWidth:  560,
		MinHeight: 480,
		StateKey:  "settings",
	})
}

// settingsContent is the page of the settings chosen, as kiriGO's form.
func (a *App) settingsContent(c *ui.Context, pc *kirigo.PageContext) {
	pal := paletteFor(c)
	page := a.currentSettingsPage()
	kirigo.FormLayout(c.Key("form-"+page.id), pc, func(f *kirigo.Form) {
		settingsForm, settingsMuted = f, pc.Palette.Text.Alpha(0.65)
		defer func() { settingsForm = nil }()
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
}
