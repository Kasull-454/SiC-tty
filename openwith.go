package main

import (
	"bufio"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/egoist/mygo/ui"
)

// folderApp is an application that opens folders (MimeType inode/directory
// in its desktop entry), for "Open Folder With".
type folderApp struct {
	id   string // the desktop entry's id, as "org.kde.dolphin.desktop"
	name string
	icon string // the entry's Icon: a theme's name or a path
}

var folderApps struct {
	once sync.Once
	apps []folderApp
}

// appsForFolders returns the applications that open folders: the default
// one first (mimeapps.list), then the others by name, as Konsole lists
// them.
func appsForFolders(lang string) []folderApp {
	folderApps.once.Do(func() { folderApps.apps = readFolderApps(lang) })
	return folderApps.apps
}

func dataDirs() []string {
	home := os.Getenv("XDG_DATA_HOME")
	if home == "" {
		home = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	return append([]string{home}, filepath.SplitList(dirs)...)
}

func readFolderApps(lang string) []folderApp {
	seen := map[string]bool{}
	var apps []folderApp
	for _, dir := range dataDirs() {
		root := filepath.Join(dir, "applications")
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".desktop") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			id := strings.ReplaceAll(rel, string(filepath.Separator), "-")
			if seen[id] {
				return nil // a directory earlier in the list has it
			}
			seen[id] = true
			if a, ok := readFolderApp(path, id, lang); ok {
				apps = append(apps, a)
			}
			return nil
		})
	}
	def := defaultFolderApp()
	slices.SortStableFunc(apps, func(a, b folderApp) int {
		switch {
		case a.id == def && b.id != def:
			return -1
		case b.id == def && a.id != def:
			return 1
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return apps
}

// readFolderApp reads the desktop entry at path, which opens folders when
// it is an application shown in menus with inode/directory among its
// types.
func readFolderApp(path, id, lang string) (folderApp, bool) {
	f, err := os.Open(path)
	if err != nil {
		return folderApp{}, false
	}
	defer f.Close()
	a := folderApp{id: id}
	var localName string
	folders, app, entry := false, false, false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			entry = line == "[Desktop Entry]"
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !entry || !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch key {
		case "Type":
			app = value == "Application"
		case "Name":
			a.name = value
		case "Name[" + lang + "]":
			localName = value
		case "Icon":
			a.icon = value
		case "MimeType":
			folders = slices.Contains(strings.Split(value, ";"), "inode/directory")
		case "NoDisplay", "Hidden":
			if value == "true" {
				return folderApp{}, false
			}
		case "NotShowIn":
			if desktopIn(value) {
				return folderApp{}, false
			}
		case "OnlyShowIn":
			if !desktopIn(value) {
				return folderApp{}, false
			}
		}
	}
	if localName != "" {
		a.name = localName
	}
	return a, app && folders && a.name != ""
}

// desktopIn reports whether the desktop the session runs is in list, as
// OnlyShowIn and NotShowIn write them.
func desktopIn(list string) bool {
	for _, d := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if d != "" && slices.Contains(strings.Split(list, ";"), d) {
			return true
		}
	}
	return false
}

// defaultFolderApp returns the id of the application that opens folders
// by default, from the first mimeapps.list that names one.
func defaultFolderApp() string {
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(os.Getenv("HOME"), ".config")
	}
	files := []string{filepath.Join(config, "kde-mimeapps.list"), filepath.Join(config, "mimeapps.list"), "/etc/xdg/mimeapps.list"}
	var desktops []string
	for _, d := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if d != "" {
			desktops = append(desktops, strings.ToLower(d)+"-mimeapps.list")
		}
	}
	for _, dir := range dataDirs() {
		for _, d := range desktops {
			files = append(files, filepath.Join(dir, "applications", d))
		}
		files = append(files, filepath.Join(dir, "applications", "mimeapps.list"))
	}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		group := ""
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "[") {
				group = line
				continue
			}
			if v, ok := strings.CutPrefix(line, "inode/directory="); ok && group == "[Default Applications]" {
				if id, _, _ := strings.Cut(v, ";"); id != "" {
					return id
				}
			}
		}
	}
	return ""
}

// openFolderWith opens dir with the application whose desktop entry is id,
// as the menus of the desktop launch it.
func openFolderWith(id, dir string) {
	u := (&url.URL{Scheme: "file", Path: dir}).String()
	detach(exec.Command("gtk-launch", id, u))
}

// openFolderWithOther asks the desktop which application to open dir with
// (the OpenURI portal, asking), as "Other Application…" does in Plasma.
func openFolderWithOther(dir string) {
	u := (&url.URL{Scheme: "file", Path: dir}).String()
	detach(exec.Command("gdbus", "call", "--session",
		"--dest", "org.freedesktop.portal.Desktop",
		"--object-path", "/org/freedesktop/portal/desktop",
		"--method", "org.freedesktop.portal.OpenURI.OpenURI",
		"", u, "{'ask': <true>}"))
}

// detach starts cmd on its own, not waiting for it.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err == nil {
		go cmd.Wait()
	}
}

// Icons of the icon theme, for the menus.

var themeIcons sync.Map // name → any: *ui.SVG, ui.ImageSource or nil

// themeIcon returns the icon called name (or at a path) of the desktop's
// icon theme, at 16 pixels: an SVG, else a PNG, else nil.
func themeIcon(name string) any {
	if name == "" {
		return nil
	}
	if v, ok := themeIcons.Load(name); ok {
		return v
	}
	var icon any
	path := name
	if !filepath.IsAbs(name) {
		path = kde.LookupIcon(kde.Current().IconTheme, []string{name}, 16, 1)
		if path == "" {
			path = pngIcon(name)
		}
	}
	if data, err := os.ReadFile(path); path != "" && err == nil {
		if strings.HasSuffix(path, ".svg") {
			if s, err := ui.ParseSVG(data); err == nil {
				icon = s
			}
		} else if src, err := ui.DecodeImage(data); err == nil {
			icon = src
		}
	}
	themeIcons.Store(name, icon)
	return icon
}

// pngIcon looks for a PNG icon called name in hicolor and in pixmaps, as
// applications that ship no SVG have: the smallest of 32 pixels or more,
// else the largest.
func pngIcon(name string) string {
	best, bestSize := "", 0
	better := func(size int) bool {
		switch {
		case best == "":
			return true
		case bestSize >= 32:
			return size >= 32 && size < bestSize
		default:
			return size > bestSize
		}
	}
	for _, dir := range dataDirs() {
		hicolor := filepath.Join(dir, "icons", "hicolor")
		sizes, _ := os.ReadDir(hicolor)
		for _, d := range sizes {
			w, _, ok := strings.Cut(d.Name(), "x")
			size, err := strconv.Atoi(w)
			if !ok || err != nil || !better(size) {
				continue
			}
			if p := filepath.Join(hicolor, d.Name(), "apps", name+".png"); fileExists(p) {
				best, bestSize = p, size
			}
		}
	}
	if best != "" {
		return best
	}
	for _, dir := range dataDirs() {
		if p := filepath.Join(dir, "pixmaps", name+".png"); fileExists(p) {
			return p
		}
	}
	return ""
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}
