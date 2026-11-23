package distrobox

import "testing"

const listOutput = `ID           | NAME                 | STATUS             | IMAGE
05e2094f6982 | apx-fedora           | Exited (143) 4 days ago | registry.fedoraproject.org/fedora:latest
a3912d31d207 | my-distrobox         | Up 2 hours | registry.fedoraproject.org/fedora-toolbox:latest
7c3e5e26bc00 | Moissanite-Tollbox   | Created            | localhost/my-distrobox:2026-11-05
c5b6b9080a87 | MultiPak-Ubuntu-26.04 | Exited (143) 10 days ago | docker.io/library/ubuntu:latest
`

func TestParseList(t *testing.T) {
	boxes := parseList([]byte(listOutput))
	if len(boxes) != 4 {
		t.Fatalf("got %d boxes, want 4: %+v", len(boxes), boxes)
	}
	want := []struct {
		name    string
		running bool
		os      string
	}{
		{"apx-fedora", false, "fedora"},
		{"Moissanite-Tollbox", false, ""},
		{"MultiPak-Ubuntu-26.04", false, "ubuntu"},
		{"my-distrobox", true, "fedora"},
	}
	for i, w := range want {
		b := boxes[i]
		if b.Name != w.name || b.Running() != w.running || b.OS() != w.os {
			t.Errorf("box %d = %q running %v os %q, want %q %v %q", i, b.Name, b.Running(), b.OS(), w.name, w.running, w.os)
		}
	}
	if boxes[0].Status != "Exited (143) 4 days ago" {
		t.Errorf("status %q", boxes[0].Status)
	}
}

func TestParseListEmpty(t *testing.T) {
	if got := parseList([]byte("ID | NAME | STATUS | IMAGE\n")); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestOSOfImage(t *testing.T) {
	for image, want := range map[string]string{
		"quay.io/toolbx/arch-toolbox:latest":              "arch",
		"registry.opensuse.org/opensuse/distrobox:latest": "opensuse",
		"quay.io/toolbx-images/rockylinux-toolbox:latest": "rocky",
		"registry.access.redhat.com/ubi9/toolbox":         "rhel",
		"ghcr.io/ublue-os/bazzite-arch:latest":            "arch",
		"localhost/something:1":                           "",
	} {
		if got := osOfImage(image); got != want {
			t.Errorf("osOfImage(%q) = %q, want %q", image, got, want)
		}
	}
}
