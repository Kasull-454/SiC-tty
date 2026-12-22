package terminal

import (
	"reflect"
	"testing"
)

// prompt is a prompt of two rows marked as fish marks it (OSC 133),
// with typed typed at it.
func prompt(typed string) string {
	return "\x1b]133;A\x1b\\~/dir\r\n❯ \x1b]133;B\x1b\\" + typed
}

// ran ends what is typed at the prompt, runs it, and prints output.
func ran(output string) string {
	return "\r\n\x1b]133;C\x1b\\" + output + "\x1b]133;D;0\x1b\\"
}

func TestCommands(t *testing.T) {
	for _, c := range []struct {
		name string
		feed string
		n    int
		want []Command
	}{
		{"none", "plain output\r\n", 5, nil},
		{"two and a prompt", prompt("echo ciao") + ran("ciao\r\n") +
			prompt("") + ran("") +
			prompt("printf 'a\\nb\\n'") + ran("a\r\nb\r\n\r\n") +
			prompt("not run"), 5,
			[]Command{{Input: "echo ciao", Output: "ciao"}, {Input: "printf 'a\\nb\\n'", Output: "a\nb"}}},
		{"the last n", prompt("one") + ran("1\r\n") + prompt("two") + ran("2\r\n") + prompt("three") + ran("3\r\n") + prompt(""), 2,
			[]Command{{Input: "two", Output: "2"}, {Input: "three", Output: "3"}}},
		{"no output", prompt("cd /tmp") + ran("") + prompt(""), 5,
			[]Command{{Input: "cd /tmp", Output: ""}}},
		{"running", prompt("make") + "\r\n\x1b]133;C\x1b\\building\r\n", 5,
			[]Command{{Input: "make", Output: "building", Running: true}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			term, err := New(Options{Conn: newPipe()})
			if err != nil {
				t.Fatal(err)
			}
			defer term.Close()
			term.Feed([]byte(c.feed))
			if got := term.Commands(c.n); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Commands(%d) = %#v, want %#v", c.n, got, c.want)
			}
		})
	}
}
