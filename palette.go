package main

// The palette follows kero (MIT): https://github.com/egoist/kero

import (
	"hash/fnv"
	"strings"

	"github.com/egoist/mygo/ui"

	liblook "github.com/Kasull-454/libchiyuki/look"
)

// palette is kero's colors, for the light and the dark appearance.
type palette struct {
	// Palette is the colors libchiyuki's surfaces take (package look of libchiyuki).
	liblook.Palette

	sidebar      ui.Color
	rowSelBorder ui.Color
	rowShadow    ui.Color

	cardBorder ui.Color
	cardDim    ui.Color
	edge       ui.Color
	edgeHigh   ui.Color
	veil       ui.Color
	buttonBg   ui.Color

	controlLight ui.Color

	attnSoft ui.Color
	done     ui.Color
	onDone   ui.Color

	kbd       ui.Color
	kbdBorder ui.Color
}

var lightPalette = palette{
	Palette: liblook.Palette{
		Text:          ui.Hex("#1d1d1f"),
		TextMuted:     ui.Hex("#6e6e78"),
		TextFaint:     ui.Hex("#a3a3ad"),
		RowHover:      ui.RGBA(0, 0, 0, 0.04),
		RowSelected:   ui.Hex("#ffffff"),
		Card:          ui.Hex("#ffffff"),
		CardShadow:    ui.RGBA(0, 0, 0, 0.07),
		CardShadow2:   ui.RGBA(0, 0, 0, 0.035),
		FloatShadow:   ui.RGBA(20, 20, 40, 0.14),
		Control:       ui.Hex("#ffffff"),
		ControlHover:  ui.Hex("#f7f7f9"),
		ControlShadow: true,
		Divider:       ui.RGBA(0, 0, 0, 0.06),
		Chip:          ui.RGBA(0, 0, 0, 0.045),
		Attention:     ui.Hex("#c27b0f"),
		Danger:        ui.Hex("#d93a35"),
		Accent:        ui.Hex("#3b6cf6"),
		Overlay:       ui.RGBA(10, 10, 30, 0.12),
		Popover:       ui.Hex("#ffffff"),
	},
	sidebar:      ui.Hex("#eceef4"),
	rowSelBorder: ui.RGBA(0, 0, 0, 0.05),
	rowShadow:    ui.RGBA(20, 20, 50, 0.08),

	cardBorder: ui.RGBA(0, 0, 0, 0.07),
	cardDim:    ui.RGBA(255, 255, 255, 0.58),
	veil:       ui.RGBA(250, 248, 252, 0.28),
	buttonBg:   ui.Hex("#ffffff"),

	attnSoft: ui.RGBA(232, 154, 40, 0.13),
	done:     ui.Hex("#1d1d1f"),
	onDone:   ui.Hex("#ffffff"),

	kbd:       ui.RGBA(0, 0, 0, 0.04),
	kbdBorder: ui.RGBA(0, 0, 0, 0.09),
}

var darkPalette = palette{
	Palette: liblook.Palette{
		Dark:         true,
		Text:         ui.Hex("#ececf0"),
		TextMuted:    ui.Hex("#a9a9b4"),
		TextFaint:    ui.Hex("#83838f"),
		RowHover:     ui.RGBA(255, 255, 255, 0.05),
		RowSelected:  ui.RGBA(255, 255, 255, 0.10),
		Card:         ui.Hex("#232328"),
		CardShadow:   ui.RGBA(0, 0, 0, 0.35),
		CardShadow2:  ui.RGBA(0, 0, 0, 0.2),
		FloatShadow:  ui.RGBA(0, 0, 0, 0.45),
		Control:      ui.Hex("#404047"),
		ControlHover: ui.Hex("#4a4a52"),
		Divider:      ui.RGBA(255, 255, 255, 0.07),
		Chip:         ui.RGBA(255, 255, 255, 0.07),
		Attention:    ui.Hex("#f0a33a"),
		Danger:       ui.Hex("#ff6961"),
		Accent:       ui.Hex("#6b93ff"),
		Overlay:      ui.RGBA(0, 0, 0, 0.35),
		Popover:      ui.Hex("#232327"),
	},
	sidebar:      ui.Hex("#141418"),
	rowSelBorder: ui.RGBA(255, 255, 255, 0.06),
	rowShadow:    ui.RGBA(0, 0, 0, 0.25),

	cardBorder:   ui.RGBA(255, 255, 255, 0.08),
	cardDim:      ui.RGBA(35, 35, 40, 0.5),
	veil:         ui.RGBA(14, 13, 18, 0.42),
	edge:         ui.RGBA(255, 255, 255, 0.075),
	edgeHigh:     ui.RGBA(255, 255, 255, 0.11),
	buttonBg:     ui.Hex("#404047"),
	controlLight: ui.RGBA(255, 255, 255, 0.09),

	attnSoft: ui.RGBA(240, 163, 58, 0.15),
	done:     ui.Hex("#ececf0"),
	onDone:   ui.Hex("#161618"),

	kbd:       ui.RGBA(255, 255, 255, 0.06),
	kbdBorder: ui.RGBA(255, 255, 255, 0.1),
}

// hostColors mark each host, picked from its name so that it keeps its
// color from run to run.
var hostColors = map[string][2]ui.Color{
	"red":    {ui.Hex("#d9453b"), ui.Hex("#ff7a70")},
	"orange": {ui.Hex("#dc6a1f"), ui.Hex("#ff9d5c")},
	"amber":  {ui.Hex("#b8860b"), ui.Hex("#f2c14e")},
	"green":  {ui.Hex("#3a8f47"), ui.Hex("#6fd27c")},
	"teal":   {ui.Hex("#13897b"), ui.Hex("#4fd1c0")},
	"blue":   {ui.Hex("#3b6cf6"), ui.Hex("#7b9fff")},
	"purple": {ui.Hex("#8257e6"), ui.Hex("#b493ff")},
	"pink":   {ui.Hex("#cf4c7c"), ui.Hex("#f58fb5")},
}

var hostColorNames = []string{"red", "orange", "amber", "green", "teal", "blue", "purple", "pink"}

// hostColor is the color that marks a host.
func hostColor(pal *palette, name string) ui.Color {
	f := fnv.New32a()
	f.Write([]byte(strings.ToLower(name)))
	c := hostColors[hostColorNames[f.Sum32()%uint32(len(hostColorNames))]]
	if pal.Dark {
		return c[1]
	}
	return c[0]
}

// okColor says a connection is up.
func okColor(pal *palette) ui.Color {
	if pal.Dark {
		return hostColors["green"][1]
	}
	return hostColors["green"][0]
}
