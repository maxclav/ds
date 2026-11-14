package rangequery

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// sumLen is a range sum that carries the length of the range, so that adding
// v to every value can grow the sum by v times the length.
type sumLen struct{ sum, len int }

// affine is the update x -> a*x + b. It adds (a = 1), scales (b = 0) and
// assigns (a = 0), and its composition is not commutative.
type affine struct{ a, b int }

func addSumLen(x, y sumLen) sumLen { return sumLen{x.sum + y.sum, x.len + y.len} }

func applyAffine(f affine, x sumLen) sumLen { return sumLen{f.a*x.sum + f.b*x.len, x.len} }

// composeAffine returns f after g: a_f*(a_g*x + b_g) + b_f.
func composeAffine(f, g affine) affine { return affine{f.a * g.a, f.a*g.b + f.b} }

// newAffineSum returns a range affine, range sum tree over values.
func newAffineSum(values []int) *LazySegmentTree[sumLen, affine] {
	leaves := make([]sumLen, len(values))
	for i, v := range values {
		leaves[i] = sumLen{v, 1}
	}
	return NewLazySegmentTree(leaves, addSumLen, sumLen{}, applyAffine, composeAffine, affine{1, 0})
}

// assign is the update x -> v, or no change when ok is false.
type assign struct {
	v  int
	ok bool
}

// newAssignMin returns a range assign, range min tree over values.
func newAssignMin(values []int) *LazySegmentTree[int, assign] {
	return NewLazySegmentTree(values,
		func(a, b int) int { return min(a, b) },
		math.MaxInt,
		func(f assign, x int) int {
			if f.ok {
				return f.v
			}
			return x
		},
		func(f, g assign) assign {
			if f.ok {
				return f
			}
			return g
		},
		assign{},
	)
}

// shift moves every lowercase letter of s by k places in the alphabet, which
// distributes over concatenation.
func shift(k int, s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = 'a' + byte((int(c-'a')+k)%26)
		}
	}
	return string(b)
}

// newShiftConcat returns a range shift, range concatenation tree over values.
func newShiftConcat(values []string) *LazySegmentTree[string, int] {
	return NewLazySegmentTree(values, concat, "", shift, func(f, g int) int { return (f + g) % 26 }, 0)
}

func TestLazySegmentTree(t *testing.T) {
	times := func(a, b int) int { return a * b }
	testRangeQuery(t, func(values []int) RangeQuery[int] {
		// Range multiply, range sum: scaling distributes over a sum.
		s := NewLazySegmentTree(values, add, 0, times, times, 1)
		s.checkInvariants(t, equal)
		return s
	})
	t.Run("Concat", func(t *testing.T) {
		testConcat(t, func(values []string) RangeQuery[string] {
			s := newShiftConcat(values)
			s.checkInvariants(t, equal)
			return s
		})
	})
}

func TestLazySegmentTreeApply(t *testing.T) {
	type rangeAdd struct{ l, r, add int }
	tests := []struct {
		name    string
		values  []int
		applies []rangeAdd
		want    []int
	}{
		{"whole range", []int{1, 2, 3}, []rangeAdd{{0, 3, 10}}, []int{11, 12, 13}},
		{"prefix", []int{1, 2, 3}, []rangeAdd{{0, 2, 10}}, []int{11, 12, 3}},
		{"suffix", []int{1, 2, 3}, []rangeAdd{{1, 3, 10}}, []int{1, 12, 13}},
		{"one position", []int{1, 2, 3}, []rangeAdd{{1, 2, -5}}, []int{1, -3, 3}},
		{"empty range", []int{1, 2, 3}, []rangeAdd{{1, 1, 5}}, []int{1, 2, 3}},
		{"single value", []int{4}, []rangeAdd{{0, 1, 1}, {0, 1, 2}}, []int{7}},
		{"overlapping", []int{0, 0, 0, 0, 0}, []rangeAdd{{0, 3, 1}, {2, 5, 2}, {1, 4, 3}}, []int{1, 4, 6, 5, 2}},
		{"nested", []int{0, 0, 0, 0, 0, 0}, []rangeAdd{{0, 6, 1}, {1, 5, 1}, {2, 4, 1}}, []int{1, 2, 3, 3, 2, 1}},
		{"power of two", []int{1, 2, 3, 4, 5, 6, 7, 8}, []rangeAdd{{3, 7, 100}, {0, 4, -1}}, []int{0, 1, 2, 103, 105, 106, 107, 8}},
		{"one past a power of two", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, []rangeAdd{{1, 9, 1}, {7, 9, 10}}, []int{1, 3, 4, 5, 6, 7, 8, 19, 20}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newAffineSum(tt.values)
			for _, a := range tt.applies {
				s.Apply(a.l, a.r, affine{1, a.add})
				s.checkInvariants(t, equal)
			}
			for l := 0; l <= len(tt.want); l++ {
				for r := l; r <= len(tt.want); r++ {
					if got, want := s.Query(l, r), (sumLen{sum(tt.want[l:r]), r - l}); got != want {
						t.Fatalf("Query(%d, %d) = %v, want %v", l, r, got, want)
					}
				}
			}
			s.checkInvariants(t, equal)
		})
	}
}

func TestLazySegmentTreeUpdateAfterApply(t *testing.T) {
	s := newAffineSum([]int{1, 2, 3, 4})
	s.Apply(0, 4, affine{1, 10})
	s.Update(1, sumLen{5, 1}) // replaces the value, pending add included
	s.Apply(1, 3, affine{2, 0})
	s.checkInvariants(t, equal)
	if got, want := s.Query(0, 4), (sumLen{11 + 10 + 26 + 14, 4}); got != want {
		t.Errorf("Query(0, 4) = %v, want %v", got, want)
	}
	if got, want := s.String(), "[{11 1} {10 1} {26 1} {14 1}]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	s.checkInvariants(t, equal)
}

