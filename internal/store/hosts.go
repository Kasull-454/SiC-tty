package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Authentication methods a host signs in with.
const (
	AuthPassword = "password"
	AuthKey      = "key"
	AuthAgent    = "agent"
)

// Host is a machine SiC-tty reaches over SSH, as sshgo keeps them.
type Host struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	User         string `json:"user"`
	OS           string `json:"os,omitempty"`   // the system it runs, as the app names them
	Auth         string `json:"auth,omitempty"` // AuthPassword, AuthKey or AuthAgent
	KeyPath      string `json:"keyPath,omitempty"`
	SavePassword bool   `json:"savePassword,omitempty"`
	// SavePassphrase keeps the private key's passphrase, when it has one, in
	// the system's credential store.
	SavePassphrase bool `json:"savePassphrase,omitempty"`
	// FromSSHGo marks a host imported from sshgo, whose saved secrets may
	// still be in sshgo's part of the credential store.
	FromSSHGo bool `json:"fromSSHGo,omitempty"`
}

// UsesKey reports whether the host signs in with a private key.
func (h Host) UsesKey() bool { return h.Auth == AuthKey }

// UsesAgent reports whether the host signs in with the user's SSH agent.
func (h Host) UsesAgent() bool { return h.Auth == AuthAgent }

// Address is the host's address for a terminal or a tooltip, as
// "user@host:port".
func (h Host) Address() string {
	address := h.Host
	if h.Port != 0 && h.Port != 22 {
		address = joinHostPort(h.Host, h.Port)
	}
	if h.User != "" {
		address = h.User + "@" + address
	}
	return address
}

// Endpoint is the host and port to dial, "host:port" with 22 when the
// port is unset.
func (h Host) Endpoint() string {
	port := h.Port
	if port == 0 {
		port = 22
	}
	return joinHostPort(h.Host, port)
}

func joinHostPort(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// Host is the saved host with an id.
func (s State) Host(id string) (Host, bool) {
	if i := s.HostIndex(id); i >= 0 {
		return s.Hosts[i], true
	}
	return Host{}, false
}

// HostIndex is the index of a host in Hosts, -1 for none.
func (s State) HostIndex(id string) int {
	for i, h := range s.Hosts {
		if h.ID == id {
			return i
		}
	}
	return -1
}

// NewHost makes a host, with an id of its own, and the defaults an address
// alone leaves out: port 22, and its name "user@host".
func NewHost(name, host string, port int, user string) (Host, error) {
	id, err := NewID()
	if err != nil {
		return Host{}, err
	}
	h := Host{ID: id, Name: strings.TrimSpace(name), Host: strings.TrimSuffix(strings.TrimSpace(host), "."), Port: port,
		User: strings.TrimSpace(user), Auth: AuthPassword}
	if h.Port == 0 {
		h.Port = 22
	}
	if h.Name == "" {
		h.Name = h.Host
		if h.User != "" {
			h.Name = h.User + "@" + h.Host
		}
	}
	return h, nil
}

// NewID returns an id for a host: 8 random bytes in hex.
func NewID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// SSHGoHosts reads the hosts sshgo keeps, for SiC-tty to take them over,
// and the known_hosts file of the keys sshgo trusted. It gives no hosts,
// and no error, when sshgo was never used.
func SSHGoHosts() (hosts []Host, knownHosts string, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, "", err
	}
	return sshgoHostsIn(filepath.Join(dir, "sshgo"))
}

func sshgoHostsIn(dir string) ([]Host, string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	var s struct {
		Hosts []Host `json:"hosts"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, "", err
	}
	hosts := s.Hosts[:0]
	for _, h := range s.Hosts {
		if h.ID == "" || h.Host == "" {
			continue
		}
		h.FromSSHGo = true
		hosts = append(hosts, h)
	}
	return hosts, filepath.Join(dir, "known_hosts"), nil
}
