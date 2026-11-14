package textbuffer

import (
	"math/rand/v2"
	"testing"
)

func TestPieceTable(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer { return NewPieceTable(text) })
	})
	t.Run("ZeroValue", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer {
			var p PieceTable
			p.Insert(0, text)
			return &p
		})
	})
}

func TestPieceTablePieces(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		edit       func(p *PieceTable)
		want       string
		wantPieces int
	}{
		{"new keeps the text as one piece", "hello world", func(*PieceTable) {}, "hello world", 1},
		{"new empty has no piece", "", func(*PieceTable) {}, "", 0},
		{"insert in the middle splits a piece", "hello world", func(p *PieceTable) { p.Insert(5, ",") }, "hello, world", 3},
		{"insert at the end adds a piece", "hello world", func(p *PieceTable) { p.Insert(11, "!") }, "hello world!", 2},
		{"insert at the start adds a piece", "hello world", func(p *PieceTable) { p.Insert(0, ">") }, ">hello world", 2},
		{"typing extends the last insert's piece", "hello world", func(p *PieceTable) {
			p.Insert(5, ",")
			p.Insert(6, " dear")
		}, "hello, dear world", 3},
		{"typing elsewhere does not", "hello world", func(p *PieceTable) {
			p.Insert(5, ",")
			p.Insert(0, ">")
		}, ">hello, world", 4},
		{"delete inside a piece splits it", "hello world", func(p *PieceTable) { p.Delete(2, 3) }, "he world", 2},
		{"delete at the start trims a piece", "hello world", func(p *PieceTable) { p.Delete(0, 6) }, "world", 1},
		{"delete across pieces", "hello world", func(p *PieceTable) {
			p.Insert(5, ",")
			p.Delete(3, 5)
		}, "helorld", 2},
		{"delete everything", "hello world", func(p *PieceTable) { p.Delete(0, 11) }, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewPieceTable(tt.text)
			tt.edit(p)
			expectText(t, p, tt.want)
			if len(p.pieces) != tt.wantPieces {
				t.Errorf("%d pieces %v, want %d", len(p.pieces), p.pieces, tt.wantPieces)
			}
		})
	}
}

func TestPieceTableBuffersOnlyGrow(t *testing.T) {
	p := NewPieceTable("abc")
	p.Insert(1, "X")
	p.Delete(0, 2)
	p.Insert(0, "YZ")
	p.Delete(1, 3)
	expectText(t, p, "Y")
	if p.orig != "abc" {
		t.Errorf("original buffer = %q, want %q", p.orig, "abc")
	}
	if got := string(p.add); got != "XYZ" {
		t.Errorf("add buffer = %q, want every inserted text in order, %q", got, "XYZ")
	}
}

func TestPieceTableRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	text := randomText(rng, 1000)
	randomEdits(t, NewPieceTable(text), text, rng, 3000, 100)
}

// checkInvariants checks that every piece is non-empty and inside its buffer,
// and that the pieces add up to Len.
func (p *PieceTable) checkInvariants(t testing.TB) {
	t.Helper()
	total := 0
	for k, pc := range p.pieces {
		size := len(p.orig)
		if pc.add {
			size = len(p.add)
		}
		if pc.length <= 0 || pc.start < 0 || pc.start+pc.length > size {
			t.Fatalf("piece %d %+v is empty or outside its %d-byte buffer", k, pc, size)
		}
		total += pc.length
	}
	if total != p.n {
		t.Fatalf("pieces hold %d bytes, Len is %d", total, p.n)
	}
}
