// Package konsole reads KDE Konsole's color schemes (.colorscheme files)
// and its profiles, so that SiC-tty can show the terminal colors
// KDE uses.
package konsole

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// RGB is a color of a scheme.
type RGB struct{ R, G, B uint8 }

// Scheme is a Konsole color scheme: the text and its background, and the
// sixteen colors of programs (Color0…Color7, then their intense kinds).
type Scheme struct {
	Name        string // the file's name, without .colorscheme: what profiles refer to
	Description string // the name Konsole shows
	Path        string
	Foreground  RGB
	Background  RGB
	Palette     [16]RGB
	// Opacity is the background's, from 0 to 1.
	Opacity float64
}

// Title is the scheme's name as Konsole shows it.
func (s Scheme) Title() string {
	if s.Description != "" {
		return s.Description
	}
	return s.Name
}

// Dark reports whether the scheme's background is dark.
func (s Scheme) Dark() bool {
	b := s.Background
	return 0.2126*float64(b.R)+0.7152*float64(b.G)+0.0722*float64(b.B) < 128
}

// Dirs are the folders Konsole reads schemes and profiles from, the
// user's first: $XDG_DATA_HOME/konsole, then each of $XDG_DATA_DIRS.
func Dirs() []string {
	var dirs []string
	home, _ := os.UserHomeDir()
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		dirs = append(dirs, filepath.Join(d, "konsole"))
	} else if home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "konsole"))
	}
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	for _, d := range filepath.SplitList(data) {
		if d != "" {
			dirs = append(dirs, filepath.Join(d, "konsole"))
		}
	}
	return dirs
}

// Schemes returns every scheme in dirs, the first of a name winning, by
// title.
func Schemes(dirs []string) []Scheme {
	seen := map[string]bool{}
	var out []Scheme
	for _, dir := range dirs {
		matches, _ := filepath.Glob(filepath.Join(dir, "*.colorscheme"))
		for _, path := range matches {
			name := strings.TrimSuffix(filepath.Base(path), ".colorscheme")
			if seen[name] {
				continue
			}
			s, err := ReadFile(path)
			if err != nil {
				continue
			}
			seen[name] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Title()) < strings.ToLower(out[j].Title()) })
	return out
}

// Find returns the scheme of a name in dirs.
func Find(dirs []string, name string) (Scheme, error) {
	for _, dir := range dirs {
		path := filepath.Join(dir, name+".colorscheme")
		if _, err := os.Stat(path); err == nil {
			return ReadFile(path)
		}
	}
	return Scheme{}, fmt.Errorf("konsole: no color scheme %q", name)
}

// ReadFile reads a scheme from its file.
func ReadFile(path string) (Scheme, error) {
	f, err := os.Open(path)
	if err != nil {
		return Scheme{}, err
	}
	defer f.Close()
	s, err := Parse(f)
	s.Name = strings.TrimSuffix(filepath.Base(path), ".colorscheme")
	s.Path = path
	return s, err
}

// Parse reads a scheme. Konsole's own default colors stand for the keys a
// file leaves out.
func Parse(r io.Reader) (Scheme, error) {
	ini, err := parseINI(r)
	if err != nil {
		return Scheme{}, err
	}
	s := defaultScheme()
	color := func(section string, into *RGB) {
		if v, ok := ini[section]["Color"]; ok {
			if c, ok := parseRGB(v); ok {
				*into = c
			}
		}
	}
	color("Foreground", &s.Foreground)
	color("Background", &s.Background)
	found := false
	for i := range 8 {
		if _, ok := ini["Color"+strconv.Itoa(i)]; ok {
			found = true
		}
		color("Color"+strconv.Itoa(i), &s.Palette[i])
		color("Color"+strconv.Itoa(i)+"Intense", &s.Palette[8+i])
	}
	if _, ok := ini["Background"]; !ok && !found {
		return Scheme{}, errors.New("konsole: not a color scheme")
	}
	g := ini["General"]
	s.Description = g["Description"]
	if v, err := strconv.ParseFloat(g["Opacity"], 64); err == nil && v >= 0 && v <= 1 {
		s.Opacity = v
	}
	return s, nil
}

