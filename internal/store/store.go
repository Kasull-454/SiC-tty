// Package store keeps SiC-tty's settings and the tabs it had open between
// runs.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Tab kinds: a shell on the host, one inside a distrobox, or one on a
// saved host over SSH.
const (
	KindHost = "host"
	KindBox  = "box"
	KindSSH  = "ssh"
)

// TabSpec is what reopens a tab: where its shell runs and the folder it
// was in.
type TabSpec struct {
	Kind string `json:"kind"`
	Box  string `json:"box,omitempty"`  // the distrobox's name, for KindBox
	Host string `json:"host,omitempty"` // the saved host's id, for KindSSH
	Dir  string `json:"dir,omitempty"`
}

// State is what SiC-tty remembers: the window's layout, the settings, and
// the tabs open when it quit.
type State struct {
	SidebarWidth  float32 `json:"sidebarWidth,omitempty"`
	SidebarHidden bool    `json:"sidebarHidden,omitempty"`
	// SidebarPinned keeps the sidebar open over the terminal, which makes
	// room for it, rather than closing it once a tab is chosen.
	SidebarPinned bool `json:"sidebarPinned,omitempty"`
	// Opacity is how opaque the windows are, in percent: below 100 they
	// are translucent, and KWin blurs behind them. 0 is 100.
	Opacity int `json:"opacity,omitempty"`

	Appearance string  `json:"appearance,omitempty"` // "system", "light" or "dark"
	Theme      string  `json:"theme,omitempty"`      // see the app's themes: "mist", "konsole:Name", "ghostty:Name"…
	FontFamily string  `json:"fontFamily,omitempty"` // "" is the system's monospaced font
	FontSize   float64 `json:"fontSize,omitempty"`
	Cursor     string  `json:"cursor,omitempty"` // "block", "bar" or "underline"
	NoBlink    bool    `json:"noBlink,omitempty"`
	Language   string  `json:"language,omitempty"`   // "system", "en" or "it"
	NoVibrancy bool    `json:"noVibrancy,omitempty"` // keep the window opaque
	// WindowButtons is the size of the window controls: "s", "m", "l" or
	// "xl", 80%, 100%, 125% and 150% of their size; "" is "m".
	WindowButtons string `json:"windowButtons,omitempty"`
	// CloseBehavior is what the main window's close button does: "quit"
	// ends SiC-tty, "tray" leaves it running in the notification area.
	CloseBehavior string `json:"closeBehavior,omitempty"`
	// Shell is the program a tab on the host runs, as a login shell; ""
	// is the user's ($SHELL).
	Shell string `json:"shell,omitempty"`
	// KonsoleProfile is the Konsole profile, by file name without
	// .profile, that "Follow Konsole" takes its colors and font from; ""
	// is Konsole's default profile.
	KonsoleProfile string `json:"konsoleProfile,omitempty"`

	// NoRestore opens one shell at launch instead of the tabs of the last
	// run.
	NoRestore bool `json:"noRestore,omitempty"`
	// StopBoxes stops a distrobox when its last tab closes; without it the
	// container keeps running, as distrobox leaves it.
	StopBoxes bool      `json:"stopBoxes,omitempty"`
	Tabs      []TabSpec `json:"tabs,omitempty"`
	Selected  int       `json:"selected,omitempty"`

	// Hosts are the machines the sidebar's SSH section lists.
	Hosts []Host `json:"hosts,omitempty"`
	// SSHGoImported is set once sshgo's hosts were taken over, for hosts
	// the user deletes not to come back.
	SSHGoImported bool `json:"sshgoImported,omitempty"`
	// SSHClosed folds the sidebar's SSH section.
	SSHClosed bool `json:"sshClosed,omitempty"`
}

func (s *State) fillDefaults() {
	if s.Appearance == "" {
		s.Appearance = "system"
	}
	if s.Language == "" {
		s.Language = "system"
	}
	if s.FontSize == 0 {
		s.FontSize = 13
	}
	if s.Cursor == "" {
		s.Cursor = "block"
	}
	if s.CloseBehavior == "" {
		s.CloseBehavior = "quit"
	}
	for i := range s.Hosts {
		h := &s.Hosts[i]
		if h.Port == 0 {
			h.Port = 22
		}
		if h.Auth != AuthKey && h.Auth != AuthAgent {
			h.Auth = AuthPassword
		}
	}
	if s.WindowButtons == "" {
		s.WindowButtons = "m"
	}
}

// Edition is the folder of this build's files: the testing edition keeps
// its own, beside the stable one's ("sic-tty"), so that both run side by
// side.
const Edition = "sic-tty-testing"

// stable is the stable edition's folder, which the testing edition starts
// from.
const stable = "sic-tty"

// Dir is the folder SiC-tty keeps its files in: Edition under the user's
// configuration directory. The testing edition's first run copies there
// the stable edition's settings, tabs and trusted host keys.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, Edition)
	importStable(filepath.Join(base, stable), dir)
	return dir, nil
}

var importOnce sync.Once

// importStable copies the stable edition's files into dir, once, where dir
// is not there yet.
func importStable(from, dir string) {
	importOnce.Do(func() {
		if from == dir {
			return
		}
		if _, err := os.Stat(dir); err == nil {
			return
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return
		}
		for _, name := range []string{"state.json", "known_hosts"} {
			data, err := os.ReadFile(filepath.Join(from, name))
			if err != nil {
				continue
			}
			_ = os.WriteFile(filepath.Join(dir, name), data, 0o600)
		}
	})
}

// Path is the file the state is saved in.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "state.json"), nil
}

// Load reads the state, and gives the defaults when the file is not there
// yet.
func Load() (State, error) {
	path, err := Path()
	if err != nil {
		var s State
		s.fillDefaults()
		return s, err
	}
	return loadFrom(path)
}

func loadFrom(path string) (State, error) {
	var s State
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s.fillDefaults()
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	tabs := s.Tabs[:0]
	for _, t := range s.Tabs {
		if t.Kind == KindHost || (t.Kind == KindBox && t.Box != "") || (t.Kind == KindSSH && s.HostIndex(t.Host) >= 0) {
			tabs = append(tabs, t)
		}
	}
	s.Tabs = tabs
	s.fillDefaults()
	return s, err
}

// Save writes the state, through a temporary file so that a crash never
// leaves half of it.
func (s State) Save() error {
	path, err := Path()
	if err != nil {
		return err
	}
	return saveTo(path, s)
}

func saveTo(path string, s State) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
