package rangequery

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

const (
	indexOutOfRange = "rangequery: index out of range"
	invalidRange    = "rangequery: invalid range, need 0 <= l <= r <= Len"
)

// sum is the brute-force answer to a sum query.
func sum(values []int) int {
	s := 0
	for _, v := range values {
		s += v
	}
	return s
}

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	f()
}

// checkAllSums compares every Query(l, r) of rq with the sum of want[l:r].
func checkAllSums(t *testing.T, rq RangeQuery[int], want []int) {
	t.Helper()
	if n := rq.Len(); n != len(want) {
		t.Fatalf("Len() = %d, want %d", n, len(want))
	}
	for l := 0; l <= len(want); l++ {
		for r := l; r <= len(want); r++ {
			if got := rq.Query(l, r); got != sum(want[l:r]) {
				t.Fatalf("Query(%d, %d) = %d, want %d (values %v)", l, r, got, sum(want[l:r]), want)
			}
		}
	}
}

// testRangeQuery checks the RangeQuery contract with sums over int.
// newRangeQuery returns a sum query over values.
func testRangeQuery(t *testing.T, newRangeQuery func(values []int) RangeQuery[int]) {
	t.Helper()

	t.Run("Empty", func(t *testing.T) {
		for _, values := range [][]int{nil, {}} {
			rq := newRangeQuery(values)
			if n := rq.Len(); n != 0 {
				t.Errorf("Len() = %d, want 0", n)
			}
			if got := rq.Query(0, 0); got != 0 {
				t.Errorf("Query(0, 0) = %d, want 0", got)
			}
			if s := rq.String(); s != "[]" {
				t.Errorf("String() = %q, want %q", s, "[]")
			}
			mustPanic(t, indexOutOfRange, func() { rq.Update(0, 1) })
			mustPanic(t, invalidRange, func() { rq.Query(0, 1) })
		}
	})

	t.Run("Query", func(t *testing.T) {
		tests := []struct {
			name   string
			values []int
		}{
			{"one value", []int{7}},
			{"two values", []int{3, 4}},
			{"odd length", []int{5, 1, 4, 2, 3}},
			{"power of two", []int{1, 2, 3, 4, 5, 6, 7, 8}},
			{"one past a power of two", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
			{"negatives", []int{-3, 7, -1, 0, -8, 2}},
			{"zeros", []int{0, 0, 0}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkAllSums(t, newRangeQuery(tt.values), tt.values)
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		type update struct{ i, value int }
		tests := []struct {
			name    string
			values  []int
			updates []update
			want    []int
		}{
			{"single value", []int{1}, []update{{0, 9}}, []int{9}},
			{"first", []int{1, 2, 3}, []update{{0, 10}}, []int{10, 2, 3}},
			{"last", []int{1, 2, 3}, []update{{2, -4}}, []int{1, 2, -4}},
			{"same position twice", []int{1, 2, 3}, []update{{1, 5}, {1, 6}}, []int{1, 6, 3}},
			{"to the same value", []int{4, 4}, []update{{0, 4}}, []int{4, 4}},
			{"every position", []int{1, 2, 3, 4, 5}, []update{{0, 5}, {1, 4}, {2, 3}, {3, 2}, {4, 1}}, []int{5, 4, 3, 2, 1}},
			{"to zero", []int{8, 9, 10, 11, 12, 13, 14}, []update{{3, 0}, {6, 0}}, []int{8, 9, 10, 0, 12, 13, 0}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rq := newRangeQuery(tt.values)
				for _, u := range tt.updates {
					rq.Update(u.i, u.value)
				}
				checkAllSums(t, rq, tt.want)
				if got, want := rq.String(), fmt.Sprint(tt.want); got != want {
					t.Errorf("String() = %q, want %q", got, want)
				}
			})
		}
	})

	t.Run("Panics", func(t *testing.T) {
		tests := []struct {
			name string
			op   func(rq RangeQuery[int])
			want string
		}{
			{"Update before the start", func(rq RangeQuery[int]) { rq.Update(-1, 0) }, indexOutOfRange},
			{"Update at Len", func(rq RangeQuery[int]) { rq.Update(3, 0) }, indexOutOfRange},
			{"Query before the start", func(rq RangeQuery[int]) { rq.Query(-1, 2) }, invalidRange},
			{"Query past Len", func(rq RangeQuery[int]) { rq.Query(0, 4) }, invalidRange},
			{"Query l > r", func(rq RangeQuery[int]) { rq.Query(2, 1) }, invalidRange},
			{"Query empty range past Len", func(rq RangeQuery[int]) { rq.Query(4, 4) }, invalidRange},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rq := newRangeQuery([]int{1, 2, 3})
				mustPanic(t, tt.want, func() { tt.op(rq) })
				checkAllSums(t, rq, []int{1, 2, 3}) // a failed call changes nothing
			})
		}
	})

	t.Run("CopiesValues", func(t *testing.T) {
		values := []int{1, 2, 3}
		rq := newRangeQuery(values)
		values[0] = 100
		rq.Update(1, 20)
		if values[1] != 2 {
			t.Errorf("Update changed the caller's slice: %v", values)
		}
		checkAllSums(t, rq, []int{1, 20, 3})
	})

	t.Run("Random", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		for _, n := range []int{0, 1, 2, 3, 7, 8, 9, 31, 64} {
			model := make([]int, n)
			for i := range model {
				model[i] = rng.IntN(201) - 100
			}
			rq := newRangeQuery(model)
			for range 300 {
				if n > 0 && rng.IntN(2) == 0 {
					i, v := rng.IntN(n), rng.IntN(201)-100
					rq.Update(i, v)
					model[i] = v
					continue
				}
				l, r := rng.IntN(n+1), rng.IntN(n+1)
				l, r = min(l, r), max(l, r)
				if got, want := rq.Query(l, r), sum(model[l:r]); got != want {
					t.Fatalf("n = %d: Query(%d, %d) = %d, want %d", n, l, r, got, want)
				}
			}
			checkAllSums(t, rq, model)
			if got, want := rq.String(), fmt.Sprint(model); got != want {
				t.Fatalf("String() = %q, want %q", got, want)
			}
		}
	})
}

