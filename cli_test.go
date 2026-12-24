package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseLaunch(t *testing.T) {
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
		want launch
	}{
		{nil, launch{}},
		{[]string{"--workdir", sub}, launch{dir: sub}},
		{[]string{"--workdir=" + sub}, launch{dir: sub}},
		{[]string{sub}, launch{dir: sub}},
		{[]string{"a b"}, launch{dir: sub}},
		{[]string{"file://" + root + "/a%20b"}, launch{dir: sub}},
		{[]string{"--workdir", file}, launch{}},
		{[]string{"--workdir", filepath.Join(root, "missing")}, launch{}},
		{[]string{"--workdir"}, launch{}},
		// -e: the rest is the command, run where the launch was.
		{[]string{"-e", "htop"}, launch{dir: root, command: []string{"htop"}}},
		{[]string{"-e", "ls", "-l", "a b"}, launch{dir: root, command: []string{"ls", "-l", "a b"}}},
		{[]string{"--workdir", sub, "-e", "ls"}, launch{dir: sub, command: []string{"ls"}}},
		{[]string{"--hold", "-e", "ls", "--workdir", "x"}, launch{dir: root, command: []string{"ls", "--workdir", "x"}}},
		{[]string{"-e", "ls -l | head"}, launch{dir: root, command: []string{"/bin/sh", "-c", "ls -l | head"}}},
		{[]string{"--", "vim", "x"}, launch{dir: root, command: []string{"vim", "x"}}},
		{[]string{"-e"}, launch{}},
	} {
		if got := parseLaunch(c.args, root); !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseLaunch(%q) = %+v, want %+v", c.args, got, c.want)
		}
	}
}

func TestLaunchLabel(t *testing.T) {
	if got := launchLabel([]string{"/bin/sh", "-c", "ls -l"}); got != "ls -l" {
		t.Errorf("label = %q", got)
	}
	if got := launchLabel([]string{"htop", "-d", "5"}); got != "htop -d 5" {
		t.Errorf("label = %q", got)
	}
}
