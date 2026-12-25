package main

import (
	"math"
	"slices"
	"time"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"sictty/internal/distrobox"
	"sictty/internal/store"
	"sictty/locales"
)

const (
	// barMid is the line the title bar's contents center on.
	barMid  = 30
	topBar  = 2 * barMid
	headerH = 2 * (barMid - cardGap)
	cardGap = 8
	// cardRadius rounds the card, and on Linux the window's corners too.
	cardRadius = 14
	rowH2      = 46
	rowH1      = 34
	// rowInset is where a sidebar row's text starts.
	rowInset = 10
)

// sidebarInset is how far the sidebar, over the terminal, keeps from the
// window's edges.
const sidebarInset = 6

var sidebarMotion = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(0.25, 1, 0.5, 1)}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func (a *App) view(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(borderless(c, pal))
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.shortcuts(c)

	// The window is the terminal's card; the sidebar slides over it.
	win := windowBody(c, pal, !a.winSquare, a.windowAlpha(a.winGlass))
	progress := win.AnimateTo("sidebar", b2f(!a.state.SidebarHidden), sidebarMotion)
	win.Children(func() {
		// A pinned sidebar pushes the terminal aside; the card's color
		// stays under it.
		ui.Column(c.Key("card")).Grow(1).MinHeight(0).Padding(0, 0, 0, a.pinnedRoom(progress)).Children(func() {
			a.card(c, pal)
		})
		if progress > 0.002 {
			a.sidebarOverlay(c, pal, progress)
		}
	})
	a.dialogs(c, pal)
}

// windowBody is the element that fills a window with the card's color:
// rounded as the card where the view draws the window's shape.
func windowBody(c *ui.Context, pal *palette, rounded bool, alpha float32) ui.Element {
	// A glass window is transparent: the card draws it, at the settings'
	// opacity, rounded unless the window is maximized. Another is opaque.
	if !roundsWindows() {
		c.Root().Background(pal.Card)
		return ui.Column(c).Fill().Background(pal.Card)
	}
	c.Root().Background(ui.Transparent)
	win := ui.Column(c).Fill().Background(pal.Card.Alpha(alpha))
	if rounded {
		win.Radius(cardRadius).Clip()
	}
	return win
}

// sidebarOverlay is the sidebar over the terminal, slid in by progress, with
// a veil over the rest that closes it.
func (a *App) sidebarOverlay(c *ui.Context, pal *palette, progress float32) {
	w := a.sidebarWidth()
	if !a.state.SidebarPinned {
		// Pinned, the sidebar stays beside the terminal: no veil closes it.
		veil := ui.Box(c.Key("sidebar-veil")).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(pal.Overlay).Opacity(0.55 * progress)
		if veil.Clicked() && !a.state.SidebarHidden {
			a.hideSidebar()
		}
	}
	x := float32(math.Round(float64(sidebarInset - (1-progress)*(w+2*sidebarInset))))
	panel := ui.Column(c.Key("sidebar-panel")).Absolute().Left(x).Top(sidebarInset).Bottom(sidebarInset).Width(w).
		Radius(cardRadius - sidebarInset).Clip()
	panel.LinearGradient(lookFor(c).base)
	floating(panel, pal)
	panel.Children(func() { a.sidebar(c, pal) })
	a.resizeHandle(c, x+w)
}

// hideSidebar closes the sidebar, if it is open and not pinned: choosing
// a tab, or Escape, leave a pinned sidebar open.
func (a *App) hideSidebar() {
	if !a.state.SidebarHidden && !a.state.SidebarPinned {
		a.toggleSidebar()
	}
}

// resizeHandle is the sidebar's edge, which a drag moves.
func (a *App) resizeHandle(c *ui.Context, at float32) {
	h := ui.Box(c.Key("resize")).Absolute().Left(at - 4).Top(0).Bottom(0).Width(9).Cursor(ui.CursorResizeColumn).KeepFocus()
	if dx, _, ok := h.Dragged(); ok {
		if a.sidebarDrag == 0 {
			a.sidebarDrag = a.sidebarWidth()
		}
		a.sidebarDrag += dx
		a.state.SidebarWidth = float32(math.Round(float64(min(max(a.sidebarDrag, minSidebar), maxSidebar))))
	} else if a.sidebarDrag != 0 && !h.Pressed() {
		a.sidebarDrag = 0
		a.saveState()
	}
	if h.DoubleClicked() {
		a.state.SidebarWidth = defaultSidebar
		a.saveState()
	}
}

