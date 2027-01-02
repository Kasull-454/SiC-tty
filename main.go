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
	"github.com/egoist/mygo/i18n"

	"github.com/Kasull-454/libchiyuki/kde"

	"sictty/internal/store"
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
	// SiC-tty's group of chiyukiappsrc ([App][sic-tty]) chooses its
	// transparency, colors and buttons from the first window on.
	kde.SetAppID(store.Edition)
	mygo.Theme.SetSource(a.themeSource())
	a.migrateLanguage()
	// kiriGO's choice in Aspetto, as its windows set it; a tag that is not
	// one (a hand-edited file) is the user's languages
	if l := appPref("Language"); l == "" || i18n.Normalize(l) != "" {
		mygo.App.SetLocale(l)
	}
	mygo.App.WhenReady(func() {
		a.win = a.newMainWindow()
		a.winSquare = a.win.IsMaximized() || a.win.IsFullScreen()
		trackSquare(a.win, &a.winSquare)
		a.win.OnClose(a.windowClosing)
		wd, _ := os.Getwd()
		a.restoreTabs(parseLaunch(os.Args[1:], wd))
		a.updateTitle()
		a.applyTray()
		a.watchBoxes()
	})
	// A second launch opens a new tab in the window there is, as
	// terminals launched from the panel do: its command (-e), or a shell in
	// the folder it names (Dolphin's "Open SiC-tty here"), else like the
	// selected tab.
	mygo.App.OnSecondInstance(func(args []string, wd string) {
		a.showWindow()
		a.openLaunch(parseLaunch(args, wd))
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
		if a.kmain != nil {
			a.kmain.SetMenu(a.buildMenu())
		}
		a.updateTitle()
		if a.win != nil {
			a.win.Invalidate()
		}
		if a.tray != nil {
			a.tray.SetMenu(a.trayMenu())
		}
		if a.kmain != nil && a.kmain.Settings != nil {
			a.localizeSettings(a.kmain.Settings)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
