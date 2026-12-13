// Package motion is vid's motions as pure functions over a text.Buffer (DESIGN §5.1):
// each takes a cursor position and a count and gives a Target, the position the cursor
// goes to and the kind of range an operator would take from it. State a motion needs
// (the last f/t search) is passed in; the engine keeps it.
//
// The word motions follow vim's own (fwd_word, bck_word, end_word, bckend_word), so
// they agree with nvim in the corners: an empty line is a word, w in the last word
// goes to the last character, e over trailing blanks ends on the last blank. They step
// by grapheme cluster, as nvim does. Every behaviour is in a case file under
// testdata/cases, checked by the nvim oracle.
//
// These are normal-mode motions. An operator changes a few of them (cw, dw at the end
// of a line, l past the last character): that comes with the operators (V-003).
package motion

import "github.com/TimelordUK/vid/text"

// Kind is the range an operator takes from the cursor to a Target.
type Kind uint8

// Kinds, as vim's :help exclusive and linewise.
const (
	Exclusive Kind = iota // up to the target, not including it
	Inclusive             // up to and including the target
	Linewise              // whole lines
)

// Target is where a motion goes.
type Target struct {
	Pos  int  // the cursor's new offset; where it was if the motion could not move
	Kind Kind // for an operator
	Fail bool // vim would beep; Pos may still have moved, as vim's does (e at the end)
}

// Opts are what a host may change about motions.
type Opts struct {
	// Class says which class a character is in for w b e ge: 0 for blanks, and
	// characters of one class make a word. Nil means VimClass. This is where a host's
	// Words hook (DESIGN §6.2) comes in.
	Class func(r rune) int
	// Measure gives display widths, for |.
	Measure text.Measure
}

func (o Opts) class() func(rune) int {
	if o.Class != nil {
		return o.Class
	}
	return VimClass
}

// The cursor walks as vim's inc() and dec() do. In vim the cursor may stand on the NUL
// after a line's last character; here that is the line's newline, or Len on the last
// line. In normal mode the cursor rests there only on an empty line (rest).

// inc steps forward: 0 within the line, 2 onto the end of the line, 1 onto the next
// line, -1 (not moving) at the end of the text.
func inc(b *text.Buffer, pos int) (int, int) {
	line := b.LineOf(pos)
	end := b.LineEnd(line)
	if pos >= end {
		if line == b.Lines()-1 {
			return pos, -1
		}
		return pos + 1, 1
	}
	if n := b.NextGrapheme(pos); n < end {
		return n, 0
	}
	return end, 2
}

// dec steps back: 0 within the line, 1 onto the end of the line above, -1 (not
// moving) at the start of the text.
func dec(b *text.Buffer, pos int) (int, int) {
	line := b.LineOf(pos)
	if pos > b.LineStart(line) {
		return b.PrevGrapheme(pos), 0
	}
	if line == 0 {
		return pos, -1
	}
	return pos - 1, 1
}

// atEnd says whether pos is at the end of its line (vim's NUL).
func atEnd(b *text.Buffer, pos int) bool {
	return pos == b.LineEnd(b.LineOf(pos))
}

// emptyLine says whether pos is on an empty line.
func emptyLine(b *text.Buffer, pos int) bool {
	line := b.LineOf(pos)
	return b.LineStart(line) == b.LineEnd(line)
}

// rest keeps a normal-mode cursor off the end of a line that has characters.
func rest(b *text.Buffer, pos int) int {
	if atEnd(b, pos) && !emptyLine(b, pos) {
		return b.PrevGrapheme(pos)
	}
	return pos
}

// lastChar is the offset of the last grapheme of line, or its start when it is empty.
func lastChar(b *text.Buffer, line int) int {
	return rest(b, b.LineEnd(line))
}

func atLeast1(count int) int {
	if count < 1 {
		return 1
	}
	return count
}

// Left is h: count graphemes left, not past the start of the line.
func Left(b *text.Buffer, pos, count int) Target {
	start := b.LineStart(b.LineOf(pos))
	if pos <= start {
		return Target{Pos: pos, Fail: true}
	}
	for n := atLeast1(count); n > 0 && pos > start; n-- {
		pos = b.PrevGrapheme(pos)
	}
	return Target{Pos: pos}
}

