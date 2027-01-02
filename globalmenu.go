package main

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/transfer"

	"sictty/locales"
)

// buildMenu is the app's menu, with no roles (whose keys, as Ctrl+W and
// Ctrl+M, are a terminal's own) and no key Ctrl+letter alone, in Plasma's global menu and in the header's
// menu button, in the app's language:
//
//	File        New Tab, New Distrobox…, Settings…, Close Tab, Quit
//	Edit        the terminal's context menu (terminalMenu), for the
//	            selected tab
//	View        the sidebar, Full Screen
//	Window      Minimize, Maximize, Close Window
//
// Edit changes with the selected tab, its selection, folder and commands:
// refreshMenu builds the menu again where they changed.
func (a *App) buildMenu() *mygo.Menu {
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { fn() }
	}
	file := []*mygo.MenuItem{
		{Label: locales.ActionNewTab(), Accelerator: "Ctrl+Shift+T", Click: click(a.openTabHere)},
		{Label: locales.ActionCreateBox(), Click: click(a.openCreateBox)},
		mygo.Separator(),
		{Label: locales.ActionSettings(), Accelerator: "CmdOrCtrl+,", Click: click(a.openSettings)},
		mygo.Separator(),
		{Label: locales.MenuCloseTab(), Accelerator: "Ctrl+Shift+W", Disabled: a.selectedTab() == nil, Click: click(func() {
			if t := a.selectedTab(); t != nil {
				a.closeTabID(t.id)
			}
		})},
		{Label: locales.MenuQuit(), Accelerator: "Ctrl+Shift+Q", Click: click(mygo.App.Quit)},
	}
	view := []*mygo.MenuItem{
		{ID: "sidebar", Label: a.sidebarMenuLabel(), Accelerator: "Ctrl+Shift+B", Click: click(a.toggleSidebar)},
		mygo.Separator(),
		{Label: locales.MenuFullScreen(), Accelerator: "F11", Click: func(_ *mygo.MenuItem, w *mygo.Window) {
			if w = a.menuWindow(w); w != nil {
				w.ToggleFullScreen()
			}
		}},
	}
	window := []*mygo.MenuItem{
		{Label: locales.MenuMinimize(), Click: func(_ *mygo.MenuItem, w *mygo.Window) {
			if w = a.menuWindow(w); w != nil {
				w.Minimize()
			}
		}},
		{Label: locales.MenuMaximize(), Click: func(_ *mygo.MenuItem, w *mygo.Window) {
			if w = a.menuWindow(w); w != nil {
				w.ToggleMaximize()
			}
		}},
		mygo.Separator(),
		{Label: locales.MenuCloseWindow(), Click: func(_ *mygo.MenuItem, w *mygo.Window) {
			if w = a.menuWindow(w); w != nil {
				w.Close()
			}
		}},
	}
	m := mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.MenuFile(), Submenu: file},
		{Label: locales.MenuEdit(), Submenu: a.editMenu()},
		{Label: locales.MenuView(), Submenu: view},
		{Label: locales.MenuWindow(), Submenu: window},
	})
	a.menuBar = m
	return m
}

// menuWindow is the window a menu item was chosen in, else the main one.
func (a *App) menuWindow(w *mygo.Window) *mygo.Window {
	if w != nil {
		return w
	}
	return a.win
}

