package oracle

import (
	"testing"

	"github.com/TimelordUK/vid/key"
)

// TestKeysAgainstNvim holds package key to nvim: for every modifier set on every kind
// of key, key.Format(key.Parse(s)) must be what nvim's keytrans(keycode(s)) gives.
// Equal spellings mean vid and nvim read the notation as the same key.
func TestKeysAgainstNvim(t *testing.T) {
	nv := startNvim(t)

	// Not "?": nvim reads <C-?> as the DEL byte, which vid refuses (key.Parse). Not an
	// emoji whose UTF-8 holds a 0x80 byte (😀): nvim 0.13's keytrans writes it back
	// with its internal escape left in ("😀þX").
	bases := []string{
		"a", "A", "z", "Z", "h", "i", "j", "m", "w", "@", "[", `\`, "]", "^", "_",
		"1", "6", "-", ".", "/", "~", "|", ">", "é", "É", "ß", "→", "🙂",
		"Esc", "CR", "NL", "Tab", "BS", "Del", "Insert", "Nul", "Space", "lt", "Bar", "Bslash",
		"Up", "Down", "Left", "Right", "Home", "End", "PageUp", "PageDown", "F1", "F12", "F37",
	}
	var mods []string
	for _, m := range []string{"M-", "A-"} {
		for _, c := range []string{"", "C-"} {
			for _, s := range []string{"", "S-"} {
				mods = append(mods, m+c+s, c+s+m, s+c)
			}
		}
	}
	mods = append(mods, "", "C-", "S-", "M-", "c-", "s-c-")

	var in []string
	for _, b := range bases {
		for _, m := range mods {
			if m == "" && len([]rune(b)) == 1 {
				in = append(in, b) // a bare character, not <a>
				continue
			}
			in = append(in, "<"+m+b+">")
		}
	}
	// Raw control bytes, but not NUL: keytrans(keycode("\x00")) hangs nvim 0.13.
	// <C-@> and <Nul> above cover the key.
	for r := rune(1); r < 0x20; r++ {
		in = append(in, string(r))
	}
	in = append(in, "ciwname<Esc>", "A bar<Esc>", "a<b", "<", "<>", "2d2w", "<C->>", "<M-<>")

	want, err := nv.KeyTrans(in)
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range in {
		ks, err := key.Parse(s)
		if err != nil {
			t.Errorf("key.Parse(%q): %v (nvim reads it as %q)", s, err, want[i])
			continue
		}
		if got := key.Format(ks); got != want[i] {
			t.Errorf("%q: vid %q, nvim %q", s, got, want[i])
		}
	}
	t.Logf("oracle: %d key notations", len(in))
}
