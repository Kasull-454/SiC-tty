package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/egoist/mygo/ui"

	"sictty/internal/store"
)

// TestMenuLookFollowsPrefs: the menus MyGo draws take the color scheme
// chiyukiappsrc chooses for SiC-tty, not Plasma's kdeglobals, and follow
// it when it changes.
func TestMenuLookFollowsPrefs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	write := func(scheme string) {
		t.Helper()
		ini := "[App][" + store.Edition + "]\nColorScheme=" + scheme + "\n"
		if err := os.WriteFile(filepath.Join(dir, kde.PrefsFile), []byte(ini), 0o644); err != nil {
			t.Fatal(err)
		}
		kde.Refresh()
	}
	want := func(id string) ui.Color {
		t.Helper()
		s, ok := kde.SchemeByID(id)
		if !ok {
			t.Fatalf("no scheme %q", id)
		}
		c := s.Selection
		return ui.RGB(c.R, c.G, c.B)
	}
	kde.SetAppID(store.Edition)
	for _, id := range []string{"nord", "gruvbox-dark"} {
		write(id)
		if got := kde.Current().SchemeFrom; got != kde.FromPrefs {
			t.Fatalf("%s: scheme from %q", id, got)
		}
		updateMenuLook(240)
		if got := ui.PopoverMenuLook.HighlightBorder; got != want(id) {
			t.Errorf("%s: menu highlight %v, want the scheme's selection %v", id, got, want(id))
		}
		if ui.PopoverMenuLook.MinWidth != 240 {
			t.Errorf("%s: min width %v", id, ui.PopoverMenuLook.MinWidth)
		}
	}
}
