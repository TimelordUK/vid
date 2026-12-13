package key

import (
	"strings"
	"testing"
)

// Each notation and how nvim 0.13's keytrans(keycode(...)) writes it back. The oracle
// module checks a larger set against a live nvim; these keep the package honest
// without one.
var formatted = []struct{ in, want string }{
	{"dw", "dw"},
	{"ciwname<Esc>", "ciwname<Esc>"},
	{"<Esc>", "<Esc>"}, {"<ESC>", "<Esc>"}, {"<C-[>", "<Esc>"},
	{"<CR>", "<CR>"}, {"<cr>", "<CR>"}, {"<Enter>", "<CR>"}, {"<Return>", "<CR>"}, {"<C-m>", "<CR>"},
	{"<NL>", "<NL>"}, {"<C-j>", "<NL>"}, {"<C-J>", "<NL>"},
	{"<Tab>", "<Tab>"}, {"<C-i>", "<Tab>"},
	{"<BS>", "<BS>"}, {"<C-h>", "<C-H>"},
	{"<Del>", "<Del>"}, {"<Insert>", "<Insert>"}, {"<Ins>", "<Insert>"},
	{"<Up>", "<Up>"}, {"<PageUp>", "<PageUp>"}, {"<Home>", "<Home>"},
	{"<F1>", "<F1>"}, {"<F12>", "<F12>"}, {"<F37>", "<F37>"}, {"<S-F3>", "<S-F3>"},
	{"<Space>", "<Space>"}, {" ", "<Space>"}, {"<C-Space>", "<C-Space>"}, {"<S-Space>", "<S-Space>"},
	{"<lt>", "<lt>"}, {"<lT>", "<lt>"}, {"<", "<lt>"}, {"a<b", "a<lt>b"}, {"<>", "<lt>>"},
	{"<Bar>", "<Bar>"}, {"<Bslash>", "<Bslash>"},
	{"<C-w>", "<C-W>"}, {"<C-W>", "<C-W>"}, {"<C-S-w>", "<C-S-W>"}, {"<c-s-x>", "<C-S-X>"},
	{"<S-a>", "A"}, {"<S-1>", "<S-1>"},
	{"<M-a>", "<M-a>"}, {"<A-a>", "<M-a>"}, {"<m-a>", "<M-a>"}, {"<M-A>", "<M-A>"}, {"<A-S-a>", "<M-A>"},
	{"<C-S-A-Right>", "<M-C-S-Right>"}, {"<A-C-S-Right>", "<M-C-S-Right>"},
	{"<C-@>", "<Nul>"}, {"<Nul>", "<Nul>"}, {"<C-S-@>", "<S-Nul>"},
	{"<C-^>", "<C-^>"}, {"<C-]>", "<C-]>"}, {`<C-\>`, `<C-\>`}, {"<C-_>", "<C-_>"},
	{"<M-CR>", "<M-CR>"}, {"<C-CR>", "<C-CR>"}, {"<S-Tab>", "<S-Tab>"}, {"<C-BS>", "<C-BS>"},
	{"<C-S-j>", "<S-NL>"}, {"<M-C-j>", "<M-NL>"}, {"<M-C-i>", "<M-Tab>"}, {"<C-S-i>", "<S-Tab>"},
	{"<M-<>", "<M-lt>"}, {"<C-<>", "<C-lt>"}, {"<C->>", "<C->>"}, {"<M-|>", "<M-Bar>"}, {`<M-\>`, "<M-Bslash>"},
	{"<C-é>", "<C-é>"}, {"<S-é>", "<S-é>"}, {"<C-É>", "<C-É>"}, {"é", "é"},
	{"<C-1>", "<C-1>"}, {"<C-->", "<C-->"}, {"<M-->", "<M-->"},
	{"\x01", "<C-A>"}, {"\x1b", "<Esc>"}, {"\n", "<NL>"}, {"\r", "<CR>"}, {"\t", "<Tab>"},
	{"\x08", "<C-H>"}, {"\x00", "<Nul>"}, {"\x1c", `<C-\>`}, {"\x1f", "<C-_>"},
}

