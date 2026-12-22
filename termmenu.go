package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"sictty/locales"
)

// menuCommands is how many of the last commands the terminal's context
// menu offers to copy.
const menuCommands = 15

// termKeybinds are SiC-tty's keys over the terminal's: Ctrl+Shift+K
// clears, as in Konsole.
var termKeybinds = []terminal.Keybind{
	{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyK, Action: terminal.ActionClearScreen, Performable: true},
}

// commandsCache keeps the commands a terminal's menu lists while it
// shows: MyGo builds a drawn menu at every frame, and the item chosen is
// found by its place, which a command ending meanwhile would move.
type commandsCache struct {
	term *terminal.Terminal
	at   time.Time
	cmds []terminal.Command
}

func (a *App) menuCommands(term *terminal.Terminal) []terminal.Command {
	c := &a.cmdCache
	if c.term != term || time.Since(c.at) > 2*time.Second {
		c.term, c.cmds = term, term.Commands(menuCommands)
	}
	c.at = time.Now()
	return c.cmds
}

// terminalMenu is a terminal's context menu, drawn as Plasma's menus
// look (updateMenuLook), with the icons of the icon theme:
//
//	Copy                    Ctrl+Shift+C
//	Copy Command + Output ▸ the last commands, the latest first
//	Paste                   Ctrl+Shift+V
//	Open Folder With ▸      the applications that open folders
//	Select All              Ctrl+Shift+A
//	Clear                   Ctrl+Shift+K
//
// A command chosen in "Copy Command + Output" is copied with those after
// it, in the order they ran, each as "$ command" and its output.
func (a *App) terminalMenu(m *ui.Menu, items terminal.MenuItems, term *terminal.Terminal) {
	updateMenuLook(360)
	icon := menuIcon
	icon(items.Copy(m, locales.MenuCopy()), "edit-copy")
	cmds := a.menuCommands(term)
	sub := m.Submenu(locales.ActionCopyCommands(), func(m *ui.Menu) {
		if len(cmds) == 0 {
			m.Item(locales.CommandsNone()).Disabled(true)
			return
		}
		for i := len(cmds) - 1; i >= 0; i-- {
			if m.Item(commandLabel(cmds[i].Input)).Chosen() {
				a.copyCommands(cmds[i:])
			}
		}
	}).Disabled(len(cmds) == 0)
	icon(sub, "view-history")
	icon(items.Paste(m, locales.MenuPaste()), "edit-paste")
	dir := term.Dir()
	if fi, err := os.Stat(dir); dir == "" || err != nil || !fi.IsDir() {
		dir = ""
	}
	apps := appsForFolders(menuLang(a.state.Language))
	with := m.Submenu(locales.MenuOpenWith(), func(m *ui.Menu) {
		for _, app := range apps {
			it := m.Item(app.name)
			icon(it, app.icon)
			if it.Chosen() {
				openFolderWith(app.id, dir)
			}
		}
		if len(apps) > 0 {
			m.Separator()
		}
		it := m.Item(locales.MenuOtherApp())
		icon(it, "document-open")
		if it.Chosen() {
			openFolderWithOther(dir)
		}
	}).Disabled(dir == "")
	icon(with, "document-open")
	m.Separator()
	icon(items.SelectAll(m, locales.MenuSelectAll()), "edit-select-all")
	m.Separator()
	icon(items.Clear(m, locales.MenuClear()), "edit-clear-history")
}

// menuIcon gives a menu item the icon called name of the icon theme.
func menuIcon(it *ui.MenuItem, name string) {
	switch i := themeIcon(name).(type) {
	case *ui.SVG:
		it.Icon(i)
	case ui.ImageSource:
		it.Image(i)
	}
}

// menuLang is the language of the names of applications: the app's, else
// the system's.
func menuLang(language string) string {
	tag := localeTag(language)
	if tag == "" {
		tag = os.Getenv("LANG")
	}
	tag, _, _ = strings.Cut(tag, ".")
	tag, _, _ = strings.Cut(tag, "_")
	tag, _, _ = strings.Cut(tag, "-")
	return tag
}

