package motion

import (
	"testing"

	"github.com/TimelordUK/vid/text"
)

// valid says whether pos is where a normal-mode cursor may rest: on a grapheme
// boundary, and on a newline (or the end) only when its line is empty.
func valid(b *text.Buffer, pos int) bool {
	if pos < 0 || pos > b.Len() {
		return false
	}
	line := b.LineOf(pos)
	if atEnd(b, pos) && !emptyLine(b, pos) {
		return false
	}
	for at := b.LineStart(line); at < pos; at = b.NextGrapheme(at) {
		if b.NextGrapheme(at) > pos {
			return false
		}
	}
	return true
}

// FuzzMotions: on any text, from any valid cursor, every motion with any count
// gives a valid cursor, and a failed motion that vim does not move stays put.
func FuzzMotions(f *testing.F) {
	f.Add("foo bar\n\n  baz.qux (a [b] {c})", 5, 2, ",")
	f.Add("a"+string(rune(0x301))+"\U0001F642中\t x", 1, 1, "x")
	f.Add("", 0, 1, "a")
	f.Add("\n\n\n", 1, 3, " ")
	f.Fuzz(func(t *testing.T, s string, at, count int, ch string) {
		b := text.New(s)
		pos := rest(b, b.LineStart(b.LineOf(min(max(at, 0), b.Len()))))
		for i := 0; i < max(at, 0)%8; i++ {
			pos = Right(b, pos, 1).Pos
		}
		count = max(count%5+1, 1)
		var o Opts
		check := func(name string, tg Target) {
			t.Helper()
			if !valid(b, tg.Pos) {
				t.Fatalf("%s from %d in %q: cursor %d is not valid", name, pos, s, tg.Pos)
			}
		}
		check("h", Left(b, pos, count))
		check("l", Right(b, pos, count))
		check("<BS>", LeftWrap(b, pos, count))
		check("<Space>", RightWrap(b, pos, count))
		check("0", LineStart(b, pos))
		check("^", FirstNonBlank(b, pos))
		check("$", LineEnd(b, pos, count))
		check("_", FirstNonBlankDown(b, pos, count))
		check("|", Column(b, pos, count, o))
		for _, big := range []bool{false, true} {
			check("w", WordForward(b, pos, count, big, o))
			check("b", WordBackward(b, pos, count, big, o))
			check("e", WordEnd(b, pos, count, big, o))
			check("ge", WordEndBackward(b, pos, count, big, o))
		}
		for _, fd := range []Find{{Char: ch}, {Char: ch, Back: true}, {Char: ch, Till: true}, {Char: ch, Back: true, Till: true}} {
			for _, rep := range []bool{false, true} {
				tg := FindChar(b, pos, count, fd, rep)
				check("f", tg)
				if tg.Fail && tg.Pos != pos {
					t.Fatalf("failed find moved: %d to %d", pos, tg.Pos)
				}
			}
		}
		tg := Match(b, pos)
		check("%", tg)
		if tg.Fail && tg.Pos != pos {
			t.Fatalf("failed %% moved: %d to %d", pos, tg.Pos)
		}
	})
}
