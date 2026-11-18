package rangequery

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

// span sums up a range by its first value, its last value and its minimum,
// and ok is false for the empty range. Combining spans is associative and
// idempotent but not commutative, so blocks combined out of order show up.
type span struct {
	first, last, min int
	ok               bool
}

func combineSpans(a, b span) span {
	if !a.ok {
		return b
	}
	if !b.ok {
		return a
	}
	return span{a.first, b.last, min(a.min, b.min), true}
}

// spans returns the one-value span of each value.
func spans(values []int) []span {
	s := make([]span, len(values))
	for i, v := range values {
		s[i] = span{v, v, v, true}
	}
	return s
}

func TestSparseTableCombines(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	tests := []struct {
		name     string
		combine  func(a, b int) int
		identity int
	}{
		{"min", func(a, b int) int { return min(a, b) }, math.MaxInt},
		{"max", func(a, b int) int { return max(a, b) }, math.MinInt},
		{"gcd", gcd, 0},
		{"and", func(a, b int) int { return a & b }, -1},
		{"or", func(a, b int) int { return a | b }, 0},
	}
	for _, tt := range tests {
		for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 9, 31, 33} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, n), func(t *testing.T) {
				values := make([]int, n)
				for i := range values {
					values[i] = rng.IntN(1000)
				}
				s := NewSparseTable(values, tt.combine, tt.identity)
				s.checkInvariants(t, equal)
				if s.Len() != n {
					t.Fatalf("Len() = %d, want %d", s.Len(), n)
				}
				for l := 0; l <= n; l++ {
					for r := l; r <= n; r++ {
						want := tt.identity
						for _, v := range values[l:r] {
							want = tt.combine(want, v)
						}
						if got := s.Query(l, r); got != want {
							t.Fatalf("Query(%d, %d) = %d, want %d (values %v)", l, r, got, want, values)
						}
					}
				}
				if got, want := s.String(), fmt.Sprint(values); got != want {
					t.Errorf("String() = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestSparseTableOrder(t *testing.T) {
	values := []int{5, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}
	s := NewSparseTable(spans(values), combineSpans, span{})
	s.checkInvariants(t, equal)
	for l := 0; l <= len(values); l++ {
		for r := l; r <= len(values); r++ {
			want := span{}
			if l < r {
				want = span{values[l], values[r-1], slices.Min(values[l:r]), true}
			}
			if got := s.Query(l, r); got != want {
				t.Errorf("Query(%d, %d) = %v, want %v", l, r, got, want)
			}
		}
	}
}

func TestSparseTableEmpty(t *testing.T) {
	for _, values := range [][]int{nil, {}} {
		s := NewSparseTable(values, gcd, 0)
		if n := s.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if got := s.Query(0, 0); got != 0 {
			t.Errorf("Query(0, 0) = %d, want 0", got)
		}
		if got := s.String(); got != "[]" {
			t.Errorf("String() = %q, want %q", got, "[]")
		}
		mustPanic(t, invalidRange, func() { s.Query(0, 1) })
	}
}

func TestSparseTablePanics(t *testing.T) {
	mustPanic(t, "rangequery: nil combine function", func() { NewSparseTable([]int{1}, nil, 0) })
	s := NewSparseTable([]int{1, 2, 3}, gcd, 0)
	for _, rg := range [][2]int{{-1, 2}, {0, 4}, {2, 1}, {4, 4}} {
		mustPanic(t, invalidRange, func() { s.Query(rg[0], rg[1]) })
	}
}

func TestSparseTableCopiesValues(t *testing.T) {
	values := []int{4, 6, 8}
	s := NewSparseTable(values, gcd, 0)
	values[0] = 3
	if got := s.Query(0, 3); got != 2 {
		t.Errorf("Query(0, 3) = %d after the caller changed its slice, want 2", got)
	}
}

// checkInvariants checks the number and the length of the levels, and that
// every entry of a level combines two entries of the level below.
func (s *SparseTable[T]) checkInvariants(t *testing.T, equal func(a, b T) bool) {
	t.Helper()
	n := len(s.table[0])
	if want := max(bits.Len(uint(n)), 1); len(s.table) != want {
		t.Fatalf("%d levels for %d values, want %d", len(s.table), n, want)
	}
	for j := 1; j < len(s.table); j++ {
		if want := n - 1<<j + 1; len(s.table[j]) != want {
			t.Fatalf("len(table[%d]) = %d, want %d", j, len(s.table[j]), want)
		}
		for i, got := range s.table[j] {
			if want := s.combine(s.table[j-1][i], s.table[j-1][i+1<<(j-1)]); !equal(got, want) {
				t.Fatalf("table[%d][%d] = %v, want %v", j, i, got, want)
			}
		}
	}
}