func (a *App) sidebar(c *ui.Context, pal *palette) {
	// Its buttons sit where the header's are, under them, after the
	// window's buttons of the left side.
	bar := a.bar(pal, a.win)
	ui.Row(c).Height(headerH-2*sidebarInset).Shrink(0).AlignItems(ui.Center).Padding(0, 10, 0, bar.LeftPad(headerLead)-sidebarInset).Gap(2).Children(func() {
		bar.Left(c)
		a.leadButtons(c, pal, "sidebar", true)
		a.pinButton(c, pal)
		ui.Spacer(c)
		a.newTabButton(c, pal, "sidebar-new-tab")
	})
	ui.Scroll(c.Key("side")).Grow(1).MinHeight(0).Padding(0, 10, 12, 10).DragWindow().Children(func() {
		sectionTitle(c, pal, locales.SidebarTabs(), nil)
		if len(a.tabs) == 0 {
			ui.Text(c, locales.SidebarNoTabs()).FontSize(12.5).TextColor(pal.TextFaint).Padding(4, 10, 8, 10)
		}
		// A copy: a tab's close button closes it while the rows are drawn,
		// and the rows after it must not shift under the loop.
		for i, t := range slices.Clone(a.tabs) {
			a.tabRow(c, pal, i, t)
		}
		ui.Box(c).Height(12)
		a.hostSection(c, pal)
		if distrobox.Available() {
			ui.Box(c).Height(12)
			a.boxSection(c, pal)
		}
	})
	a.sidebarFooter(c, pal)
}

// sectionTitle heads a part of the sidebar, with its buttons at the end.
func sectionTitle(c *ui.Context, pal *palette, title string, buttons func()) {
	ui.Row(c).Height(30).Shrink(0).Padding(0, 2, 0, 10).Gap(4).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.TextMuted).SingleLine()
		ui.Spacer(c)
		if buttons != nil {
			buttons()
		}
	})
}

// newTabButton is a "+" that opens a shell on the host on a click, and
// offers the boxes in its menu.
func (a *App) newTabButton(c *ui.Context, pal *palette, key string) {
	b := quietIconButton(c, key, plusIcon, locales.ActionNewTab(), pal).Tooltip(locales.ActionNewTabTip())
	b.PopoverMenuButton(func(m *ui.Menu) { a.newTabMenu(m) })
}

// newTabMenu lists where a new shell can run: the host, each box, and a
// new box.
func (a *App) newTabMenu(m *ui.Menu) {
	updateMenuLook(240)
	it := m.Item(locales.NewTabHost(a.placeName(&tab{spec: store.TabSpec{Kind: store.KindHost}}))).Shortcut(ui.Cmd|ui.Shift, ui.KeyT)
	menuIcon(it, "utilities-terminal")
	if it.Chosen() {
		a.openTab(store.TabSpec{Kind: store.KindHost})
	}
	if len(a.state.Hosts) > 0 {
		m.Separator()
	}
	for _, h := range a.state.Hosts {
		if m.Item(locales.NewTabRemote(h.Name)).Icon(osKindByID(h.OS).icon()).Chosen() {
			a.openHost(h.ID)
		}
	}
	it = m.Item(locales.ActionAddHost())
	menuIcon(it, "list-add")
	if it.Chosen() {
		a.openEditor("")
	}
	if !distrobox.Available() {
		return
	}
	if len(a.boxes) > 0 {
		m.Separator()
	}
	for _, b := range a.boxes {
		it := m.Item(locales.NewTabBox(b.Name))
		if k := osKindByID(b.OS()); k.svg != nil {
			it.Icon(k.svg)
		} else {
			menuIcon(it, "utilities-terminal")
		}
		if it.Chosen() {
			a.openBox(b.Name)
		}
	}
	m.Separator()
	it = m.Item(locales.ActionCreateBox())
	menuIcon(it, "list-add")
	if it.Chosen() {
		a.openCreateBox()
	}
}

