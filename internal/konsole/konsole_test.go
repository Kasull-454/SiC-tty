package konsole

import (
	"strings"
	"testing"
)

const nordic = `[Background]
Color=46,52,64

[BackgroundIntense]
Color=46,52,64

[Color0]
Color=59,66,82

[Color0Intense]
Color=76,86,106

[Color1]
Color=191,97,106

[Color4Intense]
Color=129,161,193

[Foreground]
Color=216,222,233

[General]
Blur=false
Description=Nordic
Opacity=0.9
`

func TestParse(t *testing.T) {
	s, err := Parse(strings.NewReader(nordic))
	if err != nil {
		t.Fatal(err)
	}
	if s.Background != (RGB{46, 52, 64}) || s.Foreground != (RGB{216, 222, 233}) {
		t.Errorf("bg %v fg %v", s.Background, s.Foreground)
	}
	if s.Palette[0] != (RGB{59, 66, 82}) || s.Palette[8] != (RGB{76, 86, 106}) || s.Palette[1] != (RGB{191, 97, 106}) || s.Palette[12] != (RGB{129, 161, 193}) {
		t.Errorf("palette %v", s.Palette)
	}
	// Missing keys keep Breeze's.
	if s.Palette[2] != defaultScheme().Palette[2] {
		t.Errorf("Color2 = %v", s.Palette[2])
	}
	if s.Description != "Nordic" || s.Opacity != 0.9 || !s.Dark() {
		t.Errorf("description %q opacity %v dark %v", s.Description, s.Opacity, s.Dark())
	}
}

func TestParseNotAScheme(t *testing.T) {
	if _, err := Parse(strings.NewReader("[General]\nName=x\n")); err == nil {
		t.Fatal("no error")
	}
}

func TestParseProfile(t *testing.T) {
	p, err := parseProfile(strings.NewReader(`[Appearance]
ColorScheme=Chiyuki
Font=MesloLGM Nerd Font Mono,10,-1,5,400,0,0,0,0,0,0,0,0,0,0,1,,0,0

[General]
Command=/usr/bin/fish
Name=Omar
`))
	if err != nil {
		t.Fatal(err)
	}
	if p.ColorScheme != "Chiyuki" || p.FontFamily != "MesloLGM Nerd Font Mono" || p.Command != "/usr/bin/fish" || p.Name != "Omar" {
		t.Errorf("%+v", p)
	}
	if p.FontSize != 13.5 {
		t.Errorf("size %v, want 13.5 (10pt)", p.FontSize)
	}
}
