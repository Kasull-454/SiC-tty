package main

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// launch is what a launch's arguments ask for, as Konsole takes them:
//
//	sic-tty --workdir DIR   (or --workdir=DIR): a shell in DIR
//	sic-tty DIR             the same
//	sic-tty -e CMD [ARG…]   CMD in a new tab, in the launch's folder or
//	                        the one --workdir names: every argument after
//	                        -e is the command's, as terminals take -e (and
//	                        -x, --execute and --, as others write it)
//
// A lone argument after -e with spaces in it, as `-e "ls -l"`, is a shell
// command line. Konsole's other options (--hold, --separate, --new-tab…)
// are left alone: SiC-tty keeps a command's tab open once it ends, and
// opens every launch in a tab of the window there is.
type launch struct {
	dir     string   // "" for none, or one that is not a folder
	command []string // nil for a shell
}

// parseLaunch reads a launch's arguments; a relative path is taken from
// wd, the launch's working directory.
func parseLaunch(args []string, wd string) launch {
	var l launch
	var dir string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-e" || arg == "--execute" || arg == "-x" || arg == "--":
			l.command = commandLine(args[i+1:])
			i = len(args)
		case arg == "--workdir" && i+1 < len(args):
			i++
			dir = args[i]
		case strings.HasPrefix(arg, "--workdir="):
			dir = strings.TrimPrefix(arg, "--workdir=")
		case !strings.HasPrefix(arg, "-") && dir == "":
			dir = arg
		}
	}
	if dir == "" && l.command != nil {
		dir = wd // a command runs where it was launched from
	}
	l.dir = folder(dir, wd)
	return l
}

// commandLine is the command the arguments after -e name: a lone one
// with spaces, not a program's path, runs in the shell.
func commandLine(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	if len(args) == 1 && strings.ContainsAny(args[0], " \t") {
		if _, err := exec.LookPath(args[0]); err != nil {
			return []string{"/bin/sh", "-c", args[0]}
		}
	}
	return args
}

// folder returns dir as a clean absolute path, a relative one taken from
// wd, or "" when it is not a folder.
func folder(dir, wd string) string {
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

// launchLabel is the name of the tab a launch's command runs in.
func launchLabel(command []string) string {
	if len(command) == 3 && command[0] == "/bin/sh" && command[1] == "-c" {
		return commandLabel(command[2])
	}
	return commandLabel(strings.Join(command, " "))
}
