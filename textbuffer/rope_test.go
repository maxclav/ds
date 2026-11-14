package textbuffer

import (
	"math/bits"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestRope(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer { return NewRope(text) })
	})
	t.Run("ZeroValue", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer {
			var r Rope
			r.Insert(0, text)
			return &r
		})
	})
}

func TestNewRopeIsPerfectlyBalanced(t *testing.T) {
	tests := []struct {
		n, wantLeaves, wantHeight int
	}{
		{0, 0, 0},
		{1, 1, 0},
		{maxLeaf, 1, 0},
		{maxLeaf + 1, 2, 1},
		{2 * maxLeaf, 2, 1},
		{3 * maxLeaf, 3, 2},
		{1000, 16, 4},
		{1001 * maxLeaf, 1001, 10},
	}
	for _, tt := range tests {
		text := strings.Repeat("x", tt.n)
		r := NewRope(text)
		expectText(t, r, text)
		if got := r.root.leaves(); got != tt.wantLeaves {
			t.Errorf("n = %d: %d leaves, want %d", tt.n, got, tt.wantLeaves)
		}
		if got := r.root.depth(); got != tt.wantHeight {
			t.Errorf("n = %d: height %d, want %d", tt.n, got, tt.wantHeight)
		}
	}
}

func TestRopeTypingFillsLeaves(t *testing.T) {
	tests := []struct {
		name string
		pos  func(r *Rope, k int) int // where the k-th byte goes
	}{
		{"append", func(r *Rope, _ int) int { return r.Len() }},
		{"prepend", func(*Rope, int) int { return 0 }},
		{"cursor moving forward", func(_ *Rope, k int) int { return 500 + k }},
		{"same place", func(*Rope, int) int { return 500 }},
	}
	const typed = 10000
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := strings.Repeat("-", 1000)
			r := NewRope(text)
			for k := range typed {
				r.Insert(tt.pos(r, k), "x")
			}
			r.checkInvariants(t)
			// Merging at the seam keeps the leaves at least 80% full on average.
			if leaves, most := r.root.leaves(), 5*(r.Len()+maxLeaf-1)/maxLeaf/4; leaves > most {
				t.Errorf("%d leaves for %d bytes, want at most %d", leaves, r.Len(), most)
			}
			// AVL height is at most about 1.44 log2(leaves).
			if h, most := r.root.depth(), 3*bits.Len(uint(r.root.leaves()))/2+1; h > most {
				t.Errorf("height %d, want at most %d", h, most)
			}
		})
	}
}

func TestRopeRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	text := randomText(rng, 5000)
	// Inserts of up to 300 bytes span several leaves.
	randomEdits(t, NewRope(text), text, rng, 3000, 300)
}

// checkInvariants checks the rope's tree: leaves hold 1 to maxLeaf bytes,
// internal nodes have two children, a correct weight and height, and the AVL
// balance, and the tree holds Len bytes.
func (r *Rope) checkInvariants(t testing.TB) {
	t.Helper()
	if n := r.root.check(t); n != r.n {
		t.Fatalf("tree holds %d bytes, Len is %d", n, r.n)
	}
}

// check checks the subtree at t and returns its length. It does not call
// tb.Helper, which would cost a stack walk per node.
func (t *ropeNode) check(tb testing.TB) int {
	switch {
	case t == nil:
		return 0
	case (t.left == nil) != (t.right == nil):
		tb.Fatalf("node with one child")
	case t.isLeaf():
		if len(t.leaf) == 0 || len(t.leaf) > maxLeaf || t.height != 0 {
			tb.Fatalf("leaf %q of height %d: want 1 to %d bytes and height 0", t.leaf, t.height, maxLeaf)
		}
		return len(t.leaf)
	}
	ln, rn := t.left.check(tb), t.right.check(tb)
	switch {
	case t.leaf != "":
		tb.Fatalf("internal node holds text %q", t.leaf)
	case t.weight != ln:
		tb.Fatalf("weight %d, left subtree holds %d bytes", t.weight, ln)
	case t.height != max(t.left.height, t.right.height)+1:
		tb.Fatalf("height %d, children have heights %d and %d", t.height, t.left.height, t.right.height)
	case t.left.height-t.right.height > 1 || t.right.height-t.left.height > 1:
		tb.Fatalf("unbalanced node: children have heights %d and %d", t.left.height, t.right.height)
	}
	return ln + rn
}

// leaves returns the number of leaves under t.
func (t *ropeNode) leaves() int {
	switch {
	case t == nil:
		return 0
	case t.isLeaf():
		return 1
	}
	return t.left.leaves() + t.right.leaves()
}

// depth returns the height of t, measured rather than read from the nodes.
func (t *ropeNode) depth() int {
	if t == nil || t.isLeaf() {
		return 0
	}
	return max(t.left.depth(), t.right.depth()) + 1
}
