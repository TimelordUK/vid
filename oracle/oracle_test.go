package oracle

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TimelordUK/vid/vidtest"
)

var bless = flag.Bool("bless", false,
	"write want:, mode: and the reg: contents from nvim into the case files; review the diff")

// TestSpecAgainstNvim holds every case in testdata/cases to nvim. The case files
// are the spec; this proves the spec says what nvim does.
func TestSpecAgainstNvim(t *testing.T) {
	nv := startNvim(t)

	files, _ := filepath.Glob(filepath.Join("..", "testdata", "cases", "*.txt"))
	if len(files) == 0 {
		t.Fatal("no case files in testdata/cases")
	}
	var n int
	var spent time.Duration
	for _, f := range files {
		cases, err := vidtest.ParseFile(f)
		if err != nil {
			t.Fatal(err)
		}
		changed := false
		t.Run(filepath.Base(f), func(t *testing.T) {
			for _, c := range cases {
				t.Run(c.Name(), func(t *testing.T) {
					if c.OracleSkip != "" {
						t.Skip("oracle: skip — " + c.OracleSkip)
					}
					start := time.Now()
					got, err := nv.Run(c, regNames(c))
					spent += time.Since(start)
					n++
					if err != nil {
						t.Fatalf("%s: %v", c.Where(), err)
					}
					if *bless {
						changed = blessCase(c, got) || changed
						return
					}
					check(t, c, got)
				})
			}
		})
		if changed {
			if err := vidtest.WriteFile(f, cases); err != nil {
				t.Fatal(err)
			}
			t.Logf("blessed %s from nvim: review the diff", f)
		}
	}
	if n > 0 {
		t.Logf("oracle: %d cases in %v, %v a case", n, spent.Round(time.Millisecond), (spent / time.Duration(n)).Round(time.Microsecond))
	}
}

func regNames(c *vidtest.Case) []rune {
	var rs []rune
	for _, r := range c.Regs {
		rs = append(rs, r.Name)
	}
	return rs
}

func check(t *testing.T, c *vidtest.Case, got *Result) {
	t.Helper()
	if got.Err != "" {
		t.Errorf("%s: nvim raised: %s", c.Where(), got.Err)
	}
	if d := vidtest.Diff(c, result(got), "nvim"); d != nil {
		t.Errorf("%s: %s\nkeys:  %s\n%s  (go test -bless writes nvim's answer)", c.Where(), c.Name(), c.Keys,
			strings.Join(d, "\n"))
	}
}

// blessCase writes nvim's answer into the case and says whether anything changed.
func blessCase(c *vidtest.Case, got *Result) bool { return vidtest.Bless(c, result(got)) }

func result(r *Result) *vidtest.Result {
	return &vidtest.Result{Buf: r.Buf, Mode: r.Mode, Regs: r.Regs}
}

// startNvim starts nvim for a test, closed when it ends; skips without nvim unless
// VID_REQUIRE_NVIM is set.
func startNvim(t *testing.T) *Nvim {
	t.Helper()
	nv, err := Start()
	if errors.Is(err, ErrNoNvim) {
		if os.Getenv("VID_REQUIRE_NVIM") != "" {
			t.Fatal("nvim not on PATH and VID_REQUIRE_NVIM is set: CI must not skip the oracle")
		}
		t.Skip("nvim not on PATH: the oracle is skipped")
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { nv.Close() })
	t.Logf("oracle: nvim %s", nv.Version())
	return nv
}