// testConcat checks that a RangeQuery combines values from left to right,
// using string concatenation, which is associative but not commutative.
// newRangeQuery returns a concatenation query over values.
func testConcat(t *testing.T, newRangeQuery func(values []string) RangeQuery[string]) {
	t.Helper()
	check := func(t *testing.T, rq RangeQuery[string], want []string) {
		t.Helper()
		for l := 0; l <= len(want); l++ {
			for r := l; r <= len(want); r++ {
				if got := rq.Query(l, r); got != strings.Join(want[l:r], "") {
					t.Fatalf("Query(%d, %d) = %q, want %q", l, r, got, strings.Join(want[l:r], ""))
				}
			}
		}
	}

	tests := []struct {
		name   string
		values []string
	}{
		{"empty", nil},
		{"one value", []string{"a"}},
		{"odd length", []string{"a", "b", "c", "d", "e"}},
		{"power of two", []string{"a", "b", "c", "d", "e", "f", "g", "h"}},
		{"one past a power of two", []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}},
		{"empty strings", []string{"", "x", "", "y", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rq := newRangeQuery(tt.values)
			check(t, rq, tt.values)
			if len(tt.values) == 0 {
				return
			}
			want := append([]string(nil), tt.values...)
			want[len(want)/2] = "XY"
			rq.Update(len(want)/2, "XY")
			check(t, rq, want)
			if got, want := rq.String(), fmt.Sprint(want); got != want {
				t.Errorf("String() = %q, want %q", got, want)
			}
		})
	}
}