func (a *App) tabRow(c *ui.Context, pal *palette, i int, t *tab) {
	selected := i == a.sel
	dir := tabDir(t)
	if dir == "" && t.spec.Kind == store.KindSSH && t.label == "" {
		dir = a.sshStatus(t)
	}
	h := float32(rowH2)
	if dir == "" && t.err == "" {
		h = rowH1
	}
	row := ui.Row(c.Key("tab-"+itoa(t.id))).Height(h).Padding(0, 4, 0, rowInset).Gap(9).AlignItems(ui.Center).Radius(8).
		Margin(0, 0, 1, 0).Cursor(ui.CursorPointer)
	hovered := row.Hovered()
	if pal.Dark {
		row.Border(1, ui.Transparent)
	}
	bg := ui.Transparent
	switch {
	case selected:
		bg = pal.RowSelected
		chosen(row, pal)
	case hovered:
		bg = pal.RowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (row.Pressed() || row.Clicked()) && !selected {
		a.selectTab(i)
	}
	if row.Clicked() {
		a.hideSidebar()
	}
	row.PopoverMenu(func(m *ui.Menu) { a.tabMenu(m, t) })
	row.Children(func() {
		a.tabGlyph(c, pal, t, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, a.tabName(t)).FontSize(13.5).TextColor(pal.Text).SingleLine().Ellipsis("…").MinWidth(0)
			switch {
			case t.err != "":
				fg := pal.Danger
				if t.exited && t.code == 0 {
					fg = pal.TextFaint
				}
				ui.Text(c, t.err).FontSize(11.5).TextColor(fg).SingleLine().Ellipsis("…").MinWidth(0)
			case dir != "":
				ui.Text(c, dir).FontSize(11.5).TextColor(pal.TextFaint).SingleLine().Ellipsis("…").MinWidth(0)
			}
		})
		if t.conn == connConnecting {
			ui.Spinner(c).Size(11, 11).Shrink(0)
		}
		if hovered || selected {
			b := quietIconButton(c, "close-tab-"+itoa(t.id), closeIcon, locales.ActionCloseTab(), pal).Size(24, 24)
			if b.Clicked() {
				a.closeTabID(t.id)
			}
		} else {
			ui.Box(c).Size(24, 24).Shrink(0)
		}
	})
}

// tabGlyph marks a tab by where it runs: a terminal on the host, the
// box's system for a distrobox.
func (a *App) tabGlyph(c *ui.Context, pal *palette, t *tab, size float32) ui.Element {
	if t.spec.Kind == store.KindBox && t.label == "" {
		return a.boxGlyph(c, pal, t.spec.Box, size)
	}
	if h, ok := a.tabHost(t); ok && t.label == "" {
		return a.hostGlyph(c, pal, h, size)
	}
	ic := ui.Icon(c, terminalIcon).Size(size, size).Shrink(0).TextColor(pal.TextMuted)
	if t.label != "" {
		ic.TextColor(pal.Accent)
	}
	return ic
}

// boxGlyph is a box's system icon, in its colors, or a cube in a color of
// its name for a system the image does not tell.
func (a *App) boxGlyph(c *ui.Context, pal *palette, name string, size float32) ui.Element {
	b, _ := a.box(name)
	k := osKindByID(b.OS())
	if k.svg != nil {
		return ui.Image(c, k.svg).Size(size, size).Shrink(0)
	}
	return ui.Icon(c, boxIcon).Size(size, size).Shrink(0).TextColor(hostColor(pal, name))
}

