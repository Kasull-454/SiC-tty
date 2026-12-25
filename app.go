package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/glass"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"sictty/internal/distrobox"
	kh "sictty/internal/knownhosts"
	"sictty/internal/konsole"
	"sictty/internal/sshx"
	"sictty/internal/store"
	"sictty/locales"
)

const (
	defaultSidebar = 260
	minSidebar     = 200
	maxSidebar     = 440
)

// tab is a terminal of the window: a shell on the host, in a distrobox
// or on a saved host over SSH, or a command SiC-tty runs for the user (creating or removing
// a box).
type tab struct {
	id     int
	spec   store.TabSpec
	term   *terminal.Terminal
	handle ui.Handle
	title  string // the program's, from OSC 0/2
	// label names a tab that runs a command rather than a shell, such as
	// "Create box", and keeps it out of the tabs a restart reopens.
	label   string
	command []string
	exited  bool
	code    int
	err     string
	// afterExit runs once the tab's program ended, on the main thread.
	afterExit func(code int)

	// An SSH tab's connection: its session, where it stands, and the
	// attempt on its way, which gen makes stale.
	ssh     *sshx.Session
	conn    connState
	gen     int
	attempt *connectAttempt
}

// App is the app's state. It lives on the main thread; goroutines change
// it through update.
type App struct {
	cmdCache commandsCache // the commands a terminal's menu lists
	win      *mygo.Window
	state    store.State

	tabs        []*tab
	sel         int // the selected tab, an index of tabs; -1 for none
	nextID      int
	focusWanted int // a tab id whose terminal takes the focus once drawn

	boxes        []distrobox.Box
	boxErr       string
	boxesLoaded  bool
	boxesLoading bool
	// boxStarting marks the boxes a tab is entering, until distrobox says
	// they are up.
	boxStarting map[string]time.Time

	create *createBoxState
	remove *removeBoxState

	// SSH: the trusted host keys, the passwords and passphrases typed in
	// this run, and the dialogs that ask for them.
	keys      kh.Store
	sshPass   map[string]string
	sshPhrase map[string]string
	askMu     sync.Mutex
	editor    *editorState
	password  *passwordState
	keyPass   *keyPassState
	hostKey   *hostKeyState
	delHost   *deleteHostState

	// winSquare and setSquare are set while the main window and the
	// settings fill the screen or are maximized: their corners are square.
	winSquare bool
	setSquare bool
	// winGlass and setGlass are the main window and the settings, as glass
	// windows (newWindow); opacityPick is the settings' slider.
	winGlass, setGlass *glass.Window
	// kmain is the main window's kiriGO app, and kpage its page; kset the
	// settings'. kCollapsed is the sidebar as the last frame left it.
	kmain, kset *kirigo.App
	kpage       *kirigo.Page
	kCollapsed  bool
	opacityPick float64
	sidebarDrag float32
	toast       string
	menuBar     *mygo.Menu
	// menuSig is what the menu's Edit showed when refreshMenu built it;
	// menuCmds, the commands' part of it, listed at menuCmdsAt.
	menuSig, menuCmds string
	menuCmdsAt        time.Time
	boxesClosed       bool // the sidebar's distrobox section is folded

	tray     *mygo.Tray
	quitting bool

	setWin      *mygo.Window
	ss          settingsState
	applied     settingsValues
	fontPick    string
	ghosttyPick string
	// colorMode is the settings' choice of colors, "konsole" or "theme",
	// and lastTheme the theme a return to "theme" picks again.
	colorMode string
	lastTheme string
	// shellPick and profilePick are the labels the terminal page's
	// drop-downs show.
	shellPick, profilePick string
	profiles               []konsole.Profile

	hostname string
}

func newApp() *App {
	a := &App{sel: -1, boxStarting: map[string]time.Time{}, sshPass: map[string]string{}, sshPhrase: map[string]string{}}
	a.hostname, _ = os.Hostname()
	if i := strings.IndexByte(a.hostname, '.'); i > 0 {
		a.hostname = a.hostname[:i]
	}
	return a
}