// Right is l: count graphemes right, not past the last character of the line.
func Right(b *text.Buffer, pos, count int) Target {
	last := lastChar(b, b.LineOf(pos))
	if pos >= last {
		return Target{Pos: pos, Fail: true}
	}
	for n := atLeast1(count); n > 0 && pos < last; n-- {
		pos = b.NextGrapheme(pos)
	}
	return Target{Pos: pos}
}

// LeftWrap is <BS>: h that goes on to the last character of the line above
// (whichwrap's b, on by default). It fails only if it cannot move at all.
func LeftWrap(b *text.Buffer, pos, count int) Target {
	n := atLeast1(count)
	for moved := 0; moved < n; moved++ {
		line := b.LineOf(pos)
		switch {
		case pos > b.LineStart(line):
			pos = b.PrevGrapheme(pos)
		case line > 0:
			pos = lastChar(b, line-1)
		default:
			return Target{Pos: pos, Fail: moved == 0}
		}
	}
	return Target{Pos: pos}
}

// RightWrap is <Space>: l that goes on to the start of the next line (whichwrap's s,
// on by default). It fails only if it cannot move at all.
func RightWrap(b *text.Buffer, pos, count int) Target {
	n := atLeast1(count)
	for moved := 0; moved < n; moved++ {
		line := b.LineOf(pos)
		switch {
		case pos < lastChar(b, line):
			pos = b.NextGrapheme(pos)
		case line < b.Lines()-1:
			pos = b.LineStart(line + 1)
		default:
			return Target{Pos: pos, Fail: moved == 0}
		}
	}
	return Target{Pos: pos}
}

// LineStart is 0: column 0.
func LineStart(b *text.Buffer, pos int) Target {
	return Target{Pos: b.LineStart(b.LineOf(pos))}
}

// firstNonBlank is the first character of line that is not a space or tab, or its
// last character when it is all blanks (vim's beginline with BL_WHITE|BL_FIX).
// It steps by grapheme: a space carrying a combining mark is a character, not a blank.
func firstNonBlank(b *text.Buffer, line int) int {
	s := b.String()
	at, last := b.LineStart(line), lastChar(b, line)
	for at < last {
		next := b.NextGrapheme(at)
		if g := s[at:next]; g != " " && g != "\t" {
			break
		}
		at = next
	}
	return at
}

// FirstNonBlank is ^. It takes no count.
func FirstNonBlank(b *text.Buffer, pos int) Target {
	return Target{Pos: firstNonBlank(b, b.LineOf(pos))}
}

// down is the line count-1 lines below pos's, as vim's cursor_down: clamped to the
// last line, but failing when already on it and asked to move.
func down(b *text.Buffer, pos, count int) (int, bool) {
	line, n := b.LineOf(pos), atLeast1(count)-1
	if n == 0 {
		return line, true
	}
	last := b.Lines() - 1
	if line >= last {
		return line, false
	}
	return min(line+n, last), true
}

// LineEnd is $: the last character of the line count-1 lines down.
func LineEnd(b *text.Buffer, pos, count int) Target {
	line, ok := down(b, pos, count)
	if !ok {
		return Target{Pos: pos, Kind: Inclusive, Fail: true}
	}
	return Target{Pos: lastChar(b, line), Kind: Inclusive}
}

// FirstNonBlankDown is _: the first non-blank of the line count-1 lines down,
// linewise.
func FirstNonBlankDown(b *text.Buffer, pos, count int) Target {
	line, ok := down(b, pos, count)
	if !ok {
		return Target{Pos: pos, Kind: Linewise, Fail: true}
	}
	return Target{Pos: firstNonBlank(b, line), Kind: Linewise}
}

// Column is |: screen column count (from 1) on the cursor's line, or its last
// character when the line is shorter.
func Column(b *text.Buffer, pos, count int, o Opts) Target {
	at := b.AtColumn(b.LineOf(pos), atLeast1(count)-1, o.Measure)
	return Target{Pos: rest(b, at)}
}