func (a *App) tabMenu(m *ui.Menu, t *tab) {
	updateMenuLook(240)
	i := a.tabIndex(t.id)
	if t.label == "" {
		it := m.Item(locales.ActionDuplicateTab())
		if i == a.sel {
			it.Shortcut(ui.Cmd|ui.Shift, ui.KeyT)
		}
		menuIcon(it, "tab-duplicate")
		if it.Chosen() {
			spec := t.spec
			if t.term != nil {
				spec.Dir = t.term.Dir()
			}
			a.openTab(spec)
		}
	}
	if t.exited && t.label == "" {
		it := m.Item(locales.ActionRestart())
		menuIcon(it, "view-refresh")
		if it.Chosen() {
			a.restartTab(t)
		}
	}
	m.Separator()
	it := m.Item(locales.ActionMoveUp()).Disabled(i <= 0)
	if i == a.sel {
		it.Shortcut(ui.Cmd|ui.Shift, ui.KeyPageUp)
	}
	menuIcon(it, "go-up")
	if it.Chosen() {
		a.moveTab(i, -1)
	}
	it = m.Item(locales.ActionMoveDown()).Disabled(i >= len(a.tabs)-1)
	if i == a.sel {
		it.Shortcut(ui.Cmd|ui.Shift, ui.KeyPageDown)
	}
	menuIcon(it, "go-down")
	if it.Chosen() {
		a.moveTab(i, 1)
	}
	m.Separator()
	it = m.Item(locales.ActionCloseTab())
	if i == a.sel {
		it.Shortcut(ui.Cmd|ui.Shift, ui.KeyW)
	}
	menuIcon(it, "tab-close")
	if it.Chosen() {
		a.closeTabID(t.id)
	}
}

// boxSection lists the distroboxes: a click opens a shell in one.
func (a *App) boxSection(c *ui.Context, pal *palette) {
	open := !a.boxesClosed
	sectionTitle(c, pal, locales.SidebarBoxes(), func() {
		if a.boxesLoading {
			ui.Spinner(c).Size(11, 11).Margin(0, 6, 0, 0)
		}
		iconButton(c, "refresh-boxes", retryIcon, locales.ActionRefresh(), pal, a.refreshBoxes)
		addButton(c, "create-box", locales.ActionCreateBox(), pal, a.openCreateBox)
		chev := chevronDownIcon
		if !open {
			chev = chevronRightIcon
		}
		iconButton(c, "fold-boxes", chev, locales.ActionFold(), pal, func() { a.boxesClosed = !a.boxesClosed })
	})
	if !open {
		return
	}
	switch {
	case a.boxErr != "":
		ui.Text(c, a.boxErr).FontSize(12).TextColor(pal.Danger).LineHeight(1.35).Padding(4, 10).Selectable()
	case !a.boxesLoaded:
	case len(a.boxes) == 0:
		ui.Text(c, locales.SidebarNoBoxes()).FontSize(12.5).TextColor(pal.TextFaint).Padding(4, 10)
	}
	for _, b := range a.boxes {
		a.boxRow(c, pal, b)
	}
}

func (a *App) boxRow(c *ui.Context, pal *palette, b distrobox.Box) {
	row := ui.Row(c.Key("box-"+b.Name)).Height(rowH2).Padding(0, 10, 0, rowInset).Gap(9).AlignItems(ui.Center).Radius(8).
		Margin(0, 0, 1, 0).Cursor(ui.CursorPointer).Tooltip(b.Image)
	bg := ui.Transparent
	if row.Hovered() {
		bg = pal.RowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if row.Clicked() {
		a.hideSidebar()
		a.openBox(b.Name)
	}
	row.PopoverMenu(func(m *ui.Menu) { a.boxMenu(m, b) })
	row.Children(func() {
		a.boxGlyph(c, pal, b.Name, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, b.Name).FontSize(13.5).TextColor(pal.Text).SingleLine().Ellipsis("…").MinWidth(0)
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
			ui.Text(c, status).FontSize(11.5).TextColor(pal.TextFaint).SingleLine().Ellipsis("…").MinWidth(0)
		})
		_, starting := a.boxStarting[b.Name]
		switch {
		case starting && !b.Running():
			ui.Spinner(c).Size(11, 11)
		case b.Running():
			ui.Box(c).Size(7, 7).Radius(3.5).Background(okColor(pal)).Shrink(0).Label(locales.BoxRunning())
		}
	})
}

