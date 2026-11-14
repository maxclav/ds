package rangequery

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestFenwickTree(t *testing.T) {
	testRangeQuery(t, func(values []int) RangeQuery[int] {
		f := NewFenwickTree(values...)
		f.checkInvariants(t)
		return f
	})
}

func TestFenwickTreeZeroValue(t *testing.T) {
	var f FenwickTree[int]
	if n := f.Len(); n != 0 {
		t.Errorf("Len() = %d, want 0", n)
	}
	if got := f.PrefixSum(0); got != 0 {
		t.Errorf("PrefixSum(0) = %d, want 0", got)
	}
	if got := f.Query(0, 0); got != 0 {
		t.Errorf("Query(0, 0) = %d, want 0", got)
	}
	if s := f.String(); s != "[]" {
		t.Errorf("String() = %q, want %q", s, "[]")
	}
	mustPanic(t, indexOutOfRange, func() { f.Add(0, 1) })
	mustPanic(t, indexOutOfRange, func() { f.PrefixSum(1) })
}

func TestFenwickTreeAddPrefixSum(t *testing.T) {
	type add struct{ i, delta int }
	tests := []struct {
		name   string
		values []int
		adds   []add
		want   []int // PrefixSum(i) for every i from 0 to Len
	}{
		{"no adds", []int{3, 1, 4, 1, 5}, nil, []int{0, 3, 4, 8, 9, 14}},
		{"add to the first", []int{3, 1, 4}, []add{{0, 10}}, []int{0, 13, 14, 18}},
		{"add to the last", []int{3, 1, 4}, []add{{2, -4}}, []int{0, 3, 4, 4}},
		{"add zero", []int{3, 1}, []add{{1, 0}}, []int{0, 3, 4}},
		{"adds pile up", []int{0, 0, 0, 0}, []add{{1, 2}, {1, 3}, {3, -1}}, []int{0, 0, 5, 5, 4}},
		{"power of two length", []int{1, 1, 1, 1, 1, 1, 1, 1}, []add{{7, 1}, {3, 1}}, []int{0, 1, 2, 3, 5, 6, 7, 8, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFenwickTree(tt.values...)
			for _, a := range tt.adds {
				f.Add(a.i, a.delta)
				f.checkInvariants(t)
			}
			for i, want := range tt.want {
				if got := f.PrefixSum(i); got != want {
					t.Errorf("PrefixSum(%d) = %d, want %d", i, got, want)
				}
			}
		})
	}
}

func TestFenwickTreePanics(t *testing.T) {
	tests := []struct {
		name string
		op   func(f *FenwickTree[int])
		want string
	}{
		{"Add before the start", func(f *FenwickTree[int]) { f.Add(-1, 1) }, indexOutOfRange},
		{"Add at Len", func(f *FenwickTree[int]) { f.Add(3, 1) }, indexOutOfRange},
		{"PrefixSum before the start", func(f *FenwickTree[int]) { f.PrefixSum(-1) }, indexOutOfRange},
		{"PrefixSum past Len", func(f *FenwickTree[int]) { f.PrefixSum(4) }, indexOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFenwickTree(1, 2, 3)
			mustPanic(t, tt.want, func() { tt.op(f) })
			f.checkInvariants(t)
		})
	}
}

type celsius float64

