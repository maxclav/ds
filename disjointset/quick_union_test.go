package disjointset

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants verifies that every parent is an element, that walking up
// from any element reaches a root (no cycle), and that count is the number of
// roots.
func (q *QuickUnion) checkInvariants() error {
	n := len(q.parent)
	roots := 0
	for x, p := range q.parent {
		if p < 0 || p >= n {
			return fmt.Errorf("parent[%d] = %d is out of range in %v", x, p, q.parent)
		}
		if p == x {
			roots++
		}
	}
	for x := range n {
		if depth(q.parent, x) < 0 {
			return fmt.Errorf("cycle above %d in %v", x, q.parent)
		}
	}
	if roots != q.count {
		return fmt.Errorf("count = %d, but %d roots in %v", q.count, roots, q.parent)
	}
	return nil
}

// depth returns the number of links from x up to its root in the parent
// array, or -1 if the walk loops forever.
func depth(parent []int, x int) int {
	d := 0
	for parent[x] != x {
		if d == len(parent) {
			return -1
		}
		x = parent[x]
		d++
	}
	return d
}

func TestQuickUnion(t *testing.T) {
	testDisjointSet(t, func(n int) DisjointSet { return NewQuickUnion(n) })
}

func TestQuickUnionZeroValue(t *testing.T) {
	testZeroValue(t, new(QuickUnion))
}

func TestNewQuickUnion(t *testing.T) {
	for _, n := range []int{0, 1, 7} {
		q := NewQuickUnion(n)
		want := make([]int, n)
		for x := range n {
			want[x] = x
		}
		if !slices.Equal(q.parent, want) || q.count != n {
			t.Errorf("NewQuickUnion(%d): parent %v, count %d, want %v, %d", n, q.parent, q.count, want, n)
		}
	}
}

// TestQuickUnionUnion checks the lazy linking: after Union(a, b), a's root is
// a child of b's root, and nothing else moves.
func TestQuickUnionUnion(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		unions [][2]int
		want   []int // parent array at the end
	}{
		{"a's root under b's root", 3, [][2]int{{0, 1}}, []int{1, 1, 2}},
		{"reverse order", 3, [][2]int{{1, 0}}, []int{0, 0, 2}},
		{"roots are linked, not elements", 4, [][2]int{{0, 1}, {2, 3}, {0, 2}}, []int{1, 3, 3, 3}},
		{"chain", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, []int{1, 2, 3, 3}},
		{"same group is a no-op", 3, [][2]int{{0, 1}, {1, 0}, {0, 0}}, []int{1, 1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewQuickUnion(tt.n)
			for _, u := range tt.unions {
				q.Union(u[0], u[1])
			}
			if !slices.Equal(q.parent, tt.want) {
				t.Fatalf("parent = %v, want %v", q.parent, tt.want)
			}
			if err := q.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestQuickUnionWorstCase shows the weakness that WeightedQuickUnion fixes:
// merging each group into the next singleton builds a chain of height n-1.
func TestQuickUnionWorstCase(t *testing.T) {
	const n = 100
	q := NewQuickUnion(n)
	for x := range n - 1 {
		q.Union(x, x+1)
	}
	if got := depth(q.parent, 0); got != n-1 {
		t.Fatalf("depth of 0 = %d, want %d", got, n-1)
	}
	if got := q.Find(0); got != n-1 {
		t.Fatalf("Find(0) = %d, want %d", got, n-1)
	}
	if got := depth(q.parent, 0); got != n-1 {
		t.Fatalf("Find changed the tree: depth of 0 = %d, want %d", got, n-1)
	}
}

func TestQuickUnionRandom(t *testing.T) {
	testDifferential(t, new(QuickUnion), rand.New(rand.NewPCG(1, 2)), 3000)
}