func TestFormat(t *testing.T) {
	for _, c := range formatted {
		ks, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.in, err)
			continue
		}
		if got := Format(ks); got != c.want {
			t.Errorf("Format(Parse(%q)) = %q, want %q", c.in, got, c.want)
		}
		back, err := Parse(Format(ks))
		if err != nil || !equal(back, ks) {
			t.Errorf("round trip of %q: %v %v, want %v", c.in, back, err, ks)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"<Ecs>", `unknown key name "Ecs"`},
		{"x<b>", "write <lt>b> for the text"},
		{"<C-ab>", `unknown key name "ab"`},
		{"<X-a>", "unknown modifier X-"},
		{"<D-a>", "D- is not supported"},
		{"<F38>", `unknown key name "F38"`},
		{"<F0>", `unknown key name "F0"`},
		{"<kHome>", `unknown key name "kHome"`},
		{"<leader>", `unknown key name "leader"`},
		{"<C->", `unknown key name "C-"`},
		{"\x7f", "raw DEL"},
		{"<C-?>", "DEL byte"},
		{"<M-S-c-?>", "DEL byte"},
		{"a\xffb", "not UTF-8"},
	} {
		_, err := Parse(c.in)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Parse(%q) error = %v, want one containing %q", c.in, err, c.want)
		}
	}
	_, err := Parse("ab<Ecs>")
	if pe, ok := err.(*ParseError); !ok || pe.Offset != 2 || pe.Text != "<Ecs>" {
		t.Errorf("ParseError = %#v, want offset 2, text <Ecs>", err)
	}
}

func TestLiteralLessThan(t *testing.T) {
	// a < that starts no notation is text, as in vim
	for _, s := range []string{"a<b", "if a < b", "<", "<>", "<a b>", "x<"} {
		ks, err := Parse(s)
		if err != nil {
			t.Errorf("Parse(%q): %v", s, err)
			continue
		}
		var text []rune
		for _, k := range ks {
			if !k.IsRune() {
				t.Errorf("Parse(%q): %v is not a character", s, k)
			}
			text = append(text, k.Rune)
		}
		if string(text) != s {
			t.Errorf("Parse(%q) gives text %q", s, string(text))
		}
	}
}

func TestOf(t *testing.T) {
	for _, c := range []struct {
		got, want Key
	}{
		{Of('W', Ctrl), Key{Rune: 'w', Mod: Ctrl}},
		{Of('a', Shift), Key{Rune: 'A'}},
		{Of('A', Shift), Key{Rune: 'A'}},
		{Of('i', Ctrl), Key{Name: Tab}},
		{Of('\t', 0), Key{Name: Tab}},
		{Of('\n', Alt), Key{Name: NL, Mod: Alt}},
		{Of('J', Ctrl|Shift), Key{Name: NL, Mod: Shift}},
		{Of(0x17, 0), Key{Rune: 'w', Mod: Ctrl}},
		{Of('é', Shift), Key{Rune: 'é', Mod: Shift}},
		{Named(Esc, 0), Key{Name: Esc}},
	} {
		if c.got != c.want {
			t.Errorf("got %#v, want %#v", c.got, c.want)
		}
	}
	if F(5) != F5 || F(12) != F12 || F(37).String() != "F37" {
		t.Error("F(n) wrong")
	}
	if !Of('x', 0).IsRune() || Of('x', Ctrl).IsRune() || Named(Esc, 0).IsRune() {
		t.Error("IsRune wrong")
	}
}

func FuzzParse(f *testing.F) {
	for _, c := range formatted {
		f.Add(c.in)
	}
	f.Add("<C-S-A-x><M-->><<lt>>")
	f.Fuzz(func(t *testing.T, s string) {
		ks, err := Parse(s)
		if err != nil {
			return
		}
		out := Format(ks)
		back, err := Parse(out)
		if err != nil {
			t.Fatalf("Parse(%q) = %v; its Format %q does not parse: %v", s, ks, out, err)
		}
		if !equal(back, ks) {
			t.Fatalf("Parse(%q) = %v; Parse(Format) = %v (via %q)", s, ks, back, out)
		}
		for _, k := range ks {
			if k != k.normal() {
				t.Fatalf("Parse(%q) gave %#v, not normalised", s, k)
			}
		}
	})
}

func equal(a, b []Key) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
