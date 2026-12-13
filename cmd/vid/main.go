// Command vid is vid's smoke host (DESIGN §7): as thin a host as can be, for testing
// and for feel. Step 1 has its non-interactive half:
//
//	vid run --text 'foo ‸bar baz' --keys 'w'     # the final state, as a case file
//	vid run --text 'a | ^b' --mark '^' --keys '%'  # another cursor marker, for jq's |
//	vid run --case 'testdata/cases/*.txt'        # run case files, as the tests do
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/TimelordUK/vid/internal/engine"
	"github.com/TimelordUK/vid/key"
	"github.com/TimelordUK/vid/vidtest"
)

const usage = `vid: a vi-mode buffer editor as a Go library; this is its smoke host.

usage:
  vid run --text TEXT --keys KEYS [--mark M]   run keys over text, print the result as a case file
  vid run --case GLOB [FILE...]                run case files through vid

TEXT holds one cursor marker (‸, or --mark); ␤ ␠ ⇥ are a newline, a space and a tab,
as in case files. KEYS are in vim notation: 'ciwname<Esc>', '2w', 'f<Space>'.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main, testable: it returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCmd(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "vid: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func runCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vid run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	textArg := fs.String("text", "", "the text, with one cursor marker")
	keys := fs.String("keys", "", "keys in vim notation")
	mark := fs.String("mark", vidtest.Cursor, "the cursor marker in --text")
	cases := fs.String("case", "", "a glob of case files to run")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *cases != "" || fs.NArg() > 0 {
		return runCases(*cases, fs.Args(), stdout, stderr)
	}
	if *keys == "" {
		fmt.Fprint(stderr, "vid run: --keys is required (or --case)\n\n"+usage)
		return 2
	}
	return runKeys(*textArg, *keys, *mark, stdout, stderr)
}

// runKeys runs keys over text and prints a case file a person can paste into the spec.
func runKeys(textArg, keys, mark string, stdout, stderr io.Writer) int {
	s := vidtest.Unescape(textArg)
	if mark != vidtest.Cursor {
		if strings.Contains(s, vidtest.Cursor) {
			fmt.Fprintf(stderr, "vid run: --text holds %s, but --mark is %q\n", vidtest.Cursor, mark)
			return 2
		}
		s = strings.Replace(s, mark, vidtest.Cursor, 1)
	}
	if !strings.Contains(s, vidtest.Cursor) {
		s = vidtest.Cursor + s // no marker: the cursor starts at the beginning
	}
	buf, err := vidtest.ParseBuf(s)
	if err != nil {
		fmt.Fprintf(stderr, "vid run: --text: %v\n", err)
		return 2
	}
	ks, err := key.Parse(keys)
	if err != nil {
		fmt.Fprintf(stderr, "vid run: --keys: %v\n", err)
		return 2
	}
	e := engine.New(buf.Text, buf.Cursor)
	if err := e.Feed(ks...); err != nil {
		fmt.Fprintf(stderr, "vid run: %v\n", err)
		return 1
	}
	c := &vidtest.Case{Comments: []string{"vid run"}, Text: buf, Keys: keys}
	vidtest.Bless(c, &vidtest.Result{Buf: vidtest.Buf{Text: e.Text(), Cursor: e.Cursor()}, Mode: e.Mode()})
	fmt.Fprint(stdout, vidtest.Format([]*vidtest.Case{c}))
	if p := e.Pending(); p != "" {
		fmt.Fprintf(stderr, "vid run: keys left pending: %s\n", p)
	}
	if e.Bell() {
		fmt.Fprintln(stderr, "vid run: the last command failed (vim would beep)")
	}
	return 0
}

// runCases runs case files through the engine and reports as the tests do.
func runCases(glob string, files []string, stdout, stderr io.Writer) int {
	if glob != "" {
		m, err := filepath.Glob(glob)
		if err != nil || len(m) == 0 {
			fmt.Fprintf(stderr, "vid run: no case files match %q\n", glob)
			return 2
		}
		files = append(m, files...)
	}
	var rep vidtest.Report
	for _, f := range files {
		cs, err := vidtest.ParseFile(f)
		if err != nil {
			fmt.Fprintf(stderr, "vid run: %v\n", err)
			return 2
		}
		for _, c := range cs {
			o := vidtest.Run(c, engine.RunCase, "vid")
			switch {
			case o.Unsupported != nil:
				rep.Skipped++
			case o.Err != nil:
				rep.Failed++
				fmt.Fprintf(stdout, "FAIL %s: %s\n    %v\n", c.Where(), c.Name(), o.Err)
			case o.Diff != nil:
				rep.Ran++
				rep.Failed++
				fmt.Fprintf(stdout, "FAIL %s: %s\nkeys:  %s\n%s\n\n", c.Where(), c.Name(), c.Keys,
					strings.Join(o.Diff, "\n"))
			default:
				rep.Ran++
			}
		}
	}
	fmt.Fprintf(stdout, "vid: %s\n", rep)
	if rep.Failed > 0 {
		return 1
	}
	return 0
}
