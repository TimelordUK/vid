// Package engine is vid's engine as far as step 1 goes (DESIGN §11): normal mode,
// counts and the motions, fed one key at a time. It is internal while the public
// Editor (C-003) waits for step 2 and the spikes that may shape it (Q-004, H-012);
// `vid run`, the smoke host and the case-file tests drive it meanwhile.
package engine

import (
	"fmt"

	"github.com/TimelordUK/vid/key"
	"github.com/TimelordUK/vid/motion"
	"github.com/TimelordUK/vid/text"
)

// Engine is one buffer being edited.
type Engine struct {
	b       *text.Buffer
	cursor  int
	pending []key.Key    // keys of a command not yet complete: "2", "g", "f", "3f"
	last    *motion.Find // the last f, F, t or T, for ; and ,
	opts    motion.Opts
	bell    bool
}

// UnsupportedError is a key vid does not handle yet. The keys before it took effect;
// it and any pending keys did not.
type UnsupportedError struct {
	Keys []key.Key // the pending keys and the unsupported one
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("not supported yet: %s", key.Format(e.Keys))
}

// New makes an engine over s with the cursor at byte offset cursor, kept on a
// character as normal mode keeps it.
func New(s string, cursor int) *Engine {
	b := text.New(s)
	cursor = max(0, min(cursor, b.Len()))
	return &Engine{b: b, cursor: normal(b, cursor)}
}

// normal moves an offset to where a normal-mode cursor may rest: the start of its
// grapheme, and off the end of a line that has characters.
func normal(b *text.Buffer, off int) int {
	line := b.LineOf(off)
	at := b.LineStart(line)
	for next := b.NextGrapheme(at); next <= off && next < b.LineEnd(line); next = b.NextGrapheme(at) {
		at = next
	}
	return at
}

// Text is the buffer's text.
func (e *Engine) Text() string { return e.b.String() }

// Cursor is the cursor's byte offset.
func (e *Engine) Cursor() int { return e.cursor }

// Mode is the mode, in case-file words. Step 1 has only normal mode.
func (e *Engine) Mode() string { return "normal" }

// Pending is the keys of a command not yet complete, in vim notation: "2", "g", "3f".
func (e *Engine) Pending() string { return key.Format(e.pending) }

// Bell says whether the last command failed, where vim would beep.
func (e *Engine) Bell() bool { return e.bell }