// defaultScheme is Konsole's Breeze, the colors of a scheme's missing keys.
func defaultScheme() Scheme {
	return Scheme{
		Foreground: RGB{252, 252, 252},
		Background: RGB{35, 38, 39},
		Palette: [16]RGB{
			{35, 38, 39}, {237, 21, 21}, {17, 209, 22}, {246, 116, 0},
			{29, 153, 243}, {155, 89, 182}, {26, 188, 156}, {252, 252, 252},
			{127, 140, 141}, {192, 57, 43}, {28, 220, 154}, {253, 188, 75},
			{61, 174, 233}, {142, 68, 173}, {22, 160, 133}, {255, 255, 255},
		},
		Opacity: 1,
	}
}

// parseRGB reads "r,g,b", as Konsole writes colors.
func parseRGB(v string) (RGB, bool) {
	parts := strings.Split(strings.TrimSpace(v), ",")
	if len(parts) < 3 {
		return RGB{}, false
	}
	var c [3]uint8
	for i := range 3 {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 || n > 255 {
			return RGB{}, false
		}
		c[i] = uint8(n)
	}
	return RGB{c[0], c[1], c[2]}, true
}

// parseINI reads KDE's INI files: sections of key=value lines.
func parseINI(r io.Reader) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	section := ""
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";"):
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			section = line[1 : len(line)-1]
			if out[section] == nil {
				out[section] = map[string]string{}
			}
		default:
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			if out[section] == nil {
				out[section] = map[string]string{}
			}
			out[section][strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, sc.Err()
}

// Profile is what SiC-tty takes of a Konsole profile.
type Profile struct {
	File        string // the file's name, without .profile: what konsolerc refers to
	Name        string
	ColorScheme string // a scheme's Name; "" for Konsole's default
	// FontFamily and FontSize are the profile's font, when it has one.
	FontFamily string
	FontSize   float64
	Command    string
}

// DefaultProfileName is the file name, without .profile, of the profile
// konsolerc names as the default.
func DefaultProfileName() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	f, err := os.Open(filepath.Join(cfg, "konsolerc"))
	if err != nil {
		return "", err
	}
	rc, err := parseINI(f)
	f.Close()
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(rc["Desktop Entry"]["DefaultProfile"], ".profile")
	if name == "" {
		return "", errors.New("konsole: no default profile")
	}
	return name, nil
}

// DefaultProfile reads the profile konsolerc names as the default.
func DefaultProfile() (Profile, error) {
	name, err := DefaultProfileName()
	if err != nil {
		return Profile{}, err
	}
	return FindProfile(name)
}

// FindProfile reads a profile by its file name, without .profile, from the
// first of Dirs that has it.
func FindProfile(name string) (Profile, error) {
	for _, dir := range Dirs() {
		p, err := readProfile(filepath.Join(dir, name+".profile"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return p, err
	}
	return Profile{}, fmt.Errorf("konsole: profile %q not found", name)
}

// Profiles are the profiles in Dirs, a name once, sorted by the name
// Konsole shows.
func Profiles() []Profile {
	var out []Profile
	seen := map[string]bool{}
	for _, dir := range Dirs() {
		files, _ := filepath.Glob(filepath.Join(dir, "*.profile"))
		for _, path := range files {
			name := strings.TrimSuffix(filepath.Base(path), ".profile")
			if seen[name] {
				continue
			}
			seen[name] = true
			if p, err := readProfile(path); err == nil {
				out = append(out, p)
			}
		}
	}
	slices.SortFunc(out, func(a, b Profile) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func readProfile(path string) (Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return Profile{}, err
	}
	defer f.Close()
	p, err := parseProfile(f)
	if err != nil {
		return Profile{}, err
	}
	p.File = strings.TrimSuffix(filepath.Base(path), ".profile")
	if p.Name == "" {
		p.Name = p.File
	}
	return p, nil
}

func parseProfile(r io.Reader) (Profile, error) {
	ini, err := parseINI(r)
	if err != nil {
		return Profile{}, err
	}
	p := Profile{
		Name:        ini["General"]["Name"],
		ColorScheme: ini["Appearance"]["ColorScheme"],
		Command:     ini["General"]["Command"],
	}
	// Qt's font string: family,pointSize,pixelSize,…
	if font := ini["Appearance"]["Font"]; font != "" {
		parts := strings.Split(font, ",")
		p.FontFamily = strings.TrimSpace(parts[0])
		if len(parts) > 1 {
			if pt, err := strconv.ParseFloat(parts[1], 64); err == nil && pt > 0 {
				// Points at 96 DPI, as Qt draws them, in the pixels SiC-tty sizes text in.
				p.FontSize = float64(int(pt*96/72*2+0.5)) / 2
			}
		}
	}
	return p, nil
}
