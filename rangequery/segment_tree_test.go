package rangequery

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// equal reports whether a == b, for checkInvariants.
func equal[T comparable](a, b T) bool { return a == b }

func add(a, b int) int { return a + b }

func concat(a, b string) string { return a + b }

func TestSegmentTree(t *testing.T) {
	testRangeQuery(t, func(values []int) RangeQuery[int] {
		s := NewSegmentTree(values, add, 0)
		s.checkInvariants(t, equal)
		return s
	})
	t.Run("Concat", func(t *testing.T) {
		testConcat(t, func(values []string) RangeQuery[string] {
			s := NewSegmentTree(values, concat, "")
			s.checkInvariants(t, equal)
			return s
		})
	})
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// matrix is a 2x2 matrix, whose product is associative but not commutative.
type matrix [2][2]int

func mul(a, b matrix) matrix {
	var c matrix
	for i := range 2 {
		for j := range 2 {
			c[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j]
		}
	}
	return c
}

func TestSegmentTreeCombines(t *testing.T) {
	values := []int{12, 18, 7, 30, 42, 5, 9}
	tests := []struct {
		name     string
		combine  func(a, b int) int
		identity int
	}{
		{"min", func(a, b int) int { return min(a, b) }, math.MaxInt},
		{"max", func(a, b int) int { return max(a, b) }, math.MinInt},
		{"gcd", gcd, 0},
		{"product", func(a, b int) int { return a * b }, 1},
		{"xor", func(a, b int) int { return a ^ b }, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSegmentTree(values, tt.combine, tt.identity)
			s.Update(3, 6)
			s.checkInvariants(t, equal)
			model := slices.Clone(values)
			model[3] = 6
			for l := 0; l <= len(model); l++ {
				for r := l; r <= len(model); r++ {
					want := tt.identity
					for _, v := range model[l:r] {
						want = tt.combine(want, v)
					}
					if got := s.Query(l, r); got != want {
						t.Errorf("Query(%d, %d) = %d, want %d", l, r, got, want)
					}
				}
			}
		})
	}
}

func TestSegmentTreeMatrixProduct(t *testing.T) {
	// Fibonacci matrices and swaps: the product of a range depends on order.
	values := []matrix{{{1, 1}, {1, 0}}, {{0, 1}, {1, 0}}, {{2, 0}, {0, 1}}, {{1, 1}, {1, 0}}, {{1, 0}, {3, 1}}}
	identity := matrix{{1, 0}, {0, 1}}
	s := NewSegmentTree(values, mul, identity)
	s.checkInvariants(t, equal)
	for l := 0; l <= len(values); l++ {
		for r := l; r <= len(values); r++ {
			want := identity
			for _, m := range values[l:r] {
				want = mul(want, m)
			}
			if got := s.Query(l, r); got != want {
				t.Errorf("Query(%d, %d) = %v, want %v", l, r, got, want)
			}
		}
	}
}

func TestNewSegmentTreeNilCombine(t *testing.T) {
	mustPanic(t, "rangequery: nil combine function", func() { NewSegmentTree([]int{1}, nil, 0) })
}

func TestSegmentTreeRandomMin(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 3, 15, 16, 17, 100} {
		model := make([]int, n)
		for i := range model {
			model[i] = rng.IntN(1000)
		}
		s := NewSegmentTree(model, func(a, b int) int { return min(a, b) }, math.MaxInt)
		for range 1_000 {
			if rng.IntN(2) == 0 {
				i, v := rng.IntN(n), rng.IntN(1000)
				s.Update(i, v)
				model[i] = v
			} else {
				l, r := rng.IntN(n+1), rng.IntN(n+1)
				l, r = min(l, r), max(l, r)
				want := math.MaxInt
				if l < r {
					want = slices.Min(model[l:r])
				}
				if got := s.Query(l, r); got != want {
					t.Fatalf("n = %d: Query(%d, %d) = %d, want %d", n, l, r, got, want)
				}
			}
			s.checkInvariants(t, equal)
		}
	}
}

// checkInvariants checks the shape of the tree, that the padding leaves hold
// the identity and that every inner node combines its two children.
func (s *SegmentTree[T]) checkInvariants(t *testing.T, equal func(a, b T) bool) {
	t.Helper()
	if s.size < max(s.n, 1) || s.size&(s.size-1) != 0 || (s.size > 1 && s.size/2 >= s.n) {
		t.Fatalf("size = %d is not the smallest power of two >= max(n, 1), n = %d", s.size, s.n)
	}
	if len(s.tree) != 2*s.size {
		t.Fatalf("len(tree) = %d, want %d", len(s.tree), 2*s.size)
	}
	for i := s.size + s.n; i < 2*s.size; i++ {
		if !equal(s.tree[i], s.identity) {
			t.Fatalf("padding leaf tree[%d] = %v, want the identity %v", i, s.tree[i], s.identity)
		}
	}
	for k := 1; k < s.size; k++ {
		if want := s.combine(s.tree[2*k], s.tree[2*k+1]); !equal(s.tree[k], want) {
			t.Fatalf("tree[%d] = %v, want %v", k, s.tree[k], want)
		}
	}
}