func (a *App) load() {
	s, err := store.Load()
	if err != nil {
		a.toast = err.Error()
	}
	if s.SidebarWidth == 0 {
		s.SidebarWidth = defaultSidebar
	}
	s.SidebarWidth = min(max(s.SidebarWidth, minSidebar), maxSidebar)
	konsoleProfileName = s.KonsoleProfile
	s.Theme = validTheme(s.Theme)
	// kiriGO's sidebar stays beside the pages: it opens as the last run
	// left it, collapsed to its icons or not.
	a.state = s
	if dir, err := store.Dir(); err == nil {
		a.keys = kh.Store{Path: filepath.Join(dir, "known_hosts")}
	}
	a.importSSHGo()
	setLooks(a.state.Theme)
	a.applied = valuesOf(a.state)
}

func (a *App) update(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

func (a *App) repaint() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

// saveState writes the settings with the tabs open now.
func (a *App) saveState() {
	if !a.quitting {
		a.state.Tabs = a.tabSpecs()
		a.state.Selected = max(a.sel, 0)
	}
	if err := a.state.Save(); err != nil {
		a.toast = err.Error()
	}
}

// tabSpecs are the shells open now, each in the folder it is in, for the
// next run to reopen them.
func (a *App) tabSpecs() []store.TabSpec {
	specs := make([]store.TabSpec, 0, len(a.tabs))
	for _, t := range a.tabs {
		if t.label != "" {
			continue
		}
		spec := t.spec
		if t.term != nil {
			if d := t.term.Dir(); d != "" {
				spec.Dir = d
			}
		}
		specs = append(specs, spec)
	}
	return specs
}

// restoreTabs opens the tabs of the last run, or one shell on the host,
// and then what the launch asks for (parseLaunch), selected: a shell in a
// folder, or a command.
func (a *App) restoreTabs(l launch) {
	if !a.state.NoRestore {
		for _, s := range a.state.Tabs {
			a.addTab(s, "", nil)
		}
	}
	if l.dir != "" || l.command != nil {
		a.openLaunch(l)
		return
	}
	if len(a.tabs) == 0 {
		a.openTab(store.TabSpec{Kind: store.KindHost})
		return
	}
	a.selectTab(min(max(a.state.Selected, 0), len(a.tabs)-1))
}

// openLaunch opens the tab a launch asks for: its command in a tab named
// after it, which stays once it ends; a shell in its folder; or, asking
// for neither, a shell like the selected tab's.
func (a *App) openLaunch(l launch) {
	switch {
	case l.command != nil:
		if t := a.addTab(store.TabSpec{Kind: store.KindHost, Dir: l.dir}, launchLabel(l.command), l.command); t != nil {
			a.selectTab(len(a.tabs) - 1)
		}
	case l.dir != "":
		a.openTab(store.TabSpec{Kind: store.KindHost, Dir: l.dir})
	default:
		a.openTabHere()
	}
}

// openTab opens a shell and selects it.
func (a *App) openTab(spec store.TabSpec) {
	if t := a.addTab(spec, "", nil); t != nil {
		a.selectTab(len(a.tabs) - 1)
	}
}

// openTabHere opens a shell of the same kind as the selected tab, in its
// folder: Ctrl+Shift+T's new tab.
func (a *App) openTabHere() {
	spec := store.TabSpec{Kind: store.KindHost}
	if t := a.selectedTab(); t != nil && t.label == "" {
		spec = t.spec
		spec.Dir = ""
		if t.term != nil {
			spec.Dir = t.term.Dir()
		}
	}
	a.openTab(spec)
}

// runInTab runs a command in a new tab, named label, and calls afterExit
// when it ends.
func (a *App) runInTab(label string, command []string, afterExit func(code int)) {
	if t := a.addTab(store.TabSpec{Kind: store.KindHost}, label, command); t != nil {
		t.afterExit = afterExit
		a.selectTab(len(a.tabs) - 1)
	}
}

// addTab starts a tab's terminal and appends it.
func (a *App) addTab(spec store.TabSpec, label string, command []string) *tab {
	a.nextID++
	t := &tab{id: a.nextID, spec: spec, label: label, command: command}
	if spec.Kind == store.KindSSH && command == nil {
		// An SSH tab connects once it is selected: the tabs a run reopens
		// do not all sign in, nor ask for passwords, at once.
		a.tabs = append(a.tabs, t)
		return t
	}
	if err := a.startTerm(t); err != nil {
		t.exited = true
		t.err = locales.ErrorTerminal(err.Error())
	}
	a.tabs = append(a.tabs, t)
	return t
}

// startTerm starts the terminal of a tab: its shell or its command.
func (a *App) startTerm(t *tab) error {
	cmd := t.command
	if cmd == nil && t.spec.Kind == store.KindHost && a.state.Shell != "" {
		if _, err := os.Stat(a.state.Shell); err == nil {
			cmd = []string{a.state.Shell, "-l"}
		}
	}
	if cmd == nil && t.spec.Kind == store.KindBox {
		cmd = distrobox.EnterCommand(t.spec.Box)
		if !a.boxRunning(t.spec.Box) {
			a.boxStarting[t.spec.Box] = time.Now()
			go func() {
				// distrobox takes a few seconds to start a box; look again
				// once it may be up.
				time.Sleep(4 * time.Second)
				a.update(a.refreshBoxes)
			}()
		}
	}
	dir := t.spec.Dir
	if dir != "" {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			dir = ""
		}
	}
	light, dark := termThemes()
	var term *terminal.Terminal
	term, err := terminal.New(terminal.Options{
		Command: cmd,
		Dir:     dir,
		// VTE_VERSION makes the vte.sh of Fedora's and Ubuntu's bash and
		// zsh report the folder (OSC 7), as fish does on its own: a new
		// tab, and the next run, open where the shell is.
		Env:          []string{"TERM_PROGRAM=SiC-tty", "VTE_VERSION=7600"},
		Font:         a.termFont(),
		Theme:        light,
		DarkTheme:    dark,
		Cursor:       a.termCursor(),
		NoBlink:      a.state.NoBlink,
		Transparent:  true,
		Padding:      terminal.Padding{X: 14, Y: 6},
		PaddingColor: terminal.PaddingExtend,
		ContextMenu: func(m *ui.Menu, items terminal.MenuItems) {
			a.terminalMenu(m, items, term)
		},
		DrawnMenu: true,
		Keybinds:  termKeybinds,
		OnTitle: func(title string) {
			a.update(func() {
				if t.term != term {
					return
				}
				t.title = title
				a.updateTitle()
			})
		},
		OnExit: func(code int) {
			a.update(func() {
				if t.term != term {
					return
				}
				a.tabExited(t, code)
			})
		},
	})
	if err != nil {
		return err
	}
	t.term = term
	t.exited, t.code, t.err = false, 0, ""
	return nil
}

