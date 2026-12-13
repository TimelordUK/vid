package key

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ParseError says where a key sequence stopped making sense.
type ParseError struct {
	Offset int    // byte offset of the bad notation in the input
	Text   string // the notation, e.g. "<Ecs>"
	Msg    string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("key: %s at byte %d: %s", e.Text, e.Offset, e.Msg)
}

// Parse reads keys in vim notation: characters stand for themselves, <...> names a key,
// as nvim reads them: <Esc>, <CR>, <C-w>, <M-S-Up>, <F5>, <Space>, <lt> (a literal <).
// Names and modifiers ignore case. A raw control character is its ctrl key (\n is
// <NL>, \x1b is <Esc>).
//
// Unlike vim, a <...> that looks like notation but names no key is an error, not text:
// "<Ecs>" is a typo, so vid says so. A < that does not start notation (no closing >
// before a space, or "<>") is a literal <. Write <lt> when in doubt.
func Parse(s string) ([]Key, error) {
	var ks []Key
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return nil, &ParseError{i, s[i : i+1], "not UTF-8"}
		}
		if r == 0x7f {
			return nil, &ParseError{i, "\\x7f", "a raw DEL: write <BS> or <Del>"}
		}
		if r == '<' {
			if body, n := notation(s[i:]); n > 0 {
				k, err := parseNotation(body)
				if err != nil {
					return nil, &ParseError{i, s[i : i+n], err.Error()}
				}
				ks = append(ks, k)
				i += n
				continue
			}
		}
		ks = append(ks, Of(r, 0))
		i += size
	}
	return ks, nil
}

// MustParse is Parse for keys known to be good; it panics on an error.
func MustParse(s string) []Key {
	ks, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return ks
}

// notation finds the <...> at the start of s and gives its body and full length, or
// n == 0 when s does not start notation. The body is everything up to the next >, with
// no space or < in it, short as names are; a body ending in "-" takes the > after it
// as its key (<C->>), and any character straight after a "-" is a key (<M-<>).
func notation(s string) (body string, n int) {
	const maxBody = 32
	for j := 1; j < len(s) && j <= maxBody; {
		r, size := utf8.DecodeRuneInString(s[j:])
		switch {
		case r == '>' && j > 1 && s[j-1] == '-' && j+1 < len(s) && s[j+1] == '>':
			return s[1 : j+1], j + 2
		case r == '>':
			if j == 1 {
				return "", 0
			}
			return s[1:j], j + 1
		case s[j-1] == '-':
			// the character after a modifier is the key, whatever it is: <M-<>
		case r == '<', unicode.IsSpace(r), r < 0x20:
			return "", 0
		}
		j += size
	}
	return "", 0
}

// parseNotation reads a <...> body: modifiers, each a letter and "-", then a key name
// or one character.
func parseNotation(body string) (Key, error) {
	var mods Mod
	rest := body
	for len(rest) > 2 && rest[1] == '-' {
		switch rest[0] | 0x20 {
		case 's':
			mods |= Shift
		case 'c':
			mods |= Ctrl
		case 'a', 'm':
			mods |= Alt
		case 'd', 't':
			return Key{}, fmt.Errorf("modifier %c- is not supported", rest[0])
		default:
			return Key{}, fmt.Errorf("unknown modifier %c-", rest[0])
		}
		rest = rest[2:]
	}
	if r, size := utf8.DecodeRuneInString(rest); size == len(rest) {
		if mods == 0 {
			return Key{}, fmt.Errorf("not a key name: write <lt>%s> for the text", body)
		}
		if r < 0x20 || r == 0x7f {
			return Key{}, fmt.Errorf("a control character inside <...>")
		}
		if r == '?' && mods&Ctrl != 0 {
			return Key{}, fmt.Errorf("<C-?> is the DEL byte: write <BS> or <Del>")
		}
		return Of(r, mods), nil
	}
	lower := strings.ToLower(rest)
	if r, ok := runeByName[lower]; ok {
		return Of(r, mods), nil
	}
	if n, ok := nameByName[lower]; ok {
		return Named(n, mods), nil
	}
	if lower[0] == 'f' {
		if n, ok := atoi(lower[1:]); ok && n >= 1 && n <= MaxF {
			return Named(F(n), mods), nil
		}
	}
	return Key{}, fmt.Errorf("unknown key name %q", rest)
}

var runeByName = map[string]rune{"space": ' ', "lt": '<', "bar": '|', "bslash": '\\'}

var nameByName = map[string]Name{
	"nul": Nul, "bs": BS, "backspace": BS, "tab": Tab,
	"nl": NL, "newline": NL, "linefeed": NL, "lf": NL,
	"cr": CR, "return": CR, "enter": CR, "esc": Esc,
	"del": Del, "delete": Del, "insert": Insert, "ins": Insert,
	"up": Up, "down": Down, "left": Left, "right": Right, "home": Home, "end": End,
	"pageup": PageUp, "pagedown": PageDown,
}

func atoi(s string) (int, bool) {
	if s == "" || len(s) > 2 {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, s[0] != '0'
}
