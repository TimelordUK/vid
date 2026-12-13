package motion

import (
	"strings"

	"github.com/TimelordUK/vid/text"
)

const brackets = "()[]{}"

// Match is %: from the bracket under the cursor, or the first one after it on the
// line, to the bracket that pairs with it, across lines, inclusive. Only brackets of
// the same kind count towards the nesting, as in vim.
//
// This is nvim's % as its default matchit plugin gives it with no filetype: brackets
// inside quotes or after a backslash count like any other. matchit also pairs /* */
// and #if #else #endif; vid does not (DESIGN §9). With a syntax tree (S-002) % could
// skip strings and comments, as matchit does when there is syntax highlighting.
func Match(b *text.Buffer, pos int) Target {
	fail := Target{Pos: pos, Kind: Inclusive, Fail: true}
	s := b.String()
	end := b.LineEnd(b.LineOf(pos))
	i := strings.IndexAny(s[pos:end], brackets)
	if i < 0 {
		return fail
	}
	at := pos + i
	k := strings.IndexByte(brackets, s[at])
	open, close := brackets[k&^1], brackets[k|1]
	depth := 0
	if k&1 == 0 {
		for j := at; j < len(s); j++ {
			switch s[j] {
			case open:
				depth++
			case close:
				if depth--; depth == 0 {
					return Target{Pos: j, Kind: Inclusive}
				}
			}
		}
	} else {
		for j := at; j >= 0; j-- {
			switch s[j] {
			case close:
				depth++
			case open:
				if depth--; depth == 0 {
					return Target{Pos: j, Kind: Inclusive}
				}
			}
		}
	}
	return fail
}
