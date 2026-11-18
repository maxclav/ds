package rangequery

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

const versionOutOfRange = "rangequery: version out of range"

// newestVersion adapts a PersistentSegmentTree to RangeQuery, to reuse its
// tests: Update builds on the newest version and Query reads it.
type newestVersion[T any] struct{ *PersistentSegmentTree[T] }

func (s newestVersion[T]) Update(i int, value T) {
	s.PersistentSegmentTree.Update(s.Versions()-1, i, value)
}

func (s newestVersion[T]) Query(l, r int) T {
	return s.PersistentSegmentTree.Query(s.Versions()-1, l, r)
}

func TestPersistentSegmentTree(t *testing.T) {
	testRangeQuery(t, func(values []int) RangeQuery[int] {
		s := NewPersistentSegmentTree(values, add, 0)
		s.checkInvariants(t, 0, equal)
		return newestVersion[int]{s}
	})
	t.Run("Concat", func(t *testing.T) {
		testConcat(t, func(values []string) RangeQuery[string] {
			s := NewPersistentSegmentTree(values, concat, "")
			s.checkInvariants(t, 0, equal)
			return newestVersion[string]{s}
		})
	})
}

func TestPersistentSegmentTreeVersions(t *testing.T) {
	s := NewPersistentSegmentTree([]int{1, 2, 3, 4}, add, 0)
	v1 := s.Update(0, 1, 20)  // [1 20 3 4]
	v2 := s.Update(v1, 3, 40) // [1 20 3 40]
	v3 := s.Update(0, 0, 10)  // [10 2 3 4], a branch from version 0
	if v1 != 1 || v2 != 2 || v3 != 3 || s.Versions() != 4 {
		t.Fatalf("versions %d, %d, %d of %d, want 1, 2, 3 of 4", v1, v2, v3, s.Versions())
	}
	for v, want := range [][]int{{1, 2, 3, 4}, {1, 20, 3, 4}, {1, 20, 3, 40}, {10, 2, 3, 4}} {
		s.checkInvariants(t, v, equal)
		for l := 0; l <= len(want); l++ {
			for r := l; r <= len(want); r++ {
				if got := s.Query(v, l, r); got != sum(want[l:r]) {
					t.Errorf("Query(%d, %d, %d) = %d, want %d", v, l, r, got, sum(want[l:r]))
				}
			}
		}
	}
	if got, want := s.String(), "[10 2 3 4]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestPersistentSegmentTreePanics(t *testing.T) {
	mustPanic(t, "rangequery: nil combine function", func() { NewPersistentSegmentTree([]int{1}, nil, 0) })
	s := NewPersistentSegmentTree([]int{1, 2, 3}, add, 0)
	s.Update(0, 0, 5)
	tests := []struct {
		name string
		op   func()
		want string
	}{
		{"Update version before the start", func() { s.Update(-1, 0, 1) }, versionOutOfRange},
		{"Update version at Versions", func() { s.Update(2, 0, 1) }, versionOutOfRange},
		{"Update index out of range", func() { s.Update(1, 3, 1) }, indexOutOfRange},
		{"Query version before the start", func() { s.Query(-1, 0, 1) }, versionOutOfRange},
		{"Query version at Versions", func() { s.Query(2, 0, 1) }, versionOutOfRange},
		{"Query invalid range", func() { s.Query(1, 2, 1) }, invalidRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, tt.op)
			if s.Versions() != 2 {
				t.Errorf("Versions() = %d after a failed call, want 2", s.Versions())
			}
		})
	}
	var zero PersistentSegmentTree[int]
	if zero.Versions() != 0 || zero.Len() != 0 || zero.String() != "[]" {
		t.Errorf("zero value: Versions() = %d, Len() = %d, String() = %q", zero.Versions(), zero.Len(), zero.String())
	}
	mustPanic(t, versionOutOfRange, func() { zero.Query(0, 0, 0) })
}

// TestPersistentSegmentTreeSharesNodes counts the distinct nodes of every
// version: path copying adds at most one node per level for each Update.
func TestPersistentSegmentTreeSharesNodes(t *testing.T) {
	const n, updates = 100, 50
	s := NewPersistentSegmentTree(make([]int, n), add, 0)
	rng := rand.New(rand.NewPCG(1, 2))
	for range updates {
		s.Update(rng.IntN(s.Versions()), rng.IntN(n), rng.IntN(10))
	}
	seen := map[*persistentNode[int]]bool{}
	var walk func(k *persistentNode[int])
	walk = func(k *persistentNode[int]) {
		if k == nil || seen[k] {
			return
		}
		seen[k] = true
		walk(k.left)
		walk(k.right)
	}
	for _, root := range s.roots {
		walk(root)
	}
	if limit := 2*n - 1 + updates*(bits.Len(n)+1); len(seen) > limit {
		t.Errorf("%d distinct nodes, want at most %d", len(seen), limit)
	}
}

func TestPersistentSegmentTreeRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 3, 15, 16, 17, 100} {
		models := [][]int{make([]int, n)}
		for i := range models[0] {
			models[0][i] = rng.IntN(201) - 100
		}
		s := NewPersistentSegmentTree(models[0], add, 0)
		for range 1_000 {
			v := rng.IntN(s.Versions())
			if rng.IntN(2) == 0 {
				i, value := rng.IntN(n), rng.IntN(201)-100
				model := slices.Clone(models[v])
				model[i] = value
				models = append(models, model)
				s.checkInvariants(t, s.Update(v, i, value), equal)
				continue
			}
			l, r := rng.IntN(n+1), rng.IntN(n+1)
			l, r = min(l, r), max(l, r)
			if got, want := s.Query(v, l, r), sum(models[v][l:r]); got != want {
				t.Fatalf("n = %d: Query(%d, %d, %d) = %d, want %d", n, v, l, r, got, want)
			}
		}
		if got, want := s.String(), fmt.Sprint(models[len(models)-1]); got != want {
			t.Fatalf("n = %d: String() = %q, want %q", n, got, want)
		}
	}
}

// checkInvariants checks the shape of the tree of version, split at the
// middle down to one leaf per position, and that every inner node combines
// its two children.
func (s *PersistentSegmentTree[T]) checkInvariants(t *testing.T, version int, equal func(a, b T) bool) {
	t.Helper()
	root := s.roots[version]
	if s.n == 0 {
		if root != nil {
			t.Fatalf("version %d of an empty tree has a root", version)
		}
		return
	}
	var check func(k *persistentNode[T], lo, hi int)
	check = func(k *persistentNode[T], lo, hi int) {
		if k == nil {
			t.Fatalf("version %d: no node for [%d, %d)", version, lo, hi)
		}
		if hi-lo == 1 {
			if k.left != nil || k.right != nil {
				t.Fatalf("version %d: leaf %d has children", version, lo)
			}
			return
		}
		mid := (lo + hi) / 2
		check(k.left, lo, mid)
		check(k.right, mid, hi)
		if want := s.combine(k.left.value, k.right.value); !equal(k.value, want) {
			t.Fatalf("version %d: node [%d, %d) = %v, want %v", version, lo, hi, k.value, want)
		}
	}
	check(root, 0, s.n)
}
