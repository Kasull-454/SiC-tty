package store

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadKeepsTabs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := State{Theme: "konsole", Selected: 1, Tabs: []TabSpec{{Kind: KindHost}, {Kind: KindBox, Box: "fedora", Dir: "/tmp"}, {Kind: KindBox}}}
	if err := saveTo(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := loadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Selected != 1 || len(got.Tabs) != 2 || got.Tabs[1].Box != "fedora" || got.Theme != "konsole" {
		t.Fatalf("got %+v", got)
	}
	if got.FontSize != 13 || got.Cursor != "block" || got.WindowButtons != "m" {
		t.Fatalf("defaults missing: %+v", got)
	}
}