// tabExited is a tab whose program ended: a shell that ended well closes
// its tab, as Konsole's do; one that failed stays to say so.
func (a *App) tabExited(t *tab, code int) {
	t.exited, t.code = true, code
	if t.afterExit != nil {
		fn := t.afterExit
		t.afterExit = nil
		fn(code)
	}
	if code == 0 && t.label == "" {
		a.closeTabID(t.id)
		return
	}
	if code == 0 {
		t.err = locales.TabDone()
	} else {
		t.err = locales.TabExited(strconv.Itoa(code))
	}
	a.repaint()
}

// restartTab starts a tab's shell again, in the folder it was in, or
// connects an SSH tab again.
func (a *App) restartTab(t *tab) {
	if t.spec.Kind == store.KindSSH && t.label == "" {
		a.dropConn(t)
		a.focusWanted = t.id
		a.connectTab(t)
		return
	}
	if t.term != nil {
		if d := t.term.Dir(); d != "" {
			t.spec.Dir = d
		}
		t.term.Close()
		t.term = nil
	}
	if err := a.startTerm(t); err != nil {
		t.exited = true
		t.err = locales.ErrorTerminal(err.Error())
	}
	a.focusWanted = t.id
}

func (a *App) selectedTab() *tab {
	if a.sel < 0 || a.sel >= len(a.tabs) {
		return nil
	}
	return a.tabs[a.sel]
}

func (a *App) tabIndex(id int) int {
	for i, t := range a.tabs {
		if t.id == id {
			return i
		}
	}
	return -1
}

func (a *App) selectTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.sel = i
	t := a.tabs[i]
	a.focusWanted = t.id
	if t.spec.Kind == store.KindSSH && t.conn == connIdle && !t.exited && t.term == nil {
		a.connectTab(t)
	}
	a.updateTitle()
	a.saveState()
	a.repaint()
}

