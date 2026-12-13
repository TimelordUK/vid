// Package key is vid's keys: a Key is a character or a named key, with modifiers, and
// a sequence of them is written in vim notation ("ciwname<Esc>", "<C-w>", "<M-S-Up>").
//
// Keys are normalised as nvim normalises them, so two spellings of one key are one
// value and a keymap can use Key as a map key: <C-i> is <Tab>, <C-j> is <NL>, <C-m> is
// <CR>, <C-[> is <Esc>, <C-@> is <Nul>; <C-W> is <C-w>; <S-a> is A. Format writes a
// key as nvim's keytrans() does, which the oracle checks (DESIGN §13).
package key

import "strings"

// Mod is a set of modifiers.
type Mod uint8

// Modifiers. vim writes Alt as M- or A-; vid formats it as M-, as nvim does.
const (
	Shift Mod = 1 << iota
	Ctrl
	Alt
)

// Name is a key with no character of its own. The zero Name means the key is a
// character (Key.Rune).
type Name uint8

// Named keys, spelt as nvim formats them.
const (
	NoName Name = iota
	Nul
	BS
	Tab
	NL
	CR
	Esc
	Del
	Insert
	Up
	Down
	Left
	Right
	Home
	End
	PageUp
	PageDown
	F1 // F1 to F37 are consecutive: F(n) gives Fn
	F2
	F3
	F4
	F5
	F6
	F7
	F8
	F9
	F10
	F11
	F12
)

// MaxF is the highest function key, as in vim.
const MaxF = 37

// F gives function key n, 1 to MaxF.
func F(n int) Name {
	if n < 1 || n > MaxF {
		panic("key: no function key F" + itoa(n))
	}
	return F1 + Name(n-1)
}

// Key is one key: a character (Rune) or a named key (Name), and modifiers. Keys from
// Of, Named and Parse are normalised; compare those with ==.
type Key struct {
	Rune rune
	Name Name
	Mod  Mod
}

// Of is the character key r with mods, normalised: Of('w', Ctrl) and Of('W', Ctrl)
// are both <C-w>; Of('a', Shift) is A; Of('\t', 0) and Of('i', Ctrl) are <Tab>.
func Of(r rune, mods Mod) Key {
	return Key{Rune: r, Mod: mods}.normal()
}

// Named is the named key n with mods.
func Named(n Name, mods Mod) Key {
	return Key{Name: n, Mod: mods}
}

// IsRune says whether k is a character with no modifiers: text an insert would type.
func (k Key) IsRune() bool { return k.Name == NoName && k.Mod == 0 }

func (k Key) normal() Key {
	if k.Name != NoName {
		k.Rune = 0
		return k
	}
	r := k.Rune
	// A control character is its ctrl key: 0x01 is <C-a>, 0x1b is <C-[>.
	switch {
	case r == 0:
		r, k.Mod = '@', k.Mod|Ctrl
	case r >= 0x01 && r <= 0x1a:
		r, k.Mod = 'a'+r-1, k.Mod|Ctrl
	case r >= 0x1b && r <= 0x1f:
		r, k.Mod = rune("[\\]^_"[r-0x1b]), k.Mod|Ctrl
	}
	if k.Mod&Ctrl != 0 {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if n := ctrlNamed(r); n != NoName {
			return Key{Name: n, Mod: k.Mod &^ Ctrl}
		}
	} else if k.Mod&Shift != 0 && r >= 'a' && r <= 'z' {
		r -= 'a' - 'A'
		k.Mod &^= Shift
	} else if k.Mod&Shift != 0 && r >= 'A' && r <= 'Z' {
		k.Mod &^= Shift
	}
	k.Rune = r
	return k
}

// ctrlNamed is the named key a ctrl key is the same byte as: <C-i> is <Tab>.
func ctrlNamed(r rune) Name {
	switch r {
	case '@':
		return Nul
	case 'i':
		return Tab
	case 'j':
		return NL
	case 'm':
		return CR
	case '[':
		return Esc
	}
	return NoName
}

var names = [...]string{
	Nul: "Nul", BS: "BS", Tab: "Tab", NL: "NL", CR: "CR", Esc: "Esc", Del: "Del",
	Insert: "Insert", Up: "Up", Down: "Down", Left: "Left", Right: "Right",
	Home: "Home", End: "End", PageUp: "PageUp", PageDown: "PageDown",
}

// String is the name as nvim spells it: "Esc", "PageUp", "F5".
func (n Name) String() string {
	switch {
	case n == NoName:
		return ""
	case n >= F1 && int(n-F1) < MaxF:
		return "F" + itoa(int(n-F1)+1)
	case int(n) < len(names):
		return names[n]
	}
	return "Name(" + itoa(int(n)) + ")"
}

// runeNames are the characters vim notation spells by name.
var runeNames = map[rune]string{' ': "Space", '<': "lt", '|': "Bar", '\\': "Bslash"}

// String writes k as nvim's keytrans() does: "a", "<Esc>", "<C-W>", "<M-S-Up>",
// "<Space>", "<lt>".
func (k Key) String() string {
	var w strings.Builder
	k.write(&w)
	return w.String()
}

func (k Key) write(w *strings.Builder) {
	var body string
	switch {
	case k.Name != NoName:
		body = k.Name.String()
	case k.Mod&Ctrl != 0 && k.Rune == '\\':
		body = `\` // <C-\> is the control byte 0x1c, which nvim spells raw
	case runeNames[k.Rune] != "":
		body = runeNames[k.Rune]
	case k.Mod == 0:
		w.WriteRune(k.Rune)
		return
	case k.Mod&Ctrl != 0 && k.Rune >= 'a' && k.Rune <= 'z':
		body = string(k.Rune - ('a' - 'A'))
	default:
		body = string(k.Rune)
	}
	w.WriteByte('<')
	if k.Mod&Alt != 0 {
		w.WriteString("M-")
	}
	if k.Mod&Ctrl != 0 {
		w.WriteString("C-")
	}
	if k.Mod&Shift != 0 {
		w.WriteString("S-")
	}
	w.WriteString(body)
	w.WriteByte('>')
}

// Format writes keys in vim notation, as nvim's keytrans() does. Parse(Format(ks))
// gives ks back for normalised keys.
func Format(ks []Key) string {
	var w strings.Builder
	for _, k := range ks {
		k.write(&w)
	}
	return w.String()
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + itoa(n%10)
}
