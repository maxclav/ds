package multiset

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants checks the counts against the tree and the running
// total, and that the walks follow the tree's own order: the i-th distinct
// value has rank i, All never goes down in rank, Backward never goes up,
// and both yield Len values.
func (m *TreeMultiset[T]) checkInvariants() error {
	if err := checkCounts(m.Distinct(), m.counts.Len(), m.n); err != nil {
		return err
	}
	i := 0
	for v := range m.Distinct() {
		if r := m.counts.Rank(v); r != i {
			return fmt.Errorf("Distinct: value %v at index %d has rank %d", v, i, r)
		}
		i++
	}
	walk := func(name string, seq iter.Seq[T], sign int) error {
		n, prev := 0, -1
		for v := range seq {
			r := m.counts.Rank(v)
			if n > 0 && sign*(r-prev) < 0 {
				return fmt.Errorf("%s: value %v of rank %d after rank %d", name, v, r, prev)
			}
			n, prev = n+1, r
		}
		if n != m.n {
			return fmt.Errorf("%s yielded %d values, Len() = %d", name, n, m.n)
		}
		return nil
	}
	if err := walk("All", m.All(), 1); err != nil {
		return err
	}
	return walk("Backward", m.Backward(), -1)
}

func reverse(a, b int) int { return cmp.Compare(b, a) }

func TestTreeMultiset(t *testing.T) {
	testMultiset(t, func() Multiset[int] { return NewTreeMultiset[int]() })
}

func TestTreeMultisetReverseOrder(t *testing.T) {
	testMultiset(t, func() Multiset[int] { return NewTreeMultisetFunc(reverse) })
	m := NewTreeMultisetFunc(reverse, 2, 3, 1, 3)
	if got, want := m.String(), "[3 3 2 1]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if v, ok := m.Min(); v != 3 || !ok {
		t.Errorf("Min() = (%d, %v), want (3, true) in reverse order", v, ok)
	}
}

func TestNewTreeMultiset(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   string
	}{
		{"none", nil, "[]"},
		{"one", []int{4}, "[4]"},
		{"repeats", []int{4, 4, 4}, "[4 4 4]"},
		{"unsorted", []int{3, 1, 2, 1, 3, 1}, "[1 1 1 2 3 3]"},
		{"negatives", []int{0, -1, 0, -5}, "[-5 -1 0 0]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewTreeMultiset(tt.values...)
			mustValid(t, m)
			if got := m.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
			if n := m.Len(); n != len(tt.values) {
				t.Errorf("Len() = %d, want %d", n, len(tt.values))
			}
		})
	}
}

// mustValue fails t unless (v, ok) is (want, true), or (0, false) when
// want is -1.
func mustValue(t *testing.T, name string, v int, ok bool, want int) {
	t.Helper()
	if want < 0 {
		if v != 0 || ok {
			t.Errorf("%s = (%d, %v), want (0, false)", name, v, ok)
		}
		return
	}
	if v != want || !ok {
		t.Errorf("%s = (%d, %v), want (%d, true)", name, v, ok, want)
	}
}

func TestTreeMultisetOrderQueries(t *testing.T) {
	m := NewTreeMultiset(20, 10, 30, 20, 20, 30)
	tests := []struct {
		value          int
		floor, ceiling int // -1 for none
	}{
		{5, -1, 10},
		{10, 10, 10},
		{15, 10, 20},
		{20, 20, 20},
		{25, 20, 30},
		{30, 30, 30},
		{35, 30, -1},
	}
	for _, tt := range tests {
		v, ok := m.Floor(tt.value)
		mustValue(t, fmt.Sprintf("Floor(%d)", tt.value), v, ok, tt.floor)
		v, ok = m.Ceiling(tt.value)
		mustValue(t, fmt.Sprintf("Ceiling(%d)", tt.value), v, ok, tt.ceiling)
	}
	v, ok := m.Min()
	mustValue(t, "Min()", v, ok, 10)
	v, ok = m.Max()
	mustValue(t, "Max()", v, ok, 30)

	// Removing one of two copies of the maximum keeps it the maximum.
	m.Remove(30)
	v, ok = m.Max()
	mustValue(t, "Max() after one Remove(30)", v, ok, 30)
	m.Remove(30)
	v, ok = m.Max()
	mustValue(t, "Max() after two Remove(30)", v, ok, 20)
	v, ok = m.Ceiling(25)
	mustValue(t, "Ceiling(25) after two Remove(30)", v, ok, -1)
}