// copyCommands copies cmds with their output, the oldest first.
func (a *App) copyCommands(cmds []terminal.Command) {
	parts := make([]string, len(cmds))
	for i, c := range cmds {
		parts[i] = "$ " + c.Input
		if c.Output != "" {
			parts[i] += "\n" + c.Output
		}
	}
	if err := mygo.Clipboard.Write(transfer.TextData(strings.Join(parts, "\n\n") + "\n")); err != nil {
		return
	}
	a.toast = locales.ToastCommandsCopied(len(cmds))
	if a.win != nil {
		a.win.Invalidate()
	}
}

// commandLabel is a command as a menu item shows it: its first line, cut
// short.
func commandLabel(cmd string) string {
	const most = 60
	line, _, more := strings.Cut(cmd, "\n")
	if utf8.RuneCountInString(line) > most {
		line, more = string([]rune(line)[:most-1]), true
	}
	if more {
		line += "…"
	}
	return line
}

// The look of the menus MyGo draws, Plasma's.

var menuLook struct {
	mod  time.Time
	set  bool
	look ui.MenuLook
}

// updateMenuLook sets the look of the menus MyGo draws from KDE's color
// scheme, as Plasma's menus (Breeze, Klassy) look: the window's colors,
// the item highlighted in the selection's color, a third opaque and
// outlined in it, rounded corners. It reads kdeglobals again only when it
// changed, as a scheme following the wallpaper changes it. minWidth is
// the menu's least width: MyGo builds a drawn menu, and so this, before
// it draws it.
func updateMenuLook(minWidth float32) {
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(os.Getenv("HOME"), ".config")
	}
	var mod time.Time
	if fi, err := os.Stat(filepath.Join(config, "kdeglobals")); err == nil {
		mod = fi.ModTime()
	}
	if menuLook.set && mod.Equal(menuLook.mod) {
		menuLook.look.MinWidth = minWidth
		ui.PopoverMenuLook = menuLook.look
		return
	}
	menuLook.mod, menuLook.set = mod, true
	look := ui.MenuLook{Radius: 8, ItemRadius: 5, MinWidth: minWidth, ItemHeight: 29, IconSize: 16}
	cfg := kde.ReadConfig("kdeglobals")
	color := func(group, key string) (ui.Color, bool) {
		v, ok := cfg.Get(group, key)
		if !ok {
			return ui.Color{}, false
		}
		return parseKDEColor(v)
	}
	bg, ok1 := color("Colors:Window", "BackgroundNormal")
	view, ok2 := color("Colors:View", "BackgroundNormal")
	fg, ok3 := color("Colors:Window", "ForegroundNormal")
	muted, ok4 := color("Colors:Window", "ForegroundInactive")
	sel, ok5 := color("Colors:Selection", "BackgroundNormal")
	if ok1 && ok2 && ok3 && ok4 && ok5 {
		panel := bg.Mix(view, 0.45)
		look.Background = panel
		look.Border = bg.Mix(fg, 0.18)
		look.Text, look.TextMuted = fg, muted
		look.Highlight = panel.Mix(sel, 0.3)
		look.HighlightBorder = sel
		look.HighlightText = fg
	}
	menuLook.look = look
	ui.PopoverMenuLook = look
}

// parseKDEColor reads a color of a KDE color scheme: "r,g,b" or "#rrggbb".
func parseKDEColor(v string) (ui.Color, bool) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "#") && (len(v) == 7 || len(v) == 9) {
		n, err := strconv.ParseUint(v[1:7], 16, 32)
		if err != nil {
			return ui.Color{}, false
		}
		return ui.RGB(uint8(n>>16), uint8(n>>8), uint8(n)), true
	}
	parts := strings.Split(v, ",")
	if len(parts) < 3 {
		return ui.Color{}, false
	}
	var c [3]uint8
	for i := range 3 {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 || n > 255 {
			return ui.Color{}, false
		}
		c[i] = uint8(n)
	}
	return ui.RGB(c[0], c[1], c[2]), true
}
