package engine

import (
	"errors"
	"fmt"

	"github.com/TimelordUK/vid/key"
	"github.com/TimelordUK/vid/vidtest"
)

// RunCase is the engine as vidtest sees it, for the tests and `vid run --case`. Keys
// the engine does not handle yet, and cases that check registers (C-004), are
// vidtest.ErrUnsupported: skipped, not failed.
func RunCase(c *vidtest.Case) (*vidtest.Result, error) {
	if len(c.Regs) > 0 {
		return nil, fmt.Errorf("registers: %w", vidtest.ErrUnsupported)
	}
	ks, err := key.Parse(c.Keys)
	if err != nil {
		return nil, err
	}
	e := New(c.Text.Text, c.Text.Cursor)
	var unsup *UnsupportedError
	if err := e.Feed(ks...); errors.As(err, &unsup) {
		return nil, fmt.Errorf("%v: %w", err, vidtest.ErrUnsupported)
	} else if err != nil {
		return nil, err
	}
	return &vidtest.Result{Buf: vidtest.Buf{Text: e.Text(), Cursor: e.Cursor()}, Mode: e.Mode()}, nil
}