func TestTreeMultisetEmptyQueries(t *testing.T) {
	m := NewTreeMultiset[int]()
	v, ok := m.Min()
	mustValue(t, "Min()", v, ok, -1)
	v, ok = m.Max()
	mustValue(t, "Max()", v, ok, -1)
	v, ok = m.Floor(1)
	mustValue(t, "Floor(1)", v, ok, -1)
	v, ok = m.Ceiling(1)
	mustValue(t, "Ceiling(1)", v, ok, -1)
	for v := range m.Backward() {
		t.Errorf("Backward yielded %d on an empty multiset", v)
	}
}

func TestTreeMultisetBackward(t *testing.T) {
	m := NewTreeMultiset(2, 5, 1, 5, 2, 5)
	if got, want := slices.Collect(m.Backward()), []int{5, 5, 5, 2, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("Backward yielded %v, want %v", got, want)
	}
	for _, stop := range []int{1, 2, 4} {
		n := 0
		for range m.Backward() {
			n++
			if n == stop {
				break
			}
		}
		if n != stop {
			t.Errorf("Backward yielded %d values before the break, want %d", n, stop)
		}
	}
}

func TestTreeMultisetDistinct(t *testing.T) {
	m := NewTreeMultiset("b", "a", "c", "a", "b", "a")
	var got []string
	for v, c := range m.Distinct() {
		got = append(got, fmt.Sprintf("%s:%d", v, c))
	}
	if want := []string{"a:3", "b:2", "c:1"}; !slices.Equal(got, want) {
		t.Errorf("Distinct yielded %v, want %v", got, want)
	}
}

func TestTreeMultisetNilCompare(t *testing.T) {
	mustPanic(t, "multiset: nil compare function", func() { NewTreeMultisetFunc[int](nil) })
}

func TestTreeMultisetRandom(t *testing.T) {
	// A differential test against a sorted slice holding every copy.
	r := rand.New(rand.NewPCG(1, 2))
	m, want := NewTreeMultiset[int](), []int(nil)
	for step := range 3000 {
		v := r.IntN(50) - 25
		i, found := slices.BinarySearch(want, v)
		switch p := r.IntN(100); {
		case p < 50:
			m.Add(v)
			want = slices.Insert(want, i, v)
		case p < 85:
			if got := m.Remove(v); got != found {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", step, v, got, found)
			}
			if found {
				want = slices.Delete(want, i, i+1)
			}
		case p < 99:
			// floor is the last copy <= v, ceiling the first copy >= v.
			j, _ := slices.BinarySearch(want, v+1)
			floor, ceiling := -100, -100
			if j > 0 {
				floor = want[j-1]
			}
			if i < len(want) {
				ceiling = want[i]
			}
			if g, ok := m.Floor(v); (ok && g != floor) || ok != (floor != -100) {
				t.Fatalf("step %d: Floor(%d) = (%d, %v), want %d", step, v, g, ok, floor)
			}
			if g, ok := m.Ceiling(v); (ok && g != ceiling) || ok != (ceiling != -100) {
				t.Fatalf("step %d: Ceiling(%d) = (%d, %v), want %d", step, v, g, ok, ceiling)
			}
			if g := m.Count(v); g != countIn(want, v) {
				t.Fatalf("step %d: Count(%d) = %d, want %d", step, v, g, countIn(want, v))
			}
		default:
			m.Clear()
			want = want[:0]
		}
		if err := m.checkInvariants(); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		if got := slices.Collect(m.All()); !slices.Equal(got, want) {
			t.Fatalf("step %d: All yielded %v, want %v", step, got, want)
		}
		lo, okLo := m.Min()
		hi, okHi := m.Max()
		if len(want) == 0 {
			if okLo || okHi {
				t.Fatalf("step %d: Min() or Max() found a value in an empty multiset", step)
			}
		} else if lo != want[0] || hi != want[len(want)-1] || !okLo || !okHi {
			t.Fatalf("step %d: Min(), Max() = %d, %d, want %d, %d", step, lo, hi, want[0], want[len(want)-1])
		}
	}
}

// countIn returns how many copies of v the sorted slice s holds.
func countIn(s []int, v int) int {
	i, _ := slices.BinarySearch(s, v)
	j, _ := slices.BinarySearch(s, v+1)
	return j - i
}

func TestMedianSlidingWindow(t *testing.T) {
	// The example's two-multiset solution against sorting every window,
	// on small values so the windows hold many duplicates.
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		nums := make([]int, 1+r.IntN(25))
		for i := range nums {
			nums[i] = r.IntN(7) - 3
		}
		k := 1 + r.IntN(len(nums))
		var want []float64
		for i := 0; i+k <= len(nums); i++ {
			w := slices.Sorted(slices.Values(nums[i : i+k]))
			want = append(want, (float64(w[(k-1)/2])+float64(w[k/2]))/2)
		}
		if got := medianSlidingWindow(nums, k); !slices.Equal(got, want) {
			t.Fatalf("medianSlidingWindow(%v, %d) = %v, want %v", nums, k, got, want)
		}
	}
}