// editMenu is the Edit menu: the items of the terminal's context menu, in
// its order, acting on the selected tab's terminal.
func (a *App) editMenu() []*mygo.MenuItem {
	var term *terminal.Terminal
	if t := a.selectedTab(); t != nil {
		term = t.term
	}
	on := func(fn func(*terminal.Terminal)) func(*mygo.MenuItem, *mygo.Window) {
		// The items' keys go to them before the window's content: with a
		// dialog open they are the dialog's.
		return func(*mygo.MenuItem, *mygo.Window) {
			if a.anyDialogOpen() {
				return
			}
			if t := a.selectedTab(); t != nil && t.term != nil {
				fn(t.term)
			}
		}
	}
	none := term == nil
	sel, alt, dir := "", false, ""
	var cmds []terminal.Command
	if term != nil {
		sel, alt = term.Selection(), term.AltScreen()
		cmds = term.Commands(menuCommands)
		dir = term.Dir()
		if fi, err := os.Stat(dir); dir == "" || err != nil || !fi.IsDir() {
			dir = ""
		}
	}

	var copyCmds []*mygo.MenuItem
	for i := len(cmds) - 1; i >= 0; i-- {
		chosen := cmds[i:]
		copyCmds = append(copyCmds, &mygo.MenuItem{Label: commandLabel(cmds[i].Input), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.copyCommands(chosen)
		}})
	}
	if len(copyCmds) == 0 {
		copyCmds = []*mygo.MenuItem{{Label: locales.CommandsNone(), Disabled: true}}
	}

	var with []*mygo.MenuItem
	if dir != "" {
		for _, app := range appsForFolders(menuLang(i18n.Locale())) {
			id := app.id
			with = append(with, &mygo.MenuItem{Label: app.name, Click: func(*mygo.MenuItem, *mygo.Window) {
				openFolderWith(id, dir)
			}})
		}
		if len(with) > 0 {
			with = append(with, mygo.Separator())
		}
		with = append(with, &mygo.MenuItem{Label: locales.MenuOtherApp(), Click: func(*mygo.MenuItem, *mygo.Window) {
			openFolderWithOther(dir)
		}})
	} else {
		with = []*mygo.MenuItem{{Label: locales.MenuOtherApp(), Disabled: true}}
	}

	return []*mygo.MenuItem{
		{Label: locales.MenuCopy(), Accelerator: "Ctrl+Shift+C", Disabled: sel == "", Click: on(func(t *terminal.Terminal) {
			if text := t.Selection(); text != "" {
				_ = mygo.Clipboard.Write(transfer.TextData(text))
			}
		})},
		{Label: locales.ActionCopyCommands(), Disabled: len(cmds) == 0, Submenu: copyCmds},
		{Label: locales.MenuPaste(), Accelerator: "Ctrl+Shift+V", Disabled: none, Click: on(func(t *terminal.Terminal) {
			t.Paste(mygo.Clipboard.ReadText())
		})},
		{Label: locales.MenuOpenWith(), Disabled: dir == "", Submenu: with},
		mygo.Separator(),
		{Label: locales.MenuSelectAll(), Accelerator: "Ctrl+Shift+A", Disabled: none, Click: on(func(t *terminal.Terminal) {
			t.SelectAll()
		})},
		mygo.Separator(),
		{Label: locales.MenuClear(), Accelerator: "Ctrl+Shift+K", Disabled: none || alt, Click: on(func(t *terminal.Terminal) {
			t.ClearScreen()
		})},
	}
}

// refreshMenu builds the menu again where what Edit shows changed: the
// selected tab, whether it has a selection, its folder, its commands, the
// sidebar's state.
func (a *App) refreshMenu() {
	if a.kmain == nil {
		return
	}
	var b strings.Builder
	if t := a.selectedTab(); t != nil && t.term != nil {
		b.WriteString(strconv.Itoa(t.id))
		if t.term.Selection() != "" {
			b.WriteString(" sel")
		}
		if t.term.AltScreen() {
			b.WriteString(" alt")
		}
		b.WriteString(" " + t.term.Dir())
		// The commands, which take longer to list, once a second.
		if time.Since(a.menuCmdsAt) > time.Second {
			a.menuCmdsAt = time.Now()
			cmds := t.term.Commands(menuCommands)
			a.menuCmds = strconv.Itoa(len(cmds))
			if n := len(cmds); n > 0 {
				a.menuCmds += " " + cmds[n-1].Input + " " + strconv.Itoa(len(cmds[n-1].Output))
			}
		}
		b.WriteString(" " + a.menuCmds)
	}
	b.WriteString(" " + a.sidebarMenuLabel() + " " + i18n.Locale())
	if sig := b.String(); sig != a.menuSig {
		a.menuSig = sig
		a.kmain.SetMenu(a.buildMenu())
	}
}
