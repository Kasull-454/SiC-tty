// Package distrobox lists the user's distroboxes and builds the commands
// that enter, stop, create and remove them, through the distrobox CLI, so
// that whichever container manager distrobox uses (podman, docker,
// lilipod) works.
package distrobox

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Box is a distrobox as distrobox-list shows it.
type Box struct {
	ID     string
	Name   string
	Status string // as the container manager says it: "Up 2 hours", "Exited (143) 4 days ago", "Created"
	Image  string
}

// Running reports whether the container is up.
func (b Box) Running() bool { return strings.HasPrefix(b.Status, "Up") }

// OS guesses the system the box runs from its image's name: an id of the
// app's system icons ("fedora", "ubuntu", "arch"…), "" when it tells none.
func (b Box) OS() string { return osOfImage(b.Image) }

// ErrMissing says distrobox is not installed.
var ErrMissing = errors.New("distrobox: not installed")

// Available reports whether the distrobox command is on the PATH.
func Available() bool {
	_, err := exec.LookPath("distrobox")
	return err == nil
}

// List returns the user's distroboxes, by name.
func List(ctx context.Context) ([]Box, error) {
	if !Available() {
		return nil, ErrMissing
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "distrobox", "list", "--no-color").Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return nil, errors.New(strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, err
	}
	return parseList(out), nil
}

// parseList reads distrobox-list's table: a header, then one row a box,
// the columns parted by "|".
func parseList(out []byte) []Box {
	var boxes []Box
	sc := bufio.NewScanner(bytes.NewReader(out))
	header := true
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) < 4 {
			continue
		}
		for i := range cols {
			cols[i] = strings.TrimSpace(cols[i])
		}
		if header {
			header = false
			if strings.EqualFold(cols[0], "ID") {
				continue
			}
		}
		if cols[1] == "" {
			continue
		}
		boxes = append(boxes, Box{ID: cols[0], Name: cols[1], Status: cols[2], Image: strings.Join(cols[3:], "|")})
	}
	sort.Slice(boxes, func(i, j int) bool { return strings.ToLower(boxes[i].Name) < strings.ToLower(boxes[j].Name) })
	return boxes
}

// EnterCommand is the command that opens a login shell in a box, starting
// it first when it is stopped. distrobox keeps the folder it is run in, so
// the terminal's working directory is the shell's.
func EnterCommand(name string) []string { return []string{"distrobox", "enter", name} }

// CreateCommand creates a box from an image, answering distrobox's
// question about pulling it, then enters it.
func CreateCommand(name, image string) []string {
	return []string{"sh", "-c", `distrobox create --yes --name "$1" --image "$2" && exec distrobox enter "$1"`, "sh", name, image}
}

// RemoveCommand removes a box, asking first in the terminal it runs in.
func RemoveCommand(name string) []string { return []string{"distrobox", "rm", name} }

// Stop stops a running box.
func Stop(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "distrobox", "stop", "--yes", name).CombinedOutput()
	if err != nil && len(out) > 0 {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return err
}

// SuggestedImages are images to offer when creating a box, with the system
// icon each shows.
var SuggestedImages = []struct{ Name, Image string }{
	{"Fedora", "registry.fedoraproject.org/fedora-toolbox:latest"},
	{"Ubuntu", "quay.io/toolbx/ubuntu-toolbox:latest"},
	{"Debian", "quay.io/toolbx-images/debian-toolbox:latest"},
	{"Arch Linux", "quay.io/toolbx/arch-toolbox:latest"},
	{"openSUSE", "registry.opensuse.org/opensuse/distrobox:latest"},
	{"Alpine Linux", "quay.io/toolbx-images/alpine-toolbox:latest"},
	{"Rocky Linux", "quay.io/toolbx-images/rockylinux-toolbox:latest"},
	{"AlmaLinux", "quay.io/toolbx-images/almalinux-toolbox:latest"},
}

// osOfImage guesses a system from an image reference.
func osOfImage(image string) string {
	s := strings.ToLower(image)
	if i := strings.LastIndex(s, "/"); i >= 0 {
		// The repository's own name says more than the registry's:
		// registry.fedoraproject.org/… is Fedora, quay.io/toolbx/arch-… is Arch.
		name := s[i+1:]
		if id := osOfName(name); id != "" {
			return id
		}
	}
	return osOfName(s)
}

func osOfName(s string) string {
	for _, k := range []struct{ id, key string }{
		{"ubuntu", "ubuntu"}, {"debian", "debian"}, {"arch", "arch"}, {"fedora", "fedora"},
		{"opensuse", "opensuse"}, {"opensuse", "suse"}, {"centos", "centos"}, {"rocky", "rocky"},
		{"alma", "alma"}, {"rhel", "ubi"}, {"rhel", "rhel"}, {"alpine", "alpine"}, {"nixos", "nix"},
		{"gentoo", "gentoo"}, {"kali", "kali"}, {"mint", "mint"}, {"manjaro", "manjaro"},
	} {
		if strings.Contains(s, k.key) {
			return k.id
		}
	}
	return ""
}