// Feed gives the engine keys, in order. It stops at the first key it does not handle,
// returning an *UnsupportedError.
func (e *Engine) Feed(ks ...key.Key) error {
	for _, k := range ks {
		if err := e.feed(k); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) feed(k key.Key) error {
	if k == key.Named(key.Esc, 0) {
		// Esc drops a half-typed command; with nothing pending vim beeps.
		e.bell = len(e.pending) == 0
		e.pending = e.pending[:0]
		return nil
	}
	e.pending = append(e.pending, k)
	cmd, state := parse(e.pending)
	switch state {
	case incomplete:
		return nil
	case unsupported:
		err := &UnsupportedError{Keys: append([]key.Key(nil), e.pending...)}
		e.pending = e.pending[:0]
		return err
	}
	e.pending = e.pending[:0]
	t := e.run(cmd)
	e.cursor, e.bell = t.Pos, t.Fail
	return nil
}

// command is a complete normal-mode command: a count, a key, and for some keys one
// more (the g in ge, the character after f).
type command struct {
	count int // 0 when none was typed
	key   key.Key
	arg   key.Key
}

type parseState int

const (
	complete parseState = iota
	incomplete
	unsupported
)

// maxCount caps a typed count, as vim does, so it cannot overflow.
const maxCount = 99_999_999

// parse reads pending keys as a command.
func parse(ks []key.Key) (command, parseState) {
	var c command
	i := 0
	for ; i < len(ks); i++ {
		k := ks[i]
		if !k.IsRune() || k.Rune < '0' || k.Rune > '9' || (k.Rune == '0' && c.count == 0) {
			break
		}
		c.count = min(c.count*10+int(k.Rune-'0'), maxCount)
	}
	if i == len(ks) {
		return c, incomplete
	}
	c.key = ks[i]
	rest := ks[i+1:]
	switch {
	case c.key == key.Of('g', 0) || isFind(c.key):
		if len(rest) == 0 {
			return c, incomplete
		}
		c.arg = rest[0]
		if c.key == key.Of('g', 0) && c.arg != key.Of('e', 0) && c.arg != key.Of('E', 0) {
			return c, unsupported
		}
		if isFind(c.key) && !c.arg.IsRune() {
			return c, unsupported
		}
	case c.key == key.Of('%', 0) && c.count > 0:
		return c, unsupported // {count}% comes with gg and G (V-005)
	case !simple[c.key]:
		return c, unsupported
	}
	return c, complete
}

func isFind(k key.Key) bool {
	return k == key.Of('f', 0) || k == key.Of('F', 0) || k == key.Of('t', 0) || k == key.Of('T', 0)
}

// simple are the one-key motions.
var simple = map[key.Key]bool{}

func init() {
	for _, r := range "hl ^$_|wbeWBE;,%0" {
		simple[key.Of(r, 0)] = true
	}
	for _, n := range []key.Name{key.Left, key.Right, key.BS, key.Home, key.End} {
		simple[key.Named(n, 0)] = true
	}
}

// run carries out a complete command.
func (e *Engine) run(c command) motion.Target {
	b, pos, n, o := e.b, e.cursor, c.count, e.opts
	switch k := c.key; {
	case k == key.Of('h', 0) || k == key.Named(key.Left, 0):
		return motion.Left(b, pos, n)
	case k == key.Of('l', 0) || k == key.Named(key.Right, 0):
		return motion.Right(b, pos, n)
	case k == key.Named(key.BS, 0):
		return motion.LeftWrap(b, pos, n)
	case k == key.Of(' ', 0):
		return motion.RightWrap(b, pos, n)
	case k == key.Of('0', 0) || k == key.Named(key.Home, 0):
		return motion.LineStart(b, pos)
	case k == key.Of('^', 0):
		return motion.FirstNonBlank(b, pos)
	case k == key.Of('$', 0) || k == key.Named(key.End, 0):
		return motion.LineEnd(b, pos, n)
	case k == key.Of('_', 0):
		return motion.FirstNonBlankDown(b, pos, n)
	case k == key.Of('|', 0):
		return motion.Column(b, pos, n, o)
	case k == key.Of('w', 0) || k == key.Of('W', 0):
		return motion.WordForward(b, pos, n, k.Rune == 'W', o)
	case k == key.Of('b', 0) || k == key.Of('B', 0):
		return motion.WordBackward(b, pos, n, k.Rune == 'B', o)
	case k == key.Of('e', 0) || k == key.Of('E', 0):
		return motion.WordEnd(b, pos, n, k.Rune == 'E', o)
	case k == key.Of('g', 0):
		return motion.WordEndBackward(b, pos, n, c.arg.Rune == 'E', o)
	case isFind(k):
		f := motion.Find{
			Char: string(c.arg.Rune),
			Back: k.Rune == 'F' || k.Rune == 'T',
			Till: k.Rune == 't' || k.Rune == 'T',
		}
		e.last = &f
		return motion.FindChar(b, pos, n, f, false)
	case k == key.Of(';', 0) || k == key.Of(',', 0):
		if e.last == nil {
			return motion.Target{Pos: pos, Fail: true}
		}
		f := *e.last
		if k.Rune == ',' {
			f = f.Reverse()
		}
		return motion.FindChar(b, pos, n, f, true)
	case k == key.Of('%', 0):
		return motion.Match(b, pos)
	}
	panic("engine: parse accepted " + c.key.String() + " but run has no case for it")
}
