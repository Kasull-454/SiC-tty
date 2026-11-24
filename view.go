package main

import (
	"math"
	"slices"
	"time"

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

// chrome is where the sidebar's animation puts things, in whole pixels.
type chrome struct {
	shown     float32
	sideW     float32
	mainPad   float32
	headerPad float32
}

// buttonsLeft places the sidebar's buttons that the header holds while
// the sidebar hides, in the header's coordinates.
func (ch chrome) buttonsLeft(bar ui.TitleBar) float32 {
	return lead(bar) - (ch.sideW + ch.mainPad)
}

// lead is where the sidebar's buttons start in the window.
func lead(bar ui.TitleBar) float32 {
	if ownControls {
		return bar.Left + 2*cardGap
	}
	return bar.Left + cardGap
}

var sidebarMotion = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(0.25, 1, 0.5, 1)}

func chromeFor(progress, width float32, bar ui.TitleBar) chrome {
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	w := round(width * min(max(progress, 0), 1))
	s := w / width
	pad := round(cardGap * (1 - s))
	// Hidden, the header leaves room for the sidebar's show and new-tab
	// buttons and the gap before what it heads.
	hidden, shown := lead(bar)+68, width+16
	x := round(hidden + (shown-hidden)*s)
	return chrome{shown: s, sideW: w, mainPad: pad, headerPad: x - w - pad}
}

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

	bar := c.TitleBar()
	row := ui.Row(c).Fill().AlignItems(ui.Stretch)
	backdrop(c, row)
	progress := row.AnimateTo("sidebar", b2f(!a.state.SidebarHidden), sidebarMotion)
	a.chrome = chromeFor(progress, a.sidebarWidth(), bar)
	shown := a.chrome.shown
	row.Children(func() {
		w := a.chrome.sideW
		side := ui.Row(c).Width(w).Shrink(0).AlignItems(ui.Stretch).ClipX()
		side.Children(func() {
			ui.Column(c).Width(a.sidebarWidth()).Shrink(0).Margin(0, 0, 0, w-a.sidebarWidth()).
				Opacity(0.4 + 0.6*shown).Children(func() { a.sidebar(c, pal, bar) })
		})
		main := ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, a.chrome.mainPad).DragWindow()
		main.Children(func() { a.card(c, pal, bar, shown) })
		if shown > 0.01 {
			a.resizeHandle(c, w)
		}
	})
	a.dialogs(c, pal)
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