func (a *App) boxMenu(m *ui.Menu, b distrobox.Box) {
	updateMenuLook(240)
	it := m.Item(locales.ActionOpenShell())
	menuIcon(it, "utilities-terminal")
	if it.Chosen() {
		a.openBox(b.Name)
	}
	if b.Running() {
		it := m.Item(locales.ActionStopBox())
		menuIcon(it, "media-playback-stop")
		if it.Chosen() {
			a.stopBox(b.Name)
		}
	}
	m.Separator()
	it = m.Item(locales.ActionRemoveBox())
	menuIcon(it, "edit-delete")
	if it.Chosen() {
		a.openRemoveBox(b.Name)
	}
}

func (a *App) sidebarFooter(c *ui.Context, pal *palette) {
	ui.Row(c).Height(36).Shrink(0).Padding(0, 12, 4, 12).Gap(2).AlignItems(ui.Center).DragWindow().Children(func() {
		if themeAppearance(a.state.Theme) == "" {
			icon, label, target := moonIcon, locales.ActionSwitchDark(), "dark"
			if c.Theme().Dark {
				icon, label, target = sunIcon, locales.ActionSwitchLight(), "light"
			}
			plainIconButton(c, "appearance-mode", icon, label, pal, func() {
				a.state.Appearance = target
				a.applySettings()
			})
		}
		plainIconButton(c, "settings", gearIcon, locales.ActionSettings(), pal, a.openSettings)
		ui.Spacer(c)
		ui.Text(c, locales.SidebarTabCount(len(a.tabs))).FontSize(12).TextColor(pal.TextFaint).SingleLine().Padding(0, 6)
	})
}

// leadButtons are the first buttons of the header, or of the open
// sidebar's: the one opening or closing the sidebar, and KWin's window
// menu after it, or before it as the settings ask (HeaderOrder).
func (a *App) leadButtons(c *ui.Context, pal *palette, key string, open bool) {
	toggle := func() {
		if open {
			plainIconButton(c, key+"-hide-sidebar", sidebarIcon, locales.ToggleHideSidebar(), pal, a.toggleSidebar)
		} else {
			plainIconButton(c, key+"-show-sidebar", sidebarIcon, locales.ToggleShowSidebar(), pal, a.toggleSidebar)
		}
	}
	menu := func() {
		if !kde.IsPlasma() {
			return // only KWin has the menu
		}
		label := windowLabels().WindowMenu
		b := quietIconButton(c, key+"-window-menu", windowMenuIcon, label, pal).Tooltip(label)
		if b.Clicked() {
			kde.InvokeKWin(kde.ActionWindowMenu)
		}
	}
	if a.state.HeaderOrder == "menu" {
		menu()
		toggle()
	} else {
		toggle()
		menu()
	}
}

// pinButton pins the sidebar, or unpins it: pinned, it stays open beside
// the terminal, which makes room for it.
func (a *App) pinButton(c *ui.Context, pal *palette) {
	svg, label := pinIcon, locales.ActionPinSidebar()
	if a.state.SidebarPinned {
		svg, label = pinnedIcon, locales.ActionUnpinSidebar()
	}
	b := quietIconButton(c, "pin-sidebar", svg, label, pal).Tooltip(label)
	if a.state.SidebarPinned && !b.Hovered() {
		b.TextColor(pal.Accent)
	}
	if b.Clicked() {
		a.state.SidebarPinned = !a.state.SidebarPinned
		a.saveState()
	}
}

// pinnedRoom is the room a pinned sidebar takes at the terminal's left,
// as far as it slid in (progress).
func (a *App) pinnedRoom(progress float32) float32 {
	if !a.state.SidebarPinned {
		return 0
	}
	return float32(math.Round(float64(progress * (a.sidebarWidth() + sidebarInset))))
}

// headerLead is where the header's buttons start.
const headerLead = 10

