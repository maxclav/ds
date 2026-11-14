package disjointset

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants verifies that every parent is an element, that there is no
// cycle, that count is the number of roots, that each root's size is the
// number of elements in its tree, and that union by size kept every tree of k
// elements at most log2(k) high.
func (w *WeightedQuickUnion) checkInvariants() error {
	n := len(w.parent)
	if len(w.size) != n {
		return fmt.Errorf("%d sizes for %d elements", len(w.size), n)
	}
	for x, p := range w.parent {
		if p < 0 || p >= n {
			return fmt.Errorf("parent[%d] = %d is out of range in %v", x, p, w.parent)
		}
	}
	members := make([]int, n) // members[r] counts the elements of root r's tree
	height := make([]int, n)  // height[r] is the height of root r's tree
	for x := range n {
		d := depth(w.parent, x)
		if d < 0 {
			return fmt.Errorf("cycle above %d in %v", x, w.parent)
		}
		r := x
		for w.parent[r] != r {
			r = w.parent[r]
		}
		members[r]++
		height[r] = max(height[r], d)
	}
	roots := 0
	for r := range n {
		if w.parent[r] != r {
			continue
		}
		roots++
		if w.size[r] != members[r] {
			return fmt.Errorf("size[%d] = %d, but its tree has %d elements in %v", r, w.size[r], members[r], w.parent)
		}
		if limit := bits.Len(uint(members[r])) - 1; height[r] > limit {
			return fmt.Errorf("tree of %d has %d elements and height %d > %d in %v", r, members[r], height[r], limit, w.parent)
		}
	}
	if roots != w.count {
		return fmt.Errorf("count = %d, but %d roots in %v", w.count, roots, w.parent)
	}
	return nil
}

func TestWeightedQuickUnion(t *testing.T) {
	testDisjointSet(t, func(n int) DisjointSet { return NewWeightedQuickUnion(n) })
}

func TestWeightedQuickUnionZeroValue(t *testing.T) {
	testZeroValue(t, new(WeightedQuickUnion))
}

func TestNewWeightedQuickUnion(t *testing.T) {
	for _, n := range []int{0, 1, 7} {
		w := NewWeightedQuickUnion(n)
		parent, size := make([]int, n), make([]int, n)
		for x := range n {
			parent[x], size[x] = x, 1
		}
		if !slices.Equal(w.parent, parent) || !slices.Equal(w.size, size) || w.count != n {
			t.Errorf("NewWeightedQuickUnion(%d): parent %v, size %v, count %d", n, w.parent, w.size, w.count)
		}
	}
}

// TestWeightedQuickUnionUnion checks union by size: the smaller tree goes
// under the larger one whatever the argument order, and b's root goes under
// a's root on a tie.
func TestWeightedQuickUnionUnion(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		unions [][2]int
		parent []int // parent array at the end
		size   []int // size of each root at the end, 0 for other elements
	}{
		{"tie: b under a", 3, [][2]int{{0, 1}}, []int{0, 0, 2}, []int{2, 0, 1}},
		{"tie, reverse order", 3, [][2]int{{1, 0}}, []int{1, 1, 2}, []int{0, 2, 1}},
		{"smaller first argument", 3, [][2]int{{0, 1}, {2, 0}}, []int{0, 0, 0}, []int{3, 0, 0}},
		{"smaller second argument", 3, [][2]int{{0, 1}, {0, 2}}, []int{0, 0, 0}, []int{3, 0, 0}},
		{"two pairs", 4, [][2]int{{0, 1}, {2, 3}, {0, 2}}, []int{0, 0, 0, 2}, []int{4, 0, 0, 0}},
		{"pair into triple", 5, [][2]int{{0, 1}, {0, 2}, {3, 4}, {4, 1}}, []int{0, 0, 0, 0, 3}, []int{5, 0, 0, 0, 0}},
		{"same group is a no-op", 3, [][2]int{{0, 1}, {1, 0}, {1, 1}}, []int{0, 0, 2}, []int{2, 0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWeightedQuickUnion(tt.n)
			for _, u := range tt.unions {
				w.Union(u[0], u[1])
			}
			if !slices.Equal(w.parent, tt.parent) {
				t.Fatalf("parent = %v, want %v", w.parent, tt.parent)
			}
			for x, want := range tt.size {
				if w.parent[x] == x && w.size[x] != want {
					t.Fatalf("size[%d] = %d, want %d", x, w.size[x], want)
				}
			}
			if err := w.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestWeightedQuickUnionPathCompression checks that Find and Connected hang
// every element they walk through directly under the root.
func TestWeightedQuickUnionPathCompression(t *testing.T) {
	// Merging pairs, then pairs of pairs, then the two halves builds the
	// tallest tree union by size allows on 8 elements: 7 -> 6 -> 4 -> 0.
	build := func() *WeightedQuickUnion {
		w := NewWeightedQuickUnion(8)
		for _, u := range [][2]int{{0, 1}, {2, 3}, {4, 5}, {6, 7}, {0, 2}, {4, 6}, {0, 4}} {
			w.Union(u[0], u[1])
		}
		return w
	}
	if got, want := build().parent, []int{0, 0, 0, 2, 0, 4, 4, 6}; !slices.Equal(got, want) {
		t.Fatalf("parent = %v, want %v", got, want)
	}
	tests := []struct {
		name string
		op   func(w *WeightedQuickUnion)
		want []int // parent array after op
	}{
		{"Find on the deepest", func(w *WeightedQuickUnion) { w.Find(7) }, []int{0, 0, 0, 2, 0, 4, 0, 0}},
		{"Find on a root", func(w *WeightedQuickUnion) { w.Find(0) }, []int{0, 0, 0, 2, 0, 4, 4, 6}},
		{"Find on a child of the root", func(w *WeightedQuickUnion) { w.Find(4) }, []int{0, 0, 0, 2, 0, 4, 4, 6}},
		{"Connected walks both paths", func(w *WeightedQuickUnion) { w.Connected(3, 5) }, []int{0, 0, 0, 0, 0, 0, 4, 6}},
		{"String flattens everything", func(w *WeightedQuickUnion) { _ = w.String() }, []int{0, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := build()
			tt.op(w)
			if !slices.Equal(w.parent, tt.want) {
				t.Fatalf("parent = %v, want %v", w.parent, tt.want)
			}
			if err := w.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestWeightedQuickUnionHeight builds the worst case for union by size,
// merging trees of equal size round after round, and checks that the height
// reaches log2(n) and no more.
func TestWeightedQuickUnionHeight(t *testing.T) {
	const n = 1 << 10
	w := NewWeightedQuickUnion(n)
	for half := 1; half < n; half *= 2 {
		for x := 0; x < n; x += 2 * half {
			w.Union(x, x+half)
		}
	}
	if err := w.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	if got := depth(w.parent, n-1); got != 10 {
		t.Fatalf("depth of %d = %d, want 10", n-1, got)
	}
	if got := w.Find(n - 1); got != 0 {
		t.Fatalf("Find(%d) = %d, want 0", n-1, got)
	}
	if got := depth(w.parent, n-1); got != 1 {
		t.Fatalf("depth of %d after Find = %d, want 1", n-1, got)
	}
}

func TestWeightedQuickUnionRandom(t *testing.T) {
	testDifferential(t, new(WeightedQuickUnion), rand.New(rand.NewPCG(1, 2)), 3000)
}
