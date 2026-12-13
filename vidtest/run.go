package vidtest

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Update is the -update flag: RunFiles writes the engine's answers into the case files'
// want:, mode: and reg: lines instead of checking them. Review the diff before
// committing. It is registered by any test binary that imports vidtest.
var Update = flag.Bool("update", false,
	"write want:, mode: and reg: contents from the engine into the case files; review the diff")

// Result is what an engine (vid, or nvim in the oracle) did with a case.
type Result struct {
	Buf  Buf
	Mode string       // in case-file words: normal, insert, …
	Regs map[rune]Reg // at least the registers the case names
}

// ErrUnsupported is what an Engine returns, or wraps, for a case whose keys it does
// not handle yet: the spec may run ahead of the engine (DESIGN §8.1).
var ErrUnsupported = errors.New("not supported yet")

// Engine runs a case's keys over its text.
type Engine func(c *Case) (*Result, error)

// Diff says how got differs from what c wants, one line per difference; nil when it
// agrees. who names the engine in the lines ("vid", "nvim").
func Diff(c *Case, got *Result, who string) []string {
	var d []string
	if !c.HasWant {
		d = append(d, fmt.Sprintf("no want:; %s gives: %s", who, ShowBuf(got.Buf)))
	} else if got.Buf != c.Want {
		d = append(d, fmt.Sprintf("want:  %s\n%-6s %s", ShowBuf(c.Want), who+":", ShowBuf(got.Buf)))
	}
	if got.Mode != c.ExpectedMode() {
		d = append(d, fmt.Sprintf("mode: want %s, %s is in %s", c.ExpectedMode(), who, got.Mode))
	}
	for _, want := range c.Regs {
		switch g, ok := got.Regs[want.Name]; {
		case !ok:
			d = append(d, fmt.Sprintf("reg: want %s, %s has no %c register", FormatReg(want), who, want.Name))
		case g != want:
			d = append(d, fmt.Sprintf("reg: want %s, %s has %s", FormatReg(want), who, FormatReg(g)))
		}
	}
	return d
}

// Bless writes got into c's want:, mode: and the contents of its reg: lines, and says
// whether anything changed. The registers a case checks stay its own choice; one the
// engine did not report is left as it was.
func Bless(c *Case, got *Result) bool {
	changed := !c.HasWant || c.Want != got.Buf || c.ExpectedMode() != got.Mode
	c.Want, c.HasWant = got.Buf, true
	c.Mode = got.Mode
	if c.Mode == "normal" {
		c.Mode = ""
	}
	for i, r := range c.Regs {
		if g, ok := got.Regs[r.Name]; ok && g != r {
			c.Regs[i] = g
			changed = true
		}
	}
	return changed
}

// Outcome is one case run through an engine.
type Outcome struct {
	Case        *Case
	Got         *Result
	Unsupported error    // the engine's ErrUnsupported, when it skipped the case
	Err         error    // the engine failed outright
	Diff        []string // how the result differs from the case; nil when it agrees
}

// Run runs one case through e.
func Run(c *Case, e Engine, who string) Outcome {
	o := Outcome{Case: c}
	got, err := e(c)
	switch {
	case errors.Is(err, ErrUnsupported):
		o.Unsupported = err
	case err != nil:
		o.Err = err
	default:
		o.Got = got
		o.Diff = Diff(c, got, who)
	}
	return o
}

// Report is the tally of a run.
type Report struct {
	Ran, Skipped, Failed int
}

func (r Report) String() string {
	return fmt.Sprintf("%d ran, %d failed, %d skipped (keys not supported yet)", r.Ran, r.Failed, r.Skipped)
}

// RunFiles runs every case in the files matching glob through e, as subtests per file
// and case. A case the engine does not support is skipped, and the count reported: the
// progress bar. With -update, results are written back into the files.
func RunFiles(t *testing.T, glob string, e Engine, who string) Report {
	t.Helper()
	files, err := filepath.Glob(glob)
	if err != nil || len(files) == 0 {
		t.Fatalf("no case files match %s", glob)
	}
	var rep Report
	for _, f := range files {
		cases, err := ParseFile(f)
		if err != nil {
			t.Fatal(err)
		}
		changed := false
		t.Run(filepath.Base(f), func(t *testing.T) {
			for _, c := range cases {
				o := Run(c, e, who)
				switch {
				case o.Unsupported != nil:
					rep.Skipped++
				case o.Err != nil:
					rep.Failed++
					t.Errorf("%s: %s: %v", c.Where(), c.Name(), o.Err)
				case *Update:
					rep.Ran++
					changed = Bless(c, o.Got) || changed
				case o.Diff != nil:
					rep.Ran++
					rep.Failed++
					t.Errorf("%s: %s\nkeys:  %s\n%s", c.Where(), c.Name(), c.Keys, strings.Join(o.Diff, "\n"))
				default:
					rep.Ran++
				}
			}
		})
		if changed {
			if err := WriteFile(f, cases); err != nil {
				t.Fatal(err)
			}
			t.Logf("updated %s from %s: review the diff", f, who)
		}
	}
	t.Logf("%s: %s", who, rep)
	return rep
}