func (a *App) card(c *ui.Context, pal *palette) {
	t := a.selectedTab()
	bar := a.bar(pal, a.win)
	// The buttons at the window's left sit in the sidebar while it shows.
	lead := float32(headerLead)
	if a.state.SidebarHidden {
		lead = bar.LeftPad(headerLead)
	}
	ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, bar.RightPad(10), 0, lead).Gap(2).DragWindow().Children(func() {
		if a.state.SidebarHidden {
			bar.Left(c)
		}
		// A pinned sidebar beside the header has these buttons itself.
		if a.state.SidebarHidden || !a.state.SidebarPinned {
			a.leadButtons(c, pal, "header", false)
			a.newTabButton(c, pal, "header-new-tab")
		}
		if t != nil {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(1).MinWidth(0).Margin(0, 0, 0, 10).Children(func() {
				ui.Text(c, a.tabName(t)).FontSize(14).FontWeight(600).TextColor(pal.Text).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
				if t.spec.Kind == store.KindBox && t.label == "" && t.title != "" {
					ui.Text(c, t.spec.Box).FontSize(12).TextColor(pal.TextMuted).SingleLine().Shrink(0)
				}
				if h, ok := a.tabHost(t); ok && t.label == "" {
					sub := h.Address()
					if t.title != "" {
						sub = h.Name
					}
					ui.Text(c, sub).FontSize(12).TextColor(pal.TextMuted).SingleLine().Shrink(0)
				}
			})
		}
		ui.Spacer(c)
		if t != nil && t.exited && t.label == "" {
			iconButton(c, "restart", retryIcon, locales.ActionRestart(), pal, func() { a.restartTab(t) })
		}
		bar.Right(c)
	})
	ui.Column(c).Grow(1).MinHeight(0).Children(func() { a.cardBody(c, pal) })
}

func (a *App) cardBody(c *ui.Context, pal *palette) {
	t := a.selectedTab()
	if t == nil {
		a.launcher(c, pal)
		return
	}
	if t.spec.Kind == store.KindSSH && t.term == nil && t.label == "" {
		a.connectView(c, pal, t)
		return
	}
	if t.exited && t.code != 0 || t.term == nil {
		detail := t.err
		ui.Column(c).Fill().Children(func() {
			if t.term != nil {
				terminal.View(c.Key("term-"+itoa(t.id)), t.term).Grow(1).MinHeight(0).Bind(&t.handle)
			}
			ui.Row(c).Shrink(0).Padding(10, 16).Gap(10).AlignItems(ui.Center).Background(pal.Chip).Children(func() {
				ui.Icon(c, warningIcon).Size(15, 15).TextColor(pal.Attention)
				ui.Text(c, detail).FontSize(13).TextColor(pal.Text).Grow(1).MinWidth(0).Selectable()
				if t.label == "" && button(c, "restart-"+itoa(t.id), locales.ActionRestart(), "", true, pal) {
					a.restartTab(t)
				}
				if button(c, "close-"+itoa(t.id), locales.ActionCloseTab(), "", false, pal) {
					a.closeTabID(t.id)
				}
			})
		})
		return
	}
	terminal.View(c.Key("term-"+itoa(t.id)), t.term).Fill().Bind(&t.handle)
	if a.focusWanted == t.id && !a.anyDialogOpen() {
		a.focusWanted = 0
		t.handle.Focus()
	}
}

