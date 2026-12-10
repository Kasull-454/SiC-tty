package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLaunchDir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a b")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "f")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"--workdir", sub}, sub},
		{[]string{"--workdir=" + sub}, sub},
		{[]string{sub}, sub},
		{[]string{"a b"}, sub},
		{[]string{"file://" + root + "/a%20b"}, sub},
		{[]string{"--workdir", file}, ""},
		{[]string{"--workdir", filepath.Join(root, "missing")}, ""},
		{[]string{"--workdir"}, ""},
	} {
		if got := launchDir(c.args, root); got != c.want {
			t.Errorf("launchDir(%q) = %q, want %q", c.args, got, c.want)
		}
	}
}