func TestLazySegmentTreeApplyPanics(t *testing.T) {
	tests := []struct {
		name string
		l, r int
	}{
		{"before the start", -1, 2},
		{"past Len", 0, 4},
		{"l > r", 2, 1},
		{"empty range past Len", 4, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newAffineSum([]int{1, 2, 3})
			mustPanic(t, invalidRange, func() { s.Apply(tt.l, tt.r, affine{1, 1}) })
			if got := s.Query(0, 3); got != (sumLen{6, 3}) {
				t.Errorf("Query(0, 3) = %v after a failed Apply, want {6 3}", got)
			}
		})
	}
}

func TestNewLazySegmentTreeNilFunctions(t *testing.T) {
	const want = "rangequery: nil combine, apply or compose function"
	times := func(a, b int) int { return a * b }
	tests := []struct {
		name           string
		combine, apply func(a, b int) int
		compose        func(f, g int) int
	}{
		{"combine", nil, times, times},
		{"apply", add, nil, times},
		{"compose", add, times, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, want, func() { NewLazySegmentTree([]int{1}, tt.combine, 0, tt.apply, tt.compose, 1) })
		})
	}
}

func TestLazySegmentTreeRandom(t *testing.T) {
	t.Run("AffineSum", func(t *testing.T) {
		testLazyRandom(t,
			func(values []sumLen) *LazySegmentTree[sumLen, affine] {
				return NewLazySegmentTree(values, addSumLen, sumLen{}, applyAffine, composeAffine, affine{1, 0})
			},
			func(rng *rand.Rand) sumLen { return sumLen{rng.IntN(201) - 100, 1} },
			func(rng *rand.Rand) affine { return affine{rng.IntN(5) - 2, rng.IntN(21) - 10} },
			equal,
		)
	})
	t.Run("AssignMin", func(t *testing.T) {
		testLazyRandom(t, newAssignMin,
			func(rng *rand.Rand) int { return rng.IntN(1000) },
			func(rng *rand.Rand) assign { return assign{rng.IntN(1000), rng.IntN(4) != 0} },
			equal,
		)
	})
	t.Run("ShiftConcat", func(t *testing.T) {
		testLazyRandom(t, newShiftConcat,
			func(rng *rand.Rand) string { return string(rune('a' + rng.IntN(26))) },
			func(rng *rand.Rand) int { return rng.IntN(26) },
			equal,
		)
	})
}

// testLazyRandom runs random Update, Apply and Query calls on a tree from
// newTree and on a brute-force slice that uses the tree's own functions,
// checking the invariants after every call.
func testLazyRandom[T, F any](t *testing.T, newTree func(values []T) *LazySegmentTree[T, F], randValue func(*rand.Rand) T, randUpdate func(*rand.Rand) F, equal func(a, b T) bool) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 3, 15, 16, 17, 100} {
		model := make([]T, n)
		for i := range model {
			model[i] = randValue(rng)
		}
		s := newTree(model)
		for range 1_000 {
			l, r := rng.IntN(n+1), rng.IntN(n+1)
			l, r = min(l, r), max(l, r)
			switch rng.IntN(3) {
			case 0:
				i, v := rng.IntN(n), randValue(rng)
				s.Update(i, v)
				model[i] = v
			case 1:
				f := randUpdate(rng)
				s.Apply(l, r, f)
				for i := l; i < r; i++ {
					model[i] = s.apply(f, model[i])
				}
			case 2:
				want := s.identity
				for _, v := range model[l:r] {
					want = s.combine(want, v)
				}
				if got := s.Query(l, r); !equal(got, want) {
					t.Fatalf("n = %d: Query(%d, %d) = %v, want %v", n, l, r, got, want)
				}
			}
			s.checkInvariants(t, equal)
		}
		if got, want := s.String(), fmt.Sprint(model); got != want {
			t.Fatalf("n = %d: String() = %q, want %q", n, got, want)
		}
		s.checkInvariants(t, equal)
	}
}

// checkInvariants checks the shape of the tree, that the padding leaves hold
// the identity and that every inner node k holds its pending update applied to
// the combination of its two children.
func (s *LazySegmentTree[T, F]) checkInvariants(t *testing.T, equal func(a, b T) bool) {
	t.Helper()
	if s.size != 1<<s.log || s.size < max(s.n, 1) || (s.size > 1 && s.size/2 >= s.n) {
		t.Fatalf("size = %d, log = %d: not the smallest power of two >= max(n, 1), n = %d", s.size, s.log, s.n)
	}
	if len(s.tree) != 2*s.size || len(s.lazy) != s.size {
		t.Fatalf("len(tree) = %d, len(lazy) = %d, want %d and %d", len(s.tree), len(s.lazy), 2*s.size, s.size)
	}
	for i := s.size + s.n; i < 2*s.size; i++ {
		if !equal(s.tree[i], s.identity) {
			t.Fatalf("padding leaf tree[%d] = %v, want the identity %v", i, s.tree[i], s.identity)
		}
	}
	for k := 1; k < s.size; k++ {
		if want := s.apply(s.lazy[k], s.combine(s.tree[2*k], s.tree[2*k+1])); !equal(s.tree[k], want) {
			t.Fatalf("tree[%d] = %v, want %v", k, s.tree[k], want)
		}
	}
}
