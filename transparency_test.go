package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"

	"sictty/internal/store"
)

// TestOpaquePrefs: Transparency=opaque in chiyukiappsrc, for every app or
// for SiC-tty's group, makes the style's pages full, and so the terminal,
// which draws on its page (mainFrame); Transparency=system leaves Aurora's
// translucent.
func TestOpaquePrefs(t *testing.T) {
	for _, tc := range []struct{ group, value string }{
		{"General", "opaque"}, {"App][" + store.Edition, "opaque"}, {"App][" + store.Edition, "system"},
	} {
		group := tc.group
		dir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", dir)
		head := "[General]"
		if group != "General" {
			head = "[App][" + store.Edition + "]"
		}
		if err := os.WriteFile(filepath.Join(dir, kde.PrefsFile), []byte(head+"\nStyle=aurora\nTransparency="+tc.value+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		kde.SetAppID(store.Edition)
		kde.Refresh()
		opaque := tc.value == "opaque"
		if got := kde.Current().Transparency == kde.TransparencyOpaque; got != opaque {
			t.Fatalf("%s=%s: opaque %v", group, tc.value, got)
		}
		st := (&kirigo.App{AppID: store.Edition}).CurrentStyle()
		if full := st.ViewOpacity == 1 && st.DrawerOpacity == 1 && st.HeaderOpacity == 1; full != opaque {
			t.Errorf("%s=%s: pages %v, drawer %v, header %v", group, tc.value, st.ViewOpacity, st.DrawerOpacity, st.HeaderOpacity)
		}
	}
}