// launcher is the card with no tab: where a shell can start.
func (a *App) launcher(c *ui.Context, pal *palette) {
	ui.Scroll(c.Key("launcher")).Fill().Padding(28, 32).Children(func() {
		ui.Column(c).Gap(18).MaxWidth(720).Children(func() {
			ui.Text(c, locales.LauncherTitle()).FontSize(20).FontWeight(650).TextColor(pal.Text)
			ui.Row(c).Gap(12).Wrap().Children(func() {
				a.launchTile(c, pal, "launch-host", a.placeName(&tab{spec: store.TabSpec{Kind: store.KindHost}}), locales.LauncherHost(),
					func() ui.Element { return ui.Icon(c, terminalIcon).Size(22, 22).TextColor(pal.Accent) },
					func() { a.openTab(store.TabSpec{Kind: store.KindHost}) })
				for _, b := range a.boxes {
					status := locales.BoxStopped()
					if b.Running() {
						status = locales.BoxRunning()
					}
					a.launchTile(c, pal, "launch-"+b.Name, b.Name, status,
						func() ui.Element { return a.boxGlyph(c, pal, b.Name, 22) },
						func() { a.openBox(b.Name) })
				}
				for _, h := range a.state.Hosts {
					a.launchTile(c, pal, "launch-ssh-"+h.ID, h.Name, h.Address(),
						func() ui.Element { return a.hostGlyph(c, pal, h, 22) },
						func() { a.openHost(h.ID) })
				}
				a.launchTile(c, pal, "launch-add-host", locales.ActionAddHost(), locales.LauncherAddHost(),
					func() ui.Element { return ui.Icon(c, serverIcon).Size(20, 20).TextColor(pal.TextMuted) },
					func() { a.openEditor("") })
				if distrobox.Available() {
					a.launchTile(c, pal, "launch-create", locales.ActionCreateBox(), locales.LauncherCreate(),
						func() ui.Element { return ui.Icon(c, plusIcon).Size(20, 20).TextColor(pal.TextMuted) },
						a.openCreateBox)
				}
			})
			ui.Text(c, locales.LauncherHint()).FontSize(12.5).TextColor(pal.TextFaint)
		})
	})
}

func (a *App) launchTile(c *ui.Context, pal *palette, key, title, detail string, glyph func() ui.Element, fn func()) {
	tile := ui.ButtonBase(c.Key(key)).Column().Width(164).Height(96).Padding(14).Gap(6).Radius(12).
		Background(pal.Chip).Label(title).Cursor(ui.CursorPointer)
	if tile.Hovered() {
		tile.Background(pal.RowHover.Mix(pal.Chip, 0.3))
		raised(tile, pal)
	}
	if tile.Clicked() {
		fn()
	}
	tile.Children(func() {
		glyph()
		ui.Spacer(c)
		ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(pal.Text).SingleLine().Ellipsis("…")
		ui.Text(c, detail).FontSize(11.5).TextColor(pal.TextMuted).SingleLine().Ellipsis("…")
	})
}

func (a *App) shortcuts(c *ui.Context) {
	if a.anyDialogOpen() {
		return
	}
	switch {
	case !a.state.SidebarHidden && !a.state.SidebarPinned && c.Shortcut(0, ui.KeyEscape):
		a.hideSidebar()
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyB):
		a.toggleSidebar()
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyT):
		a.openTabHere()
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyW):
		if t := a.selectedTab(); t != nil {
			a.closeTabID(t.id)
		}
	case c.Shortcut(ui.Cmd, ui.KeyPageDown), c.Shortcut(ui.Cmd, ui.KeyTab):
		a.cycleTab(1)
	case c.Shortcut(ui.Cmd, ui.KeyPageUp), c.Shortcut(ui.Cmd|ui.Shift, ui.KeyTab):
		a.cycleTab(-1)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyPageDown):
		a.moveTab(a.sel, 1)
	case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyPageUp):
		a.moveTab(a.sel, -1)
	}
	for n := range 9 {
		if c.Shortcut(ui.Alt, ui.Key1+ui.Key(n)) && n < len(a.tabs) {
			a.selectTab(n)
		}
	}
}

// sshStatus is the line under an SSH tab that has no folder to show:
// where its connection stands, or the host's address.
func (a *App) sshStatus(t *tab) string {
	switch t.conn {
	case connConnecting:
		return locales.StatusConnecting()
	case connFailed:
		return ""
	}
	if h, ok := a.tabHost(t); ok {
		return h.Address()
	}
	return ""
}

