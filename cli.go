package main

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// launchDir returns the folder that a launch's arguments ask a new tab to
// open in, as Konsole takes it, "" when they name none or one that is not
// a folder:
//
//	sic-tty --workdir DIR   (or --workdir=DIR)
//	sic-tty DIR
//
// A relative path is taken from wd, the launch's working directory.
func launchDir(args []string, wd string) string {
	var dir string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--workdir" && i+1 < len(args):
			i++
			dir = args[i]
		case strings.HasPrefix(arg, "--workdir="):
			dir = strings.TrimPrefix(arg, "--workdir=")
		case !strings.HasPrefix(arg, "-") && dir == "":
			dir = arg
		}
	}
	if dir == "" {
		return ""
	}
	if u, err := url.Parse(dir); err == nil && u.Scheme == "file" {
		dir = u.Path
	}
	if !filepath.IsAbs(dir) && wd != "" {
		dir = filepath.Join(wd, dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	return filepath.Clean(dir)
}
