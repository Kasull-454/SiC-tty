package terminal

import (
	"strings"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
)

// Command is a command the shell ran and what it printed, as the shell
// marks them with semantic prompts (OSC 133): fish does on its own, bash
// and zsh with a shell integration. (SiC-tty's addition to MyGo.)
type Command struct {
	// Input is the command line, its lines joined with newlines.
	Input string
	// Output is what the command printed, as the terminal shows it, with
	// soft-wrapped lines joined and trailing spaces and blank lines
	// trimmed.
	Output string
	// Running reports that the command has not ended: no prompt follows
	// it yet.
	Running bool
}

// Commands returns the last n commands the screen and its scrollback
// show, the oldest first, or fewer: none while a full-screen program
// shows, or when the shell marks no prompts. A command typed at the
// prompt and not run yet is not among them.
func (t *Terminal) Commands(n int) []Command {
	t.mu.Lock()
	defer t.mu.Unlock()
	term := t.term
	if term == nil || term.AltScreen() || n <= 0 {
		return nil
	}
	rows := term.ScreenRows()
	// Rows below the cursor's are the screen's, empty.
	_, cy := term.Cursor()
	cursor := term.ScrollbackRows() + cy
	// The rows where prompts start, from the bottom up: one more than n,
	// for the last command's end, and the prompt being typed at.
	var starts []int
	for y := rows - 1; y >= 0 && len(starts) <= n; y-- {
		if term.RowPromptAt(y) == vt.RowPromptStart {
			starts = append(starts, y)
		}
	}
	var out []Command
	for i := len(starts) - 1; i >= 0; i-- {
		start, end := starts[i], min(rows, cursor+1)
		last := i == 0
		if !last {
			end = starts[i-1]
		}
		// The prompt's rows, with what was typed at it.
		y := start
		var input strings.Builder
		joined := true
		for ; y < end && (y == start || term.RowPromptAt(y) == vt.RowPromptContinuation); y++ {
			text, wrap := term.RowInput(y)
			if text != "" {
				if input.Len() > 0 && !joined {
					input.WriteByte('\n')
				}
				input.WriteString(text)
				joined = wrap
			}
		}
		cmd := strings.TrimSpace(input.String())
		if cmd == "" {
			continue
		}
		if last && y >= end {
			continue // typed at the prompt, not run
		}
		output := strings.TrimRight(term.RowsText(y, end), " \n")
		out = append(out, Command{Input: cmd, Output: output, Running: last})
	}
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out
}

// Selection returns the selected text, "" for none. (SiC-tty's addition
// to MyGo, for the app's own Copy, as from a menu bar.)
func (t *Terminal) Selection() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.term == nil {
		return ""
	}
	text, _ := t.term.SelectionText()
	return text
}

// SelectAll selects the screen and the scrollback, as ActionSelectAll.
// (SiC-tty's addition to MyGo.)
func (t *Terminal) SelectAll() {
	t.mu.Lock()
	if t.term != nil {
		if s, ok := t.term.SelectAll(); ok {
			t.term.SetSelection(&s)
		}
	}
	t.mu.Unlock()
	t.redraw()
}

// AltScreen reports whether a full-screen program shows, whose screen
// ClearScreen leaves alone. (SiC-tty's addition to MyGo.)
func (t *Terminal) AltScreen() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.term != nil && t.term.AltScreen()
}
