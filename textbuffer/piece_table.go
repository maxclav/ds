package textbuffer

import (
	"slices"
	"strings"
)

var _ TextBuffer = (*PieceTable)(nil)

// PieceTable is a TextBuffer that never moves text once stored. The original
// text stays in a read-only buffer, inserted text is appended to an
// append-only add buffer, and the document is a list of pieces, each naming a
// span of one of the two buffers. Insert and Delete only split, add and drop
// pieces, so they cost O(p) where p is the number of pieces, and since no
// text is ever overwritten, undo only has to restore an old piece list. Early
// Microsoft Word used it, and VS Code keeps its pieces in a balanced tree (a
// piece tree).
//
// The zero value is an empty table ready to use.
type PieceTable struct {
	orig   string  // read-only original text
	add    []byte  // append-only text of every insert
	pieces []piece // the document, in order, with no empty piece
	n      int     // length of the document
}

// piece is a span of the original buffer, or of the add buffer when add is set.
type piece struct {
	add           bool
	start, length int
}

// NewPieceTable returns a piece table whose original buffer is text. It runs
// in O(1): strings are immutable, so text is kept as is, not copied.
func NewPieceTable(text string) *PieceTable {
	p := &PieceTable{orig: text, n: len(text)}
	if text != "" {
		p.pieces = []piece{{start: 0, length: len(text)}}
	}
	return p
}

// Len returns the length of the text in bytes. It runs in O(1).
func (p *PieceTable) Len() int { return p.n }

// Insert appends s to the add buffer and inserts a piece for it before
// position i, splitting the piece that contains i. Typing at the end of the
// previous insert only extends its piece. It runs in O(p + m) amortized, where
// p is the number of pieces and m = len(s). It panics unless 0 <= i <= Len.
func (p *PieceTable) Insert(i int, s string) {
	checkInsert(i, p.n)
	if s == "" {
		return
	}
	start := len(p.add)
	p.add = append(p.add, s...)
	p.n += len(s)
	k := p.split(i)
	if k > 0 && p.pieces[k-1].add && p.pieces[k-1].start+p.pieces[k-1].length == start {
		p.pieces[k-1].length += len(s)
		return
	}
	p.pieces = slices.Insert(p.pieces, k, piece{add: true, start: start, length: len(s)})
}

// Delete removes n bytes starting at position i by splitting the pieces at
// both ends of the range and dropping the pieces in between. The text itself
// stays in its buffer. It runs in O(p), where p is the number of pieces. It
// panics if n < 0 or [i, i+n) is not inside [0, Len].
func (p *PieceTable) Delete(i, n int) {
	checkDelete(i, n, p.n)
	if n == 0 {
		return
	}
	from := p.split(i)
	to := p.split(i + n)
	p.pieces = slices.Delete(p.pieces, from, to)
	p.n -= n
}

// Slice returns the text from position i to j-1, like s[i:j]. It runs in
// O(p + j - i), where p is the number of pieces, and panics like s[i:j] would
// when the bounds are out of range.
func (p *PieceTable) Slice(i, j int) string {
	checkSlice(i, j, p.n)
	var b strings.Builder
	b.Grow(j - i)
	pos := 0
	for _, pc := range p.pieces {
		if pos >= j {
			break
		}
		if lo, hi := max(i, pos)-pos, min(j, pos+pc.length)-pos; lo < hi {
			if pc.add {
				b.Write(p.add[pc.start+lo : pc.start+hi])
			} else {
				b.WriteString(p.orig[pc.start+lo : pc.start+hi])
			}
		}
		pos += pc.length
	}
	return b.String()
}

// String returns the whole text. It runs in O(p + n), where p is the number
// of pieces.
func (p *PieceTable) String() string { return p.Slice(0, p.n) }

// Clear empties the table and releases both buffers. It runs in O(1).
func (p *PieceTable) Clear() { *p = PieceTable{} }

// split makes a piece boundary at position pos, splitting the piece that
// contains it in two, and returns the index of the first piece at or after
// pos (len(pieces) when pos is the end).
func (p *PieceTable) split(pos int) int {
	for k, pc := range p.pieces {
		if pos == 0 {
			return k
		}
		if pos < pc.length {
			p.pieces = slices.Insert(p.pieces, k+1, piece{add: pc.add, start: pc.start + pos, length: pc.length - pos})
			p.pieces[k].length = pos
			return k + 1
		}
		pos -= pc.length
	}
	return len(p.pieces)
}
