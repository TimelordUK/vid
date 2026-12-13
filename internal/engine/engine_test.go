package engine

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/TimelordUK/vid/key"
	"github.com/TimelordUK/vid/vidtest"
)

// TestCases holds the engine to every case file: the same spec the nvim oracle checks.
func TestCases(t *testing.T) {
	rep := vidtest.RunFiles(t, filepath.Join("..", "..", "testdata", "cases", "*.txt"), RunCase, "vid")
	// The motion cases (V-002) must keep running, not slip into "skipped".
	if rep.Ran < 116 {
		t.Errorf("only %d cases ran; the motion cases alone are 116", rep.Ran)
	}
}

func TestPending(t *testing.T) {
	e := New("foo bar baz", 0)
	for _, step := range []struct {
		keys, pending string
		cursor        int
	}{
		{"2", "2", 0},
		{"w", "", 8},
		{"F", "F", 8},
		{"a", "", 5},
		{"1", "1", 5},
		{"0", "10", 5},
		{"<Esc>", "", 5},
		{"g", "g", 5},
		{"e", "", 2},
	} {
		if err := e.Feed(key.MustParse(step.keys)...); err != nil {
			t.Fatal(err)
		}
		if e.Pending() != step.pending || e.Cursor() != step.cursor {
			t.Errorf("after %s: pending %q cursor %d, want %q %d", step.keys, e.Pending(), e.Cursor(), step.pending, step.cursor)
		}
	}
}

func TestBell(t *testing.T) {
	e := New("foo", 0)
	if e.Feed(key.MustParse("h")...); !e.Bell() {
		t.Error("h at the start should beep")
	}
	if e.Feed(key.MustParse("l")...); e.Bell() {
		t.Error("l should not beep")
	}
	if e.Feed(key.MustParse("<Esc>")...); !e.Bell() {
		t.Error("<Esc> with nothing pending should beep")
	}
	if e.Feed(key.MustParse(";")...); !e.Bell() {
		t.Error("; with no search should beep")
	}
}

func TestUnsupported(t *testing.T) {
	e := New("foo bar", 0)
	err := e.Feed(key.MustParse("w2dw")...)
	var u *UnsupportedError
	if !errors.As(err, &u) || key.Format(u.Keys) != "2d" {
		t.Fatalf("got %v, want unsupported 2d", err)
	}
	if e.Cursor() != 4 || e.Pending() != "" {
		t.Errorf("cursor %d pending %q: the w should stand and the 2d be dropped", e.Cursor(), e.Pending())
	}
	for _, s := range []string{"gx", "3%", "<C-a>", "f<Esc>x"} {
		if err := New("x", 0).Feed(key.MustParse(s)...); err == nil {
			t.Errorf("%s: want unsupported", s)
		}
	}
}

func TestNewKeepsTheCursorOnACharacter(t *testing.T) {
	for _, c := range []struct {
		text     string
		at, want int
	}{
		{"foo", 3, 2},                           // off the end of the line
		{"foo\nbar", 3, 2},                      // off the newline
		{"foo\n\nbar", 4, 4},                    // an empty line is fine
		{"e" + string(rune(0x301)) + "x", 1, 0}, // to the start of its grapheme
		{"ab", 99, 1},                           // clamped
		{"", 0, 0},
	} {
		if got := New(c.text, c.at).Cursor(); got != c.want {
			t.Errorf("New(%q, %d).Cursor() = %d, want %d", c.text, c.at, got, c.want)
		}
	}
}
