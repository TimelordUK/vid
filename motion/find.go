package motion

import (
	"strings"

	"github.com/TimelordUK/vid/text"
)

// Find is an f, F, t or T search: the character and which way. The engine keeps the
// last one for ; and ,.
type Find struct {
	Char string // the character searched for, as typed
	Back bool   // F or T
	Till bool   // t or T: stop next to the character
}

// Reverse is the search , makes of the last one: the same, the other way.
func (f Find) Reverse() Find {
	f.Back = !f.Back
	return f
}

// FindChar is f, F, t and T: the count'th Char on the cursor's line, in its direction.
// It never leaves the line, and fails without moving when there are not count of
// them. repeat says it is ; or , (with Reverse): then a t or T with no count steps
// over a match right next to the cursor rather than stay put (nvim's default
// 'cpoptions' has no ;).
//
// A match is a grapheme that starts with Char, as vim compares bytes: "e" finds an e
// written with a combining accent.
func FindChar(b *text.Buffer, pos, count int, f Find, repeat bool) Target {
	kind := Inclusive
	if f.Back {
		kind = Exclusive
	}
	fail := Target{Pos: pos, Kind: kind, Fail: true}
	if f.Char == "" {
		return fail
	}
	line := b.LineOf(pos)
	start, end := b.LineStart(line), b.LineEnd(line)
	s := b.String()
	n := atLeast1(count)
	stop := !(repeat && f.Till && n == 1)
	at := pos
	for ; n > 0; n-- {
		for {
			if f.Back {
				if at <= start {
					return fail
				}
				at = b.PrevGrapheme(at)
			} else {
				if at = b.NextGrapheme(at); at >= end {
					return fail
				}
			}
			if stop && strings.HasPrefix(s[at:end], f.Char) {
				break
			}
			stop = true
		}
	}
	if f.Till {
		if f.Back {
			at = b.NextGrapheme(at)
		} else {
			at = b.PrevGrapheme(at)
		}
	}
	return Target{Pos: at, Kind: kind}
}
