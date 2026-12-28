package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUnderlinedParses(t *testing.T) {
	for _, k := range osKinds {
		if k.src == nil {
			continue
		}
		if s := underlined(k.id, k.src, ui.RGB(255, 0, 0)); s == boxIcon {
			t.Errorf("%s: did not parse", k.id)
		}
	}
	if s := underlined("", nil, ui.RGB(255, 0, 0)); s == boxIcon {
		t.Error("box: did not parse")
	}
}