// cycleTab selects the next tab, or the previous one for d < 0.
func (a *App) cycleTab(d int) {
	if len(a.tabs) == 0 {
		return
	}
	a.selectTab(((a.sel+d)%len(a.tabs) + len(a.tabs)) % len(a.tabs))
}

func (a *App) closeTabID(id int) {
	i := a.tabIndex(id)
	if i < 0 {
		return
	}
	t := a.tabs[i]
	a.dropConn(t)
	if p := a.password; p != nil && p.tab == t.id {
		a.password = nil
	}
	if p := a.keyPass; p != nil && p.tab == t.id {
		a.keyPass = nil
	}
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	switch {
	case len(a.tabs) == 0:
		a.sel = -1
	case a.sel > i || a.sel >= len(a.tabs):
		a.sel = max(a.sel-1, 0)
	}
	if t.spec.Kind == store.KindBox && t.label == "" && a.state.StopBoxes && !a.boxInUse(t.spec.Box) {
		a.stopBox(t.spec.Box)
	}
	if s := a.selectedTab(); s != nil {
		a.focusWanted = s.id
	}
	a.updateTitle()
	a.saveState()
	a.repaint()
}

// moveTab moves a tab by d places.
func (a *App) moveTab(i, d int) {
	j := i + d
	if i < 0 || j < 0 || i >= len(a.tabs) || j >= len(a.tabs) {
		return
	}
	a.tabs[i], a.tabs[j] = a.tabs[j], a.tabs[i]
	switch a.sel {
	case i:
		a.sel = j
	case j:
		a.sel = i
	}
	a.saveState()
}

func (a *App) closeAll() {
	for _, t := range a.tabs {
		a.dropConn(t)
	}
}

// tabName is a tab's name: its program's title, else where it runs.
func (a *App) tabName(t *tab) string {
	if t.label != "" {
		return t.label
	}
	if t.title != "" {
		return t.title
	}
	return a.placeName(t)
}

// placeName is where a tab's shell runs: the host's name or the box's.
func (a *App) placeName(t *tab) string {
	if t.spec.Kind == store.KindBox {
		return t.spec.Box
	}
	if t.spec.Kind == store.KindSSH {
		if h, ok := a.state.Host(t.spec.Host); ok {
			return h.Name
		}
		return locales.ErrorHostGone()
	}
	if a.hostname != "" {
		return a.hostname
	}
	return locales.HostName()
}

// tabDir is the folder a tab's shell is in, with the home folder as ~.
// For an SSH tab it is the remote folder, when the shell tells it.
func tabDir(t *tab) string {
	if t.term == nil {
		return ""
	}
	if t.spec.Kind == store.KindSSH {
		return t.term.Dir()
	}
	return homeShort(t.term.Dir())
}

func homeShort(dir string) string {
	if dir == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if dir == home {
			return "~"
		}
		if strings.HasPrefix(dir, home+string(filepath.Separator)) {
			return "~" + dir[len(home):]
		}
	}
	return dir
}

func (a *App) updateTitle() {
	if a.win == nil {
		return
	}
	title := "SiC-tty"
	if t := a.selectedTab(); t != nil {
		title = a.tabName(t) + " — SiC-tty"
	}
	a.win.SetTitle(title)
}

// --- Distrobox ---

// refreshBoxes asks distrobox for the boxes there are, in the background.
func (a *App) refreshBoxes() {
	if a.boxesLoading {
		return
	}
	a.boxesLoading = true
	go func() {
		boxes, err := distrobox.List(context.Background())
		a.update(func() {
			a.boxesLoading = false
			a.boxesLoaded = true
			a.boxErr = ""
			if err != nil {
				if err != distrobox.ErrMissing {
					a.boxErr = err.Error()
				}
				a.boxes = nil
				return
			}
			a.boxes = boxes
			for name, since := range a.boxStarting {
				if a.boxRunning(name) || time.Since(since) > 2*time.Minute {
					delete(a.boxStarting, name)
				}
			}
			a.repaint()
		})
	}()
}

