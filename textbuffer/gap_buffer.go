package textbuffer

import (
	"fmt"
	"strings"
)

var _ TextBuffer = (*GapBuffer)(nil)

// GapBuffer is a TextBuffer stored in one byte slice with a gap of free space
// at the last edit point: the text is buf[:start] followed by buf[end:].
// Inserting or deleting at the gap only moves its edges, so typing and
// deleting around a cursor is cheap; an edit elsewhere first moves the gap
// there, which copies the bytes in between. Emacs stores its buffers this
// way, and it is the usual answer to LeetCode 2296 "Design a Text Editor".
//
// The zero value is an empty buffer ready to use.
type GapBuffer struct {
	buf        []byte
	start, end int // the gap is buf[start:end]
}

// NewGapBuffer returns a gap buffer holding text, with the gap at the end.
// It runs in O(n).
func NewGapBuffer(text string) *GapBuffer {
	return &GapBuffer{buf: []byte(text), start: len(text), end: len(text)}
}

// Len returns the length of the text in bytes. It runs in O(1).
func (g *GapBuffer) Len() int { return len(g.buf) - (g.end - g.start) }

// Insert inserts s before position i, moving the gap to i first. It runs in
// O(d + m) amortized, where d is the distance the gap moves and m = len(s).
// It panics unless 0 <= i <= Len.
func (g *GapBuffer) Insert(i int, s string) {
	checkInsert(i, g.Len())
	g.moveGap(i)
	g.grow(len(s))
	g.start += copy(g.buf[g.start:], s)
}

// Delete removes n bytes starting at position i by moving the gap to i and
// widening it over them. It runs in O(d), where d is the distance the gap
// moves. It panics if n < 0 or [i, i+n) is not inside [0, Len].
func (g *GapBuffer) Delete(i, n int) {
	checkDelete(i, n, g.Len())
	g.moveGap(i)
	g.end += n
}

// Slice returns the text from position i to j-1, like s[i:j]. It runs in
// O(j-i) and panics like s[i:j] would when the bounds are out of range.
func (g *GapBuffer) Slice(i, j int) string {
	checkSlice(i, j, g.Len())
	gap := g.end - g.start
	switch {
	case j <= g.start:
		return string(g.buf[i:j])
	case i >= g.start:
		return string(g.buf[i+gap : j+gap])
	}
	var b strings.Builder
	b.Grow(j - i)
	b.Write(g.buf[i:g.start])
	b.Write(g.buf[g.end : j+gap])
	return b.String()
}

// String returns the whole text. It runs in O(n).
func (g *GapBuffer) String() string { return g.Slice(0, g.Len()) }

// Clear empties the buffer and releases its memory. It runs in O(1).
func (g *GapBuffer) Clear() { *g = GapBuffer{} }

// moveGap moves the gap so it starts at text position i, copying the bytes
// between the old and the new place across it.
func (g *GapBuffer) moveGap(i int) {
	switch {
	case i < g.start: // buf[i:start] moves to the end of the gap
		n := g.start - i
		copy(g.buf[g.end-n:g.end], g.buf[i:g.start])
		g.start, g.end = i, g.end-n
	case i > g.start: // the n bytes after the gap move to its start
		n := i - g.start
		copy(g.buf[g.start:], g.buf[g.end:g.end+n])
		g.start, g.end = i, g.end+n
	}
}

// grow makes the gap at least need bytes wide. The buffer at least doubles
// each time, so a run of inserts copies O(1) amortized bytes per byte added.
func (g *GapBuffer) grow(need int) {
	if g.end-g.start >= need {
		return
	}
	size := max(2*len(g.buf), g.Len()+need)
	buf := make([]byte, size)
	copy(buf, g.buf[:g.start])
	tail := len(g.buf) - g.end
	copy(buf[size-tail:], g.buf[g.end:])
	g.buf, g.end = buf, size-tail
}

// The bounds checks below are shared by every TextBuffer in this package.

// checkInsert panics unless 0 <= i <= n.
func checkInsert(i, n int) {
	if i < 0 || i > n {
		panic(fmt.Sprintf("textbuffer: insert position %d out of range [0, %d]", i, n))
	}
}

// checkDelete panics if k < 0 or [i, i+k) is not inside [0, n].
func checkDelete(i, k, n int) {
	if k < 0 {
		panic(fmt.Sprintf("textbuffer: negative delete count %d", k))
	}
	if i < 0 || i > n || k > n-i {
		panic(fmt.Sprintf("textbuffer: delete range [%d, %d+%d) out of range [0, %d]", i, i, k, n))
	}
}

// checkSlice panics like s[i:j] would on a string of length n, with the
// runtime's wording.
func checkSlice(i, j, n int) {
	switch {
	case j < 0:
		panic(fmt.Sprintf("textbuffer: slice bounds out of range [:%d]", j))
	case j > n:
		panic(fmt.Sprintf("textbuffer: slice bounds out of range [:%d] with length %d", j, n))
	case i < 0:
		panic(fmt.Sprintf("textbuffer: slice bounds out of range [%d:]", i))
	case i > j:
		panic(fmt.Sprintf("textbuffer: slice bounds out of range [%d:%d]", i, j))
	}
}
