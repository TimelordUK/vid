package motion

import (
	"unicode/utf8"

	"github.com/TimelordUK/vid/text"
)

// words walks a buffer by vim's cls(): the class of the character at a position, 0 at
// the end of a line, and 1 for every non-blank when the motion is over WORDs.
type words struct {
	b     *text.Buffer
	class func(rune) int
	big   bool
}

func (w words) cls(pos int) int {
	s := w.b.String()
	if pos >= len(s) || s[pos] == '\n' {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s[pos:])
	c := w.class(r)
	if w.big && c != 0 {
		return 1
	}
	return c
}

// WordForward is w, or W when big: to the start of the count'th next word. An empty
// line counts as a word. In the last word it goes to the last character.
func WordForward(b *text.Buffer, pos, count int, big bool, o Opts) Target {
	w := words{b, o.class(), big}
	start := pos
	fail := false
	// vim's fwd_word, eol false (normal mode)
loop:
	for n := atLeast1(count); n > 0; n-- {
		sclass := w.cls(pos)
		lastLine := b.LineOf(pos) == b.Lines()-1
		p, i := inc(b, pos)
		pos = p
		if i == -1 || (i >= 1 && lastLine) {
			fail = true
			break
		}
		if sclass != 0 {
			for w.cls(pos) == sclass {
				if pos, i = inc(b, pos); i == -1 {
					break loop
				}
			}
		}
		for w.cls(pos) == 0 {
			if emptyLine(b, pos) {
				break
			}
			if pos, i = inc(b, pos); i == -1 {
				break loop
			}
		}
	}
	if pos > start {
		pos = rest(b, pos)
	}
	return Target{Pos: pos, Fail: fail}
}

// WordBackward is b, or B when big: to the start of the count'th word back.
func WordBackward(b *text.Buffer, pos, count int, big bool, o Opts) Target {
	w := words{b, o.class(), big}
	// vim's bck_word, stop false
	for n := atLeast1(count); n > 0; n-- {
		p, i := dec(b, pos)
		if i == -1 {
			return Target{Pos: pos, Fail: true}
		}
		pos = p
		onEmpty := false
		for w.cls(pos) == 0 {
			if emptyLine(b, pos) {
				onEmpty = true
				break
			}
			if pos, i = dec(b, pos); i == -1 {
				return Target{Pos: pos}
			}
		}
		if onEmpty {
			continue
		}
		c := w.cls(pos)
		for w.cls(pos) == c {
			if pos, i = dec(b, pos); i == -1 {
				return Target{Pos: pos}
			}
		}
		pos, _ = inc(b, pos) // overshot: forward one
	}
	return Target{Pos: pos}
}

// WordEnd is e, or E when big: to the end of the count'th word, inclusive. Empty
// lines are passed over.
func WordEnd(b *text.Buffer, pos, count int, big bool, o Opts) Target {
	w := words{b, o.class(), big}
	start := pos
	fail := false
	// vim's end_word, stop and empty false
loop:
	for n := atLeast1(count); n > 0; n-- {
		sclass := w.cls(pos)
		p, i := inc(b, pos)
		if i == -1 {
			fail = true
			break
		}
		pos = p
		if w.cls(pos) == sclass && sclass != 0 {
			for w.cls(pos) == sclass {
				if pos, i = inc(b, pos); i == -1 {
					fail = true
					break loop
				}
			}
		} else {
			for w.cls(pos) == 0 {
				if pos, i = inc(b, pos); i == -1 {
					fail = true
					break loop
				}
			}
			c := w.cls(pos)
			for w.cls(pos) == c {
				if pos, i = inc(b, pos); i == -1 {
					fail = true
					break loop
				}
			}
		}
		pos, _ = dec(b, pos) // overshot: back one
	}
	if pos > start {
		pos = rest(b, pos)
	}
	return Target{Pos: pos, Kind: Inclusive, Fail: fail}
}

// WordEndBackward is ge, or gE when big: back to the end of the count'th word before,
// inclusive. An empty line counts as a word.
func WordEndBackward(b *text.Buffer, pos, count int, big bool, o Opts) Target {
	w := words{b, o.class(), big}
	// vim's bckend_word, eol false
	for n := atLeast1(count); n > 0; n-- {
		sclass := w.cls(pos)
		p, i := dec(b, pos)
		if i == -1 {
			return Target{Pos: pos, Kind: Inclusive, Fail: true}
		}
		pos = p
		if sclass != 0 {
			for w.cls(pos) == sclass {
				if pos, i = dec(b, pos); i == -1 {
					return Target{Pos: pos, Kind: Inclusive}
				}
			}
		}
		for w.cls(pos) == 0 {
			if emptyLine(b, pos) {
				break
			}
			if pos, i = dec(b, pos); i == -1 {
				return Target{Pos: pos, Kind: Inclusive}
			}
		}
	}
	return Target{Pos: pos, Kind: Inclusive}
}
