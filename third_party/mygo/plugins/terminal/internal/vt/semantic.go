package vt

import (
	"runtime"
	"strings"
	"unsafe"
)

// What the shell says the screen holds, with its semantic prompts (OSC
// 133), which Ghostty keeps on the rows and the cells: a prompt, what the
// user typed, the output of the command. Rows are counted from the top of
// the scrollback (GHOSTTY_POINT_TAG_SCREEN).

const rowDataSemanticPrompt = 6

// RowPrompt is a GhosttyRowSemanticPrompt: whether a row holds a prompt.
type RowPrompt int32

const (
	RowNoPrompt RowPrompt = iota
	// RowPromptStart is the first row of a prompt (OSC 133;A).
	RowPromptStart
	// RowPromptContinuation is a further row of a prompt or of what is
	// typed at it, as a prompt of two lines or a command of several.
	RowPromptContinuation
)

// Semantic is a GhosttyCellSemanticContent: what a cell holds.
type Semantic int

const (
	SemanticOutput Semantic = iota
	SemanticInput
	SemanticPrompt
)

// ScreenRows returns how many rows the scrollback and the screen hold.
func (t *Terminal) ScreenRows() int {
	_, rows := t.Size()
	return t.ScrollbackRows() + rows
}

// screenRef returns the cell at column x of row y, counted from the top of
// the scrollback.
func (t *Terminal) screenRef(x, y int) (GridRef, bool) {
	ref := GridRef{size: unsafe.Sizeof(GridRef{})}
	p := point{tag: pointScreen, x: uint16(max(0, min(x, 0xFFFF))), y: uint32(max(y, 0))}
	return ref, terminalGridRef(t.h, p, &ref) == 0
}

// RowPromptAt returns whether row y, counted from the top of the
// scrollback, holds a prompt.
func (t *Terminal) RowPromptAt(y int) RowPrompt {
	ref, found := t.screenRef(0, y)
	if !found {
		return RowNoPrompt
	}
	var row uint64
	if !ok(call(fnGridRefRow, uintptr(unsafe.Pointer(&ref)), uintptr(unsafe.Pointer(&row)))) {
		return RowNoPrompt
	}
	var v RowPrompt
	if !ok(call(fnRowData, uintptr(row), rowDataSemanticPrompt, uintptr(unsafe.Pointer(&v)))) {
		return RowNoPrompt
	}
	return v
}

// RowInput returns the text of row y, counted from the top of the
// scrollback, that the cells holding what the user typed show, and
// whether the row wraps onto the next.
func (t *Terminal) RowInput(y int) (text string, wrap bool) {
	cols, _ := t.Size()
	var b strings.Builder
	var buf [16]uint32
	spaces := 0
	for x := range cols {
		ref, found := t.screenRef(x, y)
		if !found {
			break
		}
		var raw uint64
		if !ok(call(fnGridRefCell, uintptr(unsafe.Pointer(&ref)), uintptr(unsafe.Pointer(&raw)))) {
			continue
		}
		if Semantic(cell.semantic.of(raw)) != SemanticInput {
			continue
		}
		if w := Wide(cell.wide.of(raw)); w == SpacerTail || w == SpacerHead {
			continue
		}
		var n uintptr
		if !ok(call(fnGridRefGraphemes, uintptr(unsafe.Pointer(&ref)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))) || n == 0 {
			spaces++ // kept only between words
			continue
		}
		if b.Len() > 0 {
			b.WriteString(strings.Repeat(" ", spaces))
		}
		spaces = 0
		for _, r := range buf[:n] {
			b.WriteRune(rune(r))
		}
	}
	if ref, found := t.screenRef(0, y); found {
		var row uint64
		if ok(call(fnGridRefRow, uintptr(unsafe.Pointer(&ref)), uintptr(unsafe.Pointer(&row)))) {
			call(fnRowData, uintptr(row), rowDataWrap, uintptr(unsafe.Pointer(&wrap)))
		}
	}
	return b.String(), wrap
}

// RowsText returns the text of rows from up to to (excluded), counted
// from the top of the scrollback, with soft-wrapped lines joined and
// trailing spaces trimmed, as a selection of them copies.
func (t *Terminal) RowsText(from, to int) string {
	if to <= from {
		return ""
	}
	cols, _ := t.Size()
	start, ok1 := t.screenRef(0, from)
	end, ok2 := t.screenRef(cols-1, to-1)
	if !ok1 || !ok2 {
		return ""
	}
	sel := &Selection{size: unsafe.Sizeof(Selection{}), start: start, end: end}
	opts := selectionFormatOptions{size: unsafe.Sizeof(selectionFormatOptions{}), unwrap: true, trim: true, selection: uintptr(unsafe.Pointer(sel))}
	var p, n uintptr
	r := selectionFormatAlloc(t.h, 0, opts, &p, &n)
	runtime.KeepAlive(sel)
	if r != 0 {
		return ""
	}
	s := goString(p, n)
	if p != 0 {
		call(fnFree, 0, p, n)
	}
	return s
}
