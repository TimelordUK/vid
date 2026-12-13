package motion

import (
	"path/filepath"
	"testing"

	"github.com/TimelordUK/vid/key"
	"github.com/TimelordUK/vid/text"
	"github.com/TimelordUK/vid/vidtest"
)

// TestCases runs every case in testdata/cases whose keys are only counts and motions,
// through a small normal-mode driver: the same spec the nvim oracle checks. Cases with
// other keys wait for the engine (Q-001) and are skipped here.
func TestCases(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "testdata", "cases", "*.txt"))
	if len(files) == 0 {
		t.Fatal("no case files")
	}
	ran := 0
	for _, f := range files {
		cases, err := vidtest.ParseFile(f)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(filepath.Base(f), func(t *testing.T) {
			for _, c := range cases {
				ks, err := key.Parse(c.Keys)
				if err != nil {
					t.Errorf("%s: %v", c.Where(), err)
					continue
				}
				if !c.HasWant || c.ExpectedMode() != "normal" || len(c.Regs) > 0 {
					continue
				}
				b := text.New(c.Text.Text)
				pos, ok := drive(b, c.Text.Cursor, ks)
				if !ok {
					continue
				}
				ran++
				got := vidtest.Buf{Text: b.String(), Cursor: pos}
				if got != c.Want {
					t.Errorf("%s: %s\n    keys:  %s\n    want:  %s\n    vid:   %s", c.Where(), c.Name(),
						c.Keys, vidtest.ShowBuf(c.Want), vidtest.ShowBuf(got))
				}
			}
		})
	}
	if ran < 100 {
		t.Errorf("only %d motion cases ran", ran)
	}
	t.Logf("%d motion cases", ran)
}

// drive runs keys that are all counts and motions; ok is false at any other key.
func drive(b *text.Buffer, pos int, ks []key.Key) (_ int, ok bool) {
	var last *Find
	var o Opts
	for i := 0; i < len(ks); {
		count := 0
		for i < len(ks) && ks[i].IsRune() && ks[i].Rune >= '0' && ks[i].Rune <= '9' &&
			(ks[i].Rune != '0' || count > 0) {
			count = count*10 + int(ks[i].Rune-'0')
			i++
		}
		if i == len(ks) {
			return 0, false
		}
		k := ks[i]
		i++
		next := func() (key.Key, bool) {
			if i == len(ks) {
				return key.Key{}, false
			}
			i++
			return ks[i-1], true
		}
		var t Target
		switch {
		case k == key.Of('h', 0) || k == key.Named(key.Left, 0):
			t = Left(b, pos, count)
		case k == key.Of('l', 0) || k == key.Named(key.Right, 0):
			t = Right(b, pos, count)
		case k == key.Named(key.BS, 0):
			t = LeftWrap(b, pos, count)
		case k == key.Of(' ', 0):
			t = RightWrap(b, pos, count)
		case k == key.Of('0', 0) || k == key.Named(key.Home, 0):
			t = LineStart(b, pos)
		case k == key.Of('^', 0):
			t = FirstNonBlank(b, pos)
		case k == key.Of('$', 0) || k == key.Named(key.End, 0):
			t = LineEnd(b, pos, count)
		case k == key.Of('_', 0):
			t = FirstNonBlankDown(b, pos, count)
		case k == key.Of('|', 0):
			t = Column(b, pos, count, o)
		case k == key.Of('w', 0) || k == key.Of('W', 0):
			t = WordForward(b, pos, count, k.Rune == 'W', o)
		case k == key.Of('b', 0) || k == key.Of('B', 0):
			t = WordBackward(b, pos, count, k.Rune == 'B', o)
		case k == key.Of('e', 0) || k == key.Of('E', 0):
			t = WordEnd(b, pos, count, k.Rune == 'E', o)
		case k == key.Of('g', 0):
			k2, ok := next()
			if !ok || (k2 != key.Of('e', 0) && k2 != key.Of('E', 0)) {
				return 0, false
			}
			t = WordEndBackward(b, pos, count, k2.Rune == 'E', o)
		case k == key.Of('f', 0) || k == key.Of('F', 0) || k == key.Of('t', 0) || k == key.Of('T', 0):
			c, ok := next()
			if !ok || !c.IsRune() {
				return 0, false
			}
			f := Find{Char: string(c.Rune), Back: k.Rune == 'F' || k.Rune == 'T', Till: k.Rune == 't' || k.Rune == 'T'}
			last = &f
			t = FindChar(b, pos, count, f, false)
		case k == key.Of(';', 0) || k == key.Of(',', 0):
			if last == nil {
				t = Target{Pos: pos, Fail: true}
				break
			}
			f := *last
			if k.Rune == ',' {
				f = f.Reverse()
			}
			t = FindChar(b, pos, count, f, true)
		case k == key.Of('%', 0) && count == 0:
			t = Match(b, pos)
		default:
			return 0, false
		}
		pos = t.Pos
	}
	return pos, true
}