func TestFenwickTreeNumberTypes(t *testing.T) {
	t.Run("uint8 wraps around", func(t *testing.T) {
		f := NewFenwickTree[uint8](250, 10, 3)
		if got := f.Query(0, 2); got != 4 { // 260 mod 256
			t.Errorf("Query(0, 2) = %d, want 4", got)
		}
		f.Update(0, 1) // the delta 1-250 wraps too
		if got := f.Query(0, 3); got != 14 {
			t.Errorf("Query(0, 3) = %d, want 14", got)
		}
		f.checkInvariants(t)
	})
	t.Run("float64", func(t *testing.T) {
		f := NewFenwickTree(0.5, 0.25, 0.125)
		f.Update(1, 0.75)
		if got := f.Query(0, 3); got != 1.375 {
			t.Errorf("Query(0, 3) = %v, want 1.375", got)
		}
		if s := f.String(); s != "[0.5 0.75 0.125]" {
			t.Errorf("String() = %q, want %q", s, "[0.5 0.75 0.125]")
		}
	})
	t.Run("defined type", func(t *testing.T) {
		f := NewFenwickTree[celsius](20, 21.5, 19)
		f.Add(2, 1)
		if got := f.Query(1, 3); got != 41.5 {
			t.Errorf("Query(1, 3) = %v, want 41.5", got)
		}
	})
	t.Run("infinity", func(t *testing.T) {
		f := NewFenwickTree(1.0, 2.0)
		f.Update(0, math.Inf(1))
		if got := f.Query(1, 1); got != 0 {
			t.Errorf("Query(1, 1) = %v, want 0", got)
		}
		if got := f.Query(0, 2); !math.IsInf(got, 1) {
			t.Errorf("Query(0, 2) = %v, want +Inf", got)
		}
	})
	// Regression: the difference old-new of a non-finite value is itself
	// non-finite, and adding it used to leave NaN in the tree for good.
	nonFinite := []struct {
		name     string
		values   []float64
		i        int
		old, new float64
	}{
		{"infinity replaced", []float64{1, 2, 3, 4, 5}, 0, math.Inf(1), 1},
		{"minus infinity replaced", []float64{1, 2, 3, 4, 5}, 2, math.Inf(-1), 3},
		{"NaN replaced", []float64{1, 2, 3, 4, 5}, 1, math.NaN(), 2},
		{"value set back on the last position", []float64{1, 2, 3, 4, 5}, 4, math.Inf(1), 5},
	}
	for _, tt := range nonFinite {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFenwickTree(tt.values...)
			f.Update(tt.i, tt.old)
			f.Update(tt.i, tt.new)
			f.checkInvariants(t)
			for l := 0; l <= len(tt.values); l++ {
				for r := l; r <= len(tt.values); r++ {
					want := 0.0
					for _, v := range tt.values[l:r] {
						want += v
					}
					if got := f.Query(l, r); got != want {
						t.Fatalf("Query(%d, %d) = %v, want %v", l, r, got, want)
					}
				}
			}
		})
	}
	t.Run("overflowing difference", func(t *testing.T) {
		// MaxFloat64 - (-MaxFloat64) is +Inf, although both values are finite.
		f := NewFenwickTree(1.0, 2, 3, 4)
		f.Update(3, -math.MaxFloat64)
		f.Update(3, math.MaxFloat64)
		f.checkInvariants(t)
		if got := f.Query(0, 4); got != math.MaxFloat64 {
			t.Errorf("Query(0, 4) = %v, want %v", got, math.MaxFloat64)
		}
	})
}

func TestFenwickTreeRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 5, 16, 17, 100} {
		model := make([]int, n)
		f := NewFenwickTree(model...)
		for range 1_000 {
			switch rng.IntN(4) {
			case 0:
				i, v := rng.IntN(n), rng.IntN(2001)-1000
				f.Update(i, v)
				model[i] = v
			case 1:
				i, d := rng.IntN(n), rng.IntN(2001)-1000
				f.Add(i, d)
				model[i] += d
			case 2:
				i := rng.IntN(n + 1)
				if got, want := f.PrefixSum(i), sum(model[:i]); got != want {
					t.Fatalf("n = %d: PrefixSum(%d) = %d, want %d", n, i, got, want)
				}
			case 3:
				l, r := rng.IntN(n+1), rng.IntN(n+1)
				l, r = min(l, r), max(l, r)
				if got, want := f.Query(l, r), sum(model[l:r]); got != want {
					t.Fatalf("n = %d: Query(%d, %d) = %d, want %d", n, l, r, got, want)
				}
			}
			f.checkInvariants(t)
		}
	}
}

// TestFenwickTreeRandomNonFinite mixes whole floats, which sum exactly in any
// order, with infinities and NaN, and checks every node after each step.
func TestFenwickTreeRandomNonFinite(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	special := []float64{math.Inf(1), math.Inf(-1), math.NaN()}
	randValue := func() float64 {
		if rng.IntN(4) == 0 {
			return special[rng.IntN(len(special))]
		}
		return float64(rng.IntN(201) - 100)
	}
	for _, n := range []int{1, 2, 7, 16, 33, 100} {
		model := make([]float64, n)
		for i := range model {
			model[i] = randValue()
		}
		f := NewFenwickTree(model...)
		for range 1_000 {
			i := rng.IntN(n)
			if rng.IntN(3) == 0 {
				d := float64(rng.IntN(21) - 10)
				f.Add(i, d)
				model[i] += d
			} else {
				v := randValue()
				f.Update(i, v)
				model[i] = v
			}
			f.checkInvariants(t)
			p := rng.IntN(n + 1)
			want := 0.0
			for _, v := range model[:p] {
				want += v
			}
			if got := f.PrefixSum(p); got != want && (got == got || want == want) {
				t.Fatalf("n = %d: PrefixSum(%d) = %v, want %v", n, p, got, want)
			}
		}
	}
}

// checkInvariants checks that node i of the tree, counted from 1, holds the
// sum of the lowbit(i) values that end at i.
func (f *FenwickTree[T]) checkInvariants(t *testing.T) {
	t.Helper()
	n := len(f.values)
	if len(f.tree) != n+1 {
		t.Fatalf("len(tree) = %d, want %d", len(f.tree), n+1)
	}
	for i := 1; i <= n; i++ {
		var want T
		for _, v := range f.values[i-i&-i : i] {
			want += v
		}
		if f.tree[i] != want && (f.tree[i] == f.tree[i] || want == want) { // NaN matches NaN
			t.Fatalf("tree[%d] = %v, want %v (values %v)", i, f.tree[i], want, f.values)
		}
	}
}