func (a *App) sidebar(c *ui.Context, pal *palette, bar ui.TitleBar) {
	ui.Row(c).Height(topBar).Shrink(0).AlignItems(ui.Center).Padding(0, 12, 0, lead(bar)).Gap(2).DragWindow().Children(func() {
		plainIconButton(c, "hide-sidebar", sidebarIcon, locales.ToggleHideSidebar(), pal, a.toggleSidebar)
		ui.Spacer(c)
		a.newTabButton(c, pal, "sidebar-new-tab")
	})
	ui.Scroll(c.Key("side")).Grow(1).MinHeight(0).Padding(0, 10, 12, 10).DragWindow().Children(func() {
		sectionTitle(c, pal, locales.SidebarTabs(), nil)
		if len(a.tabs) == 0 {
			ui.Text(c, locales.SidebarNoTabs()).FontSize(12.5).TextColor(pal.textFaint).Padding(4, 10, 8, 10)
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
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.textMuted).SingleLine()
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
	b.Menu(func(m *ui.Menu) { a.newTabMenu(m) })
}

// newTabMenu lists where a new shell can run: the host, each box, and a
// new box.
func (a *App) newTabMenu(m *ui.Menu) {
	if m.Item(locales.NewTabHost(a.placeName(&tab{spec: store.TabSpec{Kind: store.KindHost}}))).Shortcut(ui.Cmd|ui.Shift, ui.KeyT).Chosen() {
		a.openTab(store.TabSpec{Kind: store.KindHost})
	}
	if len(a.state.Hosts) > 0 {
		m.Separator()
	}
	for _, h := range a.state.Hosts {
		if m.Item(locales.NewTabRemote(h.Name)).Chosen() {
			a.openHost(h.ID)
		}
	}
	if m.Item(locales.ActionAddHost()).Chosen() {
		a.openEditor("")
	}
	if !distrobox.Available() {
		return
	}
	if len(a.boxes) > 0 {
		m.Separator()
	}
	for _, b := range a.boxes {
		if m.Item(locales.NewTabBox(b.Name)).Chosen() {
			a.openBox(b.Name)
		}
	}
	m.Separator()
	if m.Item(locales.ActionCreateBox()).Chosen() {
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
	if pal.dark {
		row.Border(1, ui.Transparent)
	}
	bg := ui.Transparent
	switch {
	case selected:
		bg = pal.rowSelected
		chosen(row, pal)
	case hovered:
		bg = pal.rowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (row.Pressed() || row.Clicked()) && !selected {
		a.selectTab(i)
	}
	row.ContextMenu(func(m *ui.Menu) { a.tabMenu(m, t) })
	row.Children(func() {
		a.tabGlyph(c, pal, t, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, a.tabName(t)).FontSize(13.5).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0)
			switch {
			case t.err != "":
				fg := pal.danger
				if t.exited && t.code == 0 {
					fg = pal.textFaint
				}
				ui.Text(c, t.err).FontSize(11.5).TextColor(fg).SingleLine().Ellipsis("…").MinWidth(0)
			case dir != "":
				ui.Text(c, dir).FontSize(11.5).TextColor(pal.textFaint).SingleLine().Ellipsis("…").MinWidth(0)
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
	ic := ui.Icon(c, terminalIcon).Size(size, size).Shrink(0).TextColor(pal.textMuted)
	if t.label != "" {
		ic.TextColor(pal.accent)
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
	i := a.tabIndex(t.id)
	if t.label == "" {
		if m.Item(locales.ActionDuplicateTab()).Chosen() {
			spec := t.spec
			if t.term != nil {
				spec.Dir = t.term.Dir()
			}
			a.openTab(spec)
		}
	}
	if t.exited && t.label == "" {
		if m.Item(locales.ActionRestart()).Chosen() {
			a.restartTab(t)
		}
	}
	m.Separator()
	if m.Item(locales.ActionMoveUp()).Disabled(i <= 0).Chosen() {
		a.moveTab(i, -1)
	}
	if m.Item(locales.ActionMoveDown()).Disabled(i >= len(a.tabs)-1).Chosen() {
		a.moveTab(i, 1)
	}
	m.Separator()
	if m.Item(locales.ActionCloseTab()).Chosen() {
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
		ui.Text(c, a.boxErr).FontSize(12).TextColor(pal.danger).LineHeight(1.35).Padding(4, 10).Selectable()
	case !a.boxesLoaded:
	case len(a.boxes) == 0:
		ui.Text(c, locales.SidebarNoBoxes()).FontSize(12.5).TextColor(pal.textFaint).Padding(4, 10)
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
		bg = pal.rowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if row.Clicked() {
		a.openBox(b.Name)
	}
	row.ContextMenu(func(m *ui.Menu) { a.boxMenu(m, b) })
	row.Children(func() {
		a.boxGlyph(c, pal, b.Name, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, b.Name).FontSize(13.5).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0)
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
			ui.Text(c, status).FontSize(11.5).TextColor(pal.textFaint).SingleLine().Ellipsis("…").MinWidth(0)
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
	if m.Item(locales.ActionOpenShell()).Chosen() {
		a.openBox(b.Name)
	}
	if b.Running() {
		if m.Item(locales.ActionStopBox()).Chosen() {
			a.stopBox(b.Name)
		}
	}
	m.Separator()
	if m.Item(locales.ActionRemoveBox()).Chosen() {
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
		ui.Text(c, locales.SidebarTabCount(len(a.tabs))).FontSize(12).TextColor(pal.textFaint).SingleLine().Padding(0, 6)
	})
}

func (a *App) card(c *ui.Context, pal *palette, bar ui.TitleBar, shown float32) {
	t := a.selectedTab()
	card := paned(ui.Column(c).Grow(1).MinHeight(0).Radius(cardRadius).Background(pal.card), pal).Clip()
	card.Children(func() {
		ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, headerEnd(a.controlScale()), 0, a.chrome.headerPad).DragWindow().Children(func() {
			if shown < 0.5 {
				ui.Row(c).Absolute().Left(a.chrome.buttonsLeft(bar)).Top(0).Bottom(0).AlignItems(ui.Center).Gap(2).Opacity(1 - 2*shown).Children(func() {
					plainIconButton(c, "show-sidebar", sidebarIcon, locales.ToggleShowSidebar(), pal, a.toggleSidebar)
					a.newTabButton(c, pal, "header-new-tab")
				})
			}
			if t != nil {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(1).MinWidth(0).Margin(0, 0, 0, 8).Children(func() {
					ui.Text(c, a.tabName(t)).FontSize(14).FontWeight(600).TextColor(pal.text).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
					if t.spec.Kind == store.KindBox && t.label == "" && t.title != "" {
						ui.Text(c, t.spec.Box).FontSize(12).TextColor(pal.textMuted).SingleLine().Shrink(0)
					}
					if h, ok := a.tabHost(t); ok && t.label == "" {
						sub := h.Address()
						if t.title != "" {
							sub = h.Name
						}
						ui.Text(c, sub).FontSize(12).TextColor(pal.textMuted).SingleLine().Shrink(0)
					}
				})
			}
			ui.Spacer(c)
			if t != nil && t.exited && t.label == "" {
				iconButton(c, "restart", retryIcon, locales.ActionRestart(), pal, func() { a.restartTab(t) })
			}
			windowControls(c, pal, a.win, a.controlScale())
		})
		ui.Column(c).Grow(1).MinHeight(0).Children(func() { a.cardBody(c, pal) })
	})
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
			ui.Row(c).Shrink(0).Padding(10, 16).Gap(10).AlignItems(ui.Center).Background(pal.chip).Children(func() {
				ui.Icon(c, warningIcon).Size(15, 15).TextColor(pal.attention)
				ui.Text(c, detail).FontSize(13).TextColor(pal.text).Grow(1).MinWidth(0).Selectable()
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
			ui.Text(c, locales.LauncherTitle()).FontSize(20).FontWeight(650).TextColor(pal.text)
			ui.Row(c).Gap(12).Wrap().Children(func() {
				a.launchTile(c, pal, "launch-host", a.placeName(&tab{spec: store.TabSpec{Kind: store.KindHost}}), locales.LauncherHost(),
					func() ui.Element { return ui.Icon(c, terminalIcon).Size(22, 22).TextColor(pal.accent) },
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
					func() ui.Element { return ui.Icon(c, serverIcon).Size(20, 20).TextColor(pal.textMuted) },
					func() { a.openEditor("") })
				if distrobox.Available() {
					a.launchTile(c, pal, "launch-create", locales.ActionCreateBox(), locales.LauncherCreate(),
						func() ui.Element { return ui.Icon(c, plusIcon).Size(20, 20).TextColor(pal.textMuted) },
						a.openCreateBox)
				}
			})
			ui.Text(c, locales.LauncherHint()).FontSize(12.5).TextColor(pal.textFaint)
		})
	})
}

func (a *App) launchTile(c *ui.Context, pal *palette, key, title, detail string, glyph func() ui.Element, fn func()) {
	tile := ui.ButtonBase(c.Key(key)).Column().Width(164).Height(96).Padding(14).Gap(6).Radius(12).
		Background(pal.chip).Label(title).Cursor(ui.CursorPointer)
	if tile.Hovered() {
		tile.Background(pal.rowHover.Mix(pal.chip, 0.3))
		raised(tile, pal)
	}
	if tile.Clicked() {
		fn()
	}
	tile.Children(func() {
		glyph()
		ui.Spacer(c)
		ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(pal.text).SingleLine().Ellipsis("…")
		ui.Text(c, detail).FontSize(11.5).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
	})
}

func (a *App) shortcuts(c *ui.Context) {
	if a.anyDialogOpen() {
		return
	}
	switch {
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
		ui.Text(c, locales.SidebarNoHosts()).FontSize(12.5).TextColor(pal.textFaint).Padding(4, 10)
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
		bg = pal.rowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if row.Clicked() {
		a.openHost(h.ID)
	}
	row.ContextMenu(func(m *ui.Menu) { a.hostMenu(m, h) })
	open, connected := a.hostTabs(h.ID)
	row.Children(func() {
		a.hostGlyph(c, pal, h, 16)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, h.Name).FontSize(13.5).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0)
			status := h.Address()
			if open > 0 {
				status += " · " + locales.BoxTabs(open)
			}
			ui.Text(c, status).FontSize(11.5).TextColor(pal.textFaint).SingleLine().Ellipsis("…").MinWidth(0)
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
				ui.Text(c, h.Name).FontSize(17).FontWeight(650).TextColor(pal.text).SingleLine().Ellipsis("…")
				ui.Text(c, h.Address()).FontSize(12.5).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
			}
			switch t.conn {
			case connConnecting:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(6, 0, 0, 0).Children(func() {
					ui.Spinner(c).Size(13, 13)
					ui.Text(c, locales.StatusConnecting()).FontSize(13).TextColor(pal.textMuted)
				})
				if button(c, "cancel-"+itoa(t.id), locales.ActionCancel(), "", false, pal) {
					a.dropConn(t)
					a.repaint()
				}
			default:
				if t.err != "" {
					ui.Row(c).Gap(8).Padding(10, 12).Radius(8).Background(pal.chip).AlignItems(ui.Start).Margin(6, 0, 0, 0).Children(func() {
						ui.Icon(c, warningIcon).Size(15, 15).TextColor(pal.attention).Shrink(0)
						ui.Text(c, t.err).FontSize(12.5).TextColor(pal.text).LineHeight(1.4).Grow(1).MinWidth(0).Selectable()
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
