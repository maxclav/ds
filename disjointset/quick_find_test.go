package disjointset

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants verifies that every id names an element that is its own
// representative, and that count is the number of representatives.
func (q *QuickFind) checkInvariants() error {
	roots := 0
	for x, id := range q.id {
		if id < 0 || id >= len(q.id) {
			return fmt.Errorf("id[%d] = %d is out of range in %v", x, id, q.id)
		}
		if q.id[id] != id {
			return fmt.Errorf("id[%d] = %d is not a representative in %v", x, id, q.id)
		}
		if id == x {
			roots++
		}
	}
	if roots != q.count {
		return fmt.Errorf("count = %d, but %d representatives in %v", q.count, roots, q.id)
	}
	return nil
}

func TestQuickFind(t *testing.T) {
	testDisjointSet(t, func(n int) DisjointSet { return NewQuickFind(n) })
}

func TestQuickFindZeroValue(t *testing.T) {
	testZeroValue(t, new(QuickFind))
}

func TestNewQuickFind(t *testing.T) {
	for _, n := range []int{0, 1, 7} {
		q := NewQuickFind(n)
		want := make([]int, n)
		for x := range n {
			want[x] = x
		}
		if !slices.Equal(q.id, want) || q.count != n {
			t.Errorf("NewQuickFind(%d): id %v, count %d, want %v, %d", n, q.id, q.count, want, n)
		}
	}
}

// TestQuickFindUnion checks the eager relabeling: after Union(a, b), every
// element of a's group carries b's representative.
func TestQuickFindUnion(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		unions [][2]int
		want   []int // id array at the end
	}{
		{"a takes b's id", 3, [][2]int{{0, 1}}, []int{1, 1, 2}},
		{"reverse order", 3, [][2]int{{1, 0}}, []int{0, 0, 2}},
		{"whole group relabeled", 5, [][2]int{{0, 1}, {2, 1}, {3, 4}, {4, 0}}, []int{1, 1, 1, 1, 1}},
		{"other groups untouched", 6, [][2]int{{0, 1}, {2, 3}, {4, 5}, {3, 1}}, []int{1, 1, 1, 1, 5, 5}},
		{"same group is a no-op", 3, [][2]int{{0, 1}, {1, 0}}, []int{1, 1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewQuickFind(tt.n)
			for _, u := range tt.unions {
				q.Union(u[0], u[1])
			}
			if !slices.Equal(q.id, tt.want) {
				t.Fatalf("id = %v, want %v", q.id, tt.want)
			}
			if err := q.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestQuickFindRandom(t *testing.T) {
	testDifferential(t, new(QuickFind), rand.New(rand.NewPCG(1, 2)), 3000)
}
