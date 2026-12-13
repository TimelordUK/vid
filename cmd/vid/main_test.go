package main

import (
	"bytes"
	"strings"
	"testing"
)

func vid(args ...string) (code int, stdout, stderr string) {
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestRunKeys(t *testing.T) {
	code, out, _ := vid("run", "--text", "foo ‸bar baz", "--keys", "w")
	want := "# vid run\ntext:  foo ‸bar baz\nkeys:  w\nwant:  foo bar ‸baz\n"
	if code != 0 || out != want {
		t.Errorf("exit %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestRunMarkAndEscapes(t *testing.T) {
	code, out, _ := vid("run", "--text", "a | (^b)␤c", "--mark", "^", "--keys", "%")
	if code != 0 || !strings.Contains(out, "want:\n    a | ‸(b)\n    c\n") {
		t.Errorf("exit %d, output:\n%s", code, out)
	}
}

func TestRunReports(t *testing.T) {
	for _, c := range []struct {
		args   []string
		code   int
		stderr string
	}{
		{[]string{"run", "--text", "‸foo", "--keys", "dw"}, 1, "not supported yet: d"},
		{[]string{"run", "--text", "‸foo", "--keys", "<Ecs>"}, 2, "unknown key name"},
		{[]string{"run", "--text", "‸foo", "--keys", "h"}, 0, "vim would beep"},
		{[]string{"run", "--text", "‸foo", "--keys", "l2"}, 0, "keys left pending: 2"},
		{[]string{"run", "--text", "a‸b‸c", "--keys", "l"}, 2, "more than one cursor marker"},
		{[]string{"run", "--text", "foo"}, 2, "--keys is required"},
		{[]string{"nope"}, 2, "unknown command"},
		{nil, 2, "usage:"},
	} {
		code, _, stderr := vid(c.args...)
		if code != c.code || !strings.Contains(stderr, c.stderr) {
			t.Errorf("vid %q: exit %d, stderr %q; want exit %d and %q", c.args, code, stderr, c.code, c.stderr)
		}
	}
}

func TestRunCases(t *testing.T) {
	code, out, _ := vid("run", "--case", "../../testdata/cases/*.txt")
	if code != 0 || !strings.Contains(out, "0 failed") {
		t.Errorf("exit %d, output:\n%s", code, out)
	}
}
