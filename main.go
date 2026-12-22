// SiC-tty is a terminal of native UI for KDE and other Linux desktops:
// its tabs in a sidebar, distroboxes beside them, and the colors of
// Konsole or Ghostty. It began as a fork of sshgo, with MyGo's terminal,
// which is Ghostty's libghostty-vt.
package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"sictty/internal/store"
	"sictty/locales"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if dir, err := store.Dir(); err == nil {
		_ = os.MkdirAll(dir, 0o700)
		if f, err := os.OpenFile(filepath.Join(dir, "crash.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			debug.SetTraceback("all")
			_ = debug.SetCrashOutput(f, debug.CrashOptions{})
			f.Close()
		}
	}
	a := newApp()
	a.load()
	mygo.Theme.SetSource(a.themeSource())
	mygo.App.SetLocale(localeTag(a.state.Language))
	mygo.App.WhenReady(func() {
		a.win = newWindow(mygo.WindowOptions{
			Title:     "SiC-tty",
			Width:     1100,
			Height:    720,
			MinWidth:  560,
			MinHeight: 380,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.winSquare = a.win.IsMaximized() || a.win.IsFullScreen()
		trackSquare(a.win, &a.winSquare)
		a.win.SetVibrancy(a.vibrancy())
		a.win.OnClose(a.windowClosing)
		wd, _ := os.Getwd()
		a.restoreTabs(launchDir(os.Args[1:], wd))
		a.updateTitle()
		mygo.App.SetMenu(a.buildMenu())
		a.applyTray()
		a.watchBoxes()
		a.watchKDE()
	})
	// A second launch opens a new tab in the window there is, as
	// terminals launched from the panel do: in the folder it names
	// (Dolphin's "Open SiC-tty here"), else like the selected tab.
	mygo.App.OnSecondInstance(func(args []string, wd string) {
		a.showWindow()
		if dir := launchDir(args, wd); dir != "" {
			a.openTab(store.TabSpec{Kind: store.KindHost, Dir: dir})
		} else {
			a.openTabHere()
		}
	})
	mygo.App.OnActivate(func(hasVisible bool) {
		if !hasVisible {
			a.showWindow()
		}
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.saveState()
		a.quitting = true
		a.closeAll()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
	})
	mygo.App.OnLocaleChanged(func(string) {
		a.fontPick = fontLabel(a.state.FontFamily)
		mygo.App.SetMenu(a.buildMenu())
		a.updateTitle()
		if a.win != nil {
			a.win.Invalidate()
		}
		if a.tray != nil {
			a.tray.SetMenu(a.trayMenu())
		}
		if a.setWin != nil {
			a.setWin.SetTitle(locales.SettingsTitle())
			a.setWin.Invalidate()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) buildMenu() *mygo.Menu {
	file := []*mygo.MenuItem{
		{Label: locales.ActionNewTab(), Click: func(*mygo.MenuItem, *mygo.Window) { a.openTabHere() }},
		{Label: locales.ActionCreateBox(), Click: func(*mygo.MenuItem, *mygo.Window) { a.openCreateBox() }},
		mygo.Separator(),
		{Label: locales.ActionSettings(), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
			a.openSettings()
		}},
	}
	view := []*mygo.MenuItem{
		{ID: "sidebar", Label: a.sidebarMenuLabel(), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.toggleSidebar()
		}},
		mygo.Separator(),
		{Role: mygo.RoleToggleFullScreen},
	}
	m := mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: locales.MenuFile(), Submenu: file},
		{Role: mygo.RoleEditMenu},
		{Label: locales.MenuView(), Submenu: view},
		{Role: mygo.RoleWindowMenu},
	})
	a.menuBar = m
	return m
}
