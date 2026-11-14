package textbuffer

import (
	"strings"
	"testing"
)

func FuzzGapBuffer(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, text string, ops []byte) {
		fuzzEdits(t, NewGapBuffer(text), text, ops)
	})
}

func FuzzPieceTable(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, text string, ops []byte) {
		fuzzEdits(t, NewPieceTable(text), text, ops)
	})
}

func FuzzRope(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, text string, ops []byte) {
		fuzzEdits(t, NewRope(text), text, ops)
	})
}

// addSeeds adds a seed corpus of (initial text, encoded edits) pairs; see
// fuzzEdits for the encoding.
func addSeeds(f *testing.F) {
	f.Add("", []byte{})
	f.Add("", []byte{0, 0, 5, 'h', 'e', 'l', 'l', 'o', 0, 255, 1, '!', 3, 0, 255})
	f.Add("hello world", []byte{0, 128, 3, 'a', 'b', 'c', 2, 10, 50, 3, 0, 255, 1, 255, 200, 2, 0, 255})
	f.Add(strings.Repeat("0123456789", 30), []byte{1, 128, 255, 2, 64, 128, 3, 30, 255, 0, 255, 2, 'z', 'z', 1, 0, 100, 3, 100, 100})
	f.Add("cleared then reused", []byte{1, 128, 200, 255, 0, 0, 0, 0, 3, 'n', 'e', 'w', 1, 255, 70, 2, 30, 128})
}

// fuzzEdits decodes ops into edits, applies them to b, which holds want, and
// mirrors them on a plain string, failing at the first difference. Each edit
// takes three bytes: an opcode, a position scaled to [0, Len], and an amount.
// Opcode 255 clears the buffer; otherwise opcode%4 picks one of: insert the
// next amount bytes of ops, insert amount copies of a letter (long runs span
// rope leaves), delete up to amount bytes, or check a slice.
func fuzzEdits(t *testing.T, b TextBuffer, want string, ops []byte) {
	expectText(t, b, want)
	for len(ops) >= 3 {
		op, x, y := ops[0], int(ops[1]), int(ops[2])
		ops = ops[3:]
		n := len(want)
		i := x * n / 255
		switch {
		case op == 255:
			b.Clear()
			want = ""
		case op%4 == 0:
			k := min(y, len(ops))
			s := string(ops[:k])
			ops = ops[k:]
			b.Insert(i, s)
			want = want[:i] + s + want[i:]
		case op%4 == 1:
			s := strings.Repeat(string(rune('a'+op%26)), y)
			b.Insert(i, s)
			want = want[:i] + s + want[i:]
		case op%4 == 2:
			k := y * (n - i) / 255
			b.Delete(i, k)
			want = want[:i] + want[i+k:]
		case op%4 == 3:
			j := i + y*(n-i)/255
			if got := b.Slice(i, j); got != want[i:j] {
				t.Fatalf("Slice(%d, %d) = %q, want %q", i, j, got, want[i:j])
			}
		}
		expectText(t, b, want)
	}
}
