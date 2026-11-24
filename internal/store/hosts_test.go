package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSSHGoHosts(t *testing.T) {
	dir := t.TempDir()
	if hosts, _, err := sshgoHostsIn(dir); err != nil || hosts != nil {
		t.Fatalf("no sshgo: got %v, %v", hosts, err)
	}
	state := `{"hosts":[{"id":"a1","name":"Zima","host":"serverino","port":22,"user":"omar","auth":"password","savePassword":true},{"id":"","host":"x"}]}`
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
	hosts, known, err := sshgoHostsIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 || hosts[0].ID != "a1" || !hosts[0].FromSSHGo || !hosts[0].SavePassword {
		t.Fatalf("hosts = %+v", hosts)
	}
	if known != filepath.Join(dir, "known_hosts") {
		t.Fatalf("known = %q", known)
	}
}

func TestSSHTabsNeedTheirHost(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := State{Hosts: []Host{{ID: "h1", Host: "a"}}, Tabs: []TabSpec{{Kind: KindSSH, Host: "h1"}, {Kind: KindSSH, Host: "gone"}}}
	if err := saveTo(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := loadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tabs) != 1 || got.Tabs[0].Host != "h1" || got.Hosts[0].Port != 22 || got.Hosts[0].Auth != AuthPassword {
		t.Fatalf("got %+v", got)
	}
}
