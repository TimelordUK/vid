package vidtest

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func oneCase(t *testing.T, src string) *Case {
	t.Helper()
	cs, err := Parse(strings.NewReader(src), "t.txt")
	if err != nil || len(cs) != 1 {
		t.Fatalf("parse: %v %d", err, len(cs))
	}
	return cs[0]
}

func TestDiff(t *testing.T) {
	c := oneCase(t, "# x\ntext:  ‸foo bar\nkeys:  dw\nwant:  ‸bar\nreg:   \" c foo␠\n")
	good := &Result{Buf: Buf{"bar", 0}, Mode: "normal", Regs: map[rune]Reg{'"': {'"', 'c', "foo "}}}
	if d := Diff(c, good, "vid"); d != nil {
		t.Errorf("agreeing result: %q", d)
	}
	bad := &Result{Buf: Buf{"foo", 1}, Mode: "insert", Regs: map[rune]Reg{}}
	d := Diff(c, bad, "vid")
	if len(d) != 3 {
		t.Fatalf("want 3 differences (text, mode, reg), got %q", d)
	}
	for i, want := range []string{"vid:   f‸oo", "vid is in insert", `vid has no " register`} {
		if !strings.Contains(d[i], want) {
			t.Errorf("difference %d = %q, want it to contain %q", i, d[i], want)
		}
	}
	noWant := oneCase(t, "# x\ntext:  ‸a\nkeys:  x\n")
	if d := Diff(noWant, good, "nvim"); len(d) != 1 || !strings.Contains(d[0], "no want:; nvim gives") {
		t.Errorf("no want: %q", d)
	}
}

func TestBless(t *testing.T) {
	c := oneCase(t, "# x\ntext:  ‸foo bar\nkeys:  dw\nreg:   \" c\n")
	got := &Result{Buf: Buf{"bar", 0}, Mode: "normal", Regs: map[rune]Reg{'"': {'"', 'c', "foo "}}}
	if !Bless(c, got) {
		t.Error("first bless should change the case")
	}
	if Bless(c, got) {
		t.Error("second bless should change nothing")
	}
	want := "# x\ntext:  ‸foo bar\nkeys:  dw\nwant:  ‸bar\nreg:   \" c foo␠\n"
	if f := Format([]*Case{c}); f != want {
		t.Errorf("blessed case:\n%s\nwant:\n%s", f, want)
	}
}

func TestRun(t *testing.T) {
	c := oneCase(t, "# x\ntext:  ‸a\nkeys:  x\nwant:  ‸\n")
	unsup := func(*Case) (*Result, error) { return nil, fmt.Errorf("x: %w", ErrUnsupported) }
	if o := Run(c, unsup, "vid"); o.Unsupported == nil || o.Err != nil {
		t.Errorf("unsupported: %+v", o)
	}
	broken := func(*Case) (*Result, error) { return nil, errors.New("boom") }
	if o := Run(c, broken, "vid"); o.Err == nil || o.Unsupported != nil {
		t.Errorf("error: %+v", o)
	}
	wrong := func(*Case) (*Result, error) { return &Result{Buf: Buf{"a", 0}, Mode: "normal"}, nil }
	if o := Run(c, wrong, "vid"); o.Diff == nil {
		t.Errorf("a wrong result should have a diff: %+v", o)
	}
}