// watchBoxes refreshes the boxes now and then, for their state to follow
// what happens outside SiC-tty.
func (a *App) watchBoxes() {
	if !distrobox.Available() {
		a.boxesLoaded = true
		return
	}
	a.refreshBoxes()
	go func() {
		tick := time.NewTicker(15 * time.Second)
		defer tick.Stop()
		for range tick.C {
			a.update(func() {
				if a.win != nil && a.win.IsVisible() {
					a.refreshBoxes()
				}
			})
		}
	}()
}

func (a *App) boxRunning(name string) bool {
	for _, b := range a.boxes {
		if b.Name == name {
			return b.Running()
		}
	}
	return false
}

func (a *App) box(name string) (distrobox.Box, bool) {
	for _, b := range a.boxes {
		if b.Name == name {
			return b, true
		}
	}
	return distrobox.Box{}, false
}

// boxInUse reports whether a tab still runs a shell in a box.
func (a *App) boxInUse(name string) bool {
	for _, t := range a.tabs {
		if t.spec.Kind == store.KindBox && t.spec.Box == name && t.label == "" {
			return true
		}
	}
	return false
}

func (a *App) boxTabs(name string) int {
	n := 0
	for _, t := range a.tabs {
		if t.spec.Kind == store.KindBox && t.spec.Box == name && t.label == "" {
			n++
		}
	}
	return n
}

// openBox opens a shell in a box, in the folder of the selected tab.
func (a *App) openBox(name string) {
	spec := store.TabSpec{Kind: store.KindBox, Box: name}
	if t := a.selectedTab(); t != nil && t.term != nil && t.spec.Kind != store.KindSSH {
		spec.Dir = t.term.Dir()
	}
	a.openTab(spec)
}

func (a *App) stopBox(name string) {
	go func() {
		err := distrobox.Stop(context.Background(), name)
		a.update(func() {
			if err != nil {
				a.toast = locales.ErrorBoxStop(name, err.Error())
			}
			a.refreshBoxes()
		})
	}()
}

// --- Terminal settings ---

// termFont is the terminal's text, as the settings choose it.
func (a *App) termFont() terminal.Font {
	return terminal.Font{Family: a.state.FontFamily, Size: float32(a.state.FontSize)}
}

// termCursor is the cursor shape the settings choose.
func (a *App) termCursor() terminal.CursorStyle {
	switch a.state.Cursor {
	case "bar":
		return terminal.CursorBar
	case "underline":
		return terminal.CursorUnderline
	}
	return terminal.CursorBlock
}

// --- Sidebar ---

func (a *App) sidebarWidth() float32 {
	return float32(math.Round(float64(min(max(a.state.SidebarWidth, minSidebar), maxSidebar))))
}

func (a *App) toggleSidebar() {
	a.state.SidebarHidden = !a.state.SidebarHidden
	a.saveState()
	a.updateSidebarMenu()
	if t := a.selectedTab(); t != nil {
		a.focusWanted = t.id
	}
}

func (a *App) updateSidebarMenu() {
	if a.menuBar == nil {
		return
	}
	if item := a.menuBar.ItemByID("sidebar"); item != nil {
		item.SetLabel(a.sidebarMenuLabel())
	}
}

func (a *App) sidebarMenuLabel() string {
	if a.state.SidebarHidden {
		return locales.ToggleShowSidebar()
	}
	return locales.ToggleHideSidebar()
}

// themeSource is the appearance the window takes: the theme's own for a
// theme of Konsole's or Ghostty's, else the settings'.
func (a *App) themeSource() mygo.ThemeSource {
	if ap := themeAppearance(a.state.Theme); ap != "" {
		return mygo.ThemeSource(ap)
	}
	return mygo.ThemeSource(a.state.Appearance)
}

func (a *App) anyDialogOpen() bool {
	return (a.create != nil && a.create.open) || (a.remove != nil && a.remove.open) ||
		(a.editor != nil && a.editor.open) || (a.password != nil && a.password.open) ||
		(a.keyPass != nil && a.keyPass.open) || (a.hostKey != nil && a.hostKey.open) ||
		(a.delHost != nil && a.delHost.open)
}

func (a *App) tabByID(id int) *tab {
	if i := a.tabIndex(id); i >= 0 {
		return a.tabs[i]
	}
	return nil
}
