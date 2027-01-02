package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/egoist/mygo/ui"

	"sictty/internal/store"
	"sictty/locales"
)

// TestSettingsAreKiriGOs: the settings are kiriGO's window, with its
// Aspetto (SiC-tty adds the terminal's colors after its rows) and no
// language or window buttons of SiC-tty's own; Generale and Terminale
// are SiC-tty's sections, and build.
func TestSettingsAreKiriGOs(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := newApp()
	k := a.mainApp()
	s := k.Settings
	if s == nil || s.NoAppearance || s.Appearance == nil {
		t.Fatal("not kiriGO's settings with its Aspetto and SiC-tty's rows in it")
	}
	if !s.NoSidebarEntry {
		t.Error("kiriGO's sidebar entry beside SiC-tty's own button")
	}
	var keys []string
	for _, sec := range s.Sections {
		keys = append(keys, sec.Key)
	}
	if strings.Join(keys, ",") != "general,terminal" {
		t.Errorf("sections %v", keys)
	}
	for _, sec := range s.Sections {
		pk := &kirigo.App{AppID: store.Edition}
		pk.Pages.Push(&kirigo.Page{Key: sec.Key, Title: sec.Title, Content: sec.Content})
		tt := ui.NewTester(pk.View, 920, 680)
		tt.Frame()
		tt.Frame()
		if sec.Key == "general" && !tt.HasText(locales.GroupStartup()) {
			t.Errorf("Generale: %v", tt.Texts())
		}
	}
	// the terminal's colors, in a form as kiriGO's Aspetto gives it
	pk := &kirigo.App{AppID: store.Edition}
	pk.Pages.Push(&kirigo.Page{Key: "look", Title: "Aspetto", Content: func(c *ui.Context, pc *kirigo.PageContext) {
		kirigo.FormLayout(c, pc, func(f *kirigo.Form) { s.Appearance(c, pc, f) })
	}})
	tt := ui.NewTester(pk.View, 920, 680)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(locales.GroupColors()) {
		t.Errorf("no terminal colors in Aspetto: %v", tt.Texts())
	}
	for _, own := range []string{locales.SetLanguage(), locales.SetWindowButtons()} {
		if tt.HasText(own) {
			t.Errorf("%q is kiriGO's row now, not SiC-tty's", own)
		}
	}
}

// TestMigrateLanguage: the language SiC-tty kept goes to chiyukiappsrc
// once, where kiriGO's Aspetto keeps it, without covering a choice there.
func TestMigrateLanguage(t *testing.T) {
	for _, tc := range []struct{ had, state, want string }{
		{"", "en", "en"}, {"it", "en", "it"}, {"", "system", ""},
	} {
		dir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", dir)
		if tc.had != "" {
			ini := "[App][" + store.Edition + "]\nLanguage=" + tc.had + "\n"
			if err := os.WriteFile(filepath.Join(dir, kde.PrefsFile), []byte(ini), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		a := newApp()
		a.state.Language = tc.state
		a.migrateLanguage()
		if got := appPref("Language"); got != tc.want {
			t.Errorf("had %q, state %q: chiyukiappsrc says %q, want %q", tc.had, tc.state, got, tc.want)
		}
		if tc.state != "system" && a.state.Language != "" {
			t.Errorf("state %q still kept", a.state.Language)
		}
	}
}