// hostSection lists the saved SSH hosts: a click opens a shell on one in
// a new tab.
func (a *App) hostSection(c *ui.Context, pal *palette) {
	open := !a.state.SSHClosed
	sectionTitle(c, pal, locales.SidebarHosts(), func() {
		addButton(c, "add-host", locales.ActionAddHost(), pal, func() { a.openEditor("") })
		chev := chevronDownIcon
		if !open {
			chev = chevronRightIcon
		}
		iconButton(c, "fold-hosts", chev, locales.ActionFold(), pal, func() {
			a.state.SSHClosed = !a.state.SSHClosed
			a.saveState()
		})
	})
	if !open {
		return
	}
	if len(a.state.Hosts) == 0 {
		ui.Text(c, locales.SidebarNoHosts()).FontSize(12.5).TextColor(pal.TextFaint).Padding(4, 10)
	}
	for _, h := range a.state.Hosts {
		a.hostRow(c, pal, h)
	}
}

func (a *App) hostRow(c *ui.Context, pal *palette, h store.Host) {
	row := ui.Row(c.Key("host-"+h.ID)).Height(rowH2).Padding(0, 10, 0, rowInset).Gap(9).AlignItems(ui.Center).Radius(8).
		Margin(0, 0, 1, 0).Cursor(ui.CursorPointer).Tooltip(h.Address())
	bg := ui.Transparent
	if row.Hovered() {
		bg = pal.RowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if row.Clicked() {
		a.hideSidebar()
		a.openHost(h.ID)
	}
	row.PopoverMenu(func(m *ui.Menu) { a.hostMenu(m, h) })
	open, connected := a.hostTabs(h.ID)
	row.Children(func() {
		a.hostGlyph(c, pal, h, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, h.Name).FontSize(13.5).TextColor(pal.Text).SingleLine().Ellipsis("…").MinWidth(0)
			status := h.Address()
			if open > 0 {
				status += " · " + locales.BoxTabs(open)
			}
			ui.Text(c, status).FontSize(11.5).TextColor(pal.TextFaint).SingleLine().Ellipsis("…").MinWidth(0)
		})
		if connected > 0 {
			ui.Box(c).Size(7, 7).Radius(3.5).Background(okColor(pal)).Shrink(0).Label(locales.StatusConnected())
		}
	})
}

// connectView is the card of an SSH tab with no terminal yet: connecting,
// waiting to, or failed.
func (a *App) connectView(c *ui.Context, pal *palette, t *tab) {
	h, ok := a.tabHost(t)
	ui.Column(c).Fill().Center().Padding(24).Children(func() {
		ui.Column(c).Width(360).MaxWidth(360).Gap(12).AlignItems(ui.Center).Children(func() {
			if ok {
				a.hostGlyph(c, pal, h, 40)
				ui.Text(c, h.Name).FontSize(17).FontWeight(650).TextColor(pal.Text).SingleLine().Ellipsis("…")
				ui.Text(c, h.Address()).FontSize(12.5).TextColor(pal.TextMuted).SingleLine().Ellipsis("…")
			}
			switch t.conn {
			case connConnecting:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(6, 0, 0, 0).Children(func() {
					ui.Spinner(c).Size(13, 13)
					ui.Text(c, locales.StatusConnecting()).FontSize(13).TextColor(pal.TextMuted)
				})
				if button(c, "cancel-"+itoa(t.id), locales.ActionCancel(), "", false, pal) {
					a.dropConn(t)
					a.repaint()
				}
			default:
				if t.err != "" {
					ui.Row(c).Gap(8).Padding(10, 12).Radius(8).Background(pal.Chip).AlignItems(ui.Start).Margin(6, 0, 0, 0).Children(func() {
						ui.Icon(c, warningIcon).Size(15, 15).TextColor(pal.Attention).Shrink(0)
						ui.Text(c, t.err).FontSize(12.5).TextColor(pal.Text).LineHeight(1.4).Grow(1).MinWidth(0).Selectable()
					})
				}
				ui.Row(c).Gap(8).Margin(6, 0, 0, 0).Children(func() {
					if ok && button(c, "edit-"+itoa(t.id), locales.ActionEditHost(), "", false, pal) {
						a.openEditor(h.ID)
					}
					if button(c, "close-"+itoa(t.id), locales.ActionCloseTab(), "", false, pal) {
						a.closeTabID(t.id)
					}
					if ok && button(c, "connect-"+itoa(t.id), locales.ActionConnect(), "", true, pal) {
						a.connectTab(t)
					}
				})
			}
		})
	})
}
