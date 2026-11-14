package multiset

import (
	"fmt"
	"iter"
	stdmaps "maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/maxclav/ds/container"
)

// invariantChecker is implemented, in the test files, by both multisets:
// checkInvariants reports the first broken structural invariant.
type invariantChecker interface{ checkInvariants() error }

// mustValid fails t if m breaks one of its structural invariants.
func mustValid(t *testing.T, m any) {
	t.Helper()
	c, ok := m.(invariantChecker)
	if !ok {
		t.Fatalf("%T has no checkInvariants method", m)
	}
	if err := c.checkInvariants(); err != nil {
		t.Fatalf("%T: %v", m, err)
	}
}

// distincter is the Distinct method both multisets add to Multiset.
type distincter[T any] interface{ Distinct() iter.Seq2[T, int] }

// checkCounts checks the invariants both multisets keep on top of the map
// they wrap: Distinct yields the map's d entries, every count is at least
// 1, and the counts add up to n, the running total Len returns.
func checkCounts[T any](distinct iter.Seq2[T, int], d, n int) error {
	pairs, sum := 0, 0
	for v, c := range distinct {
		if c < 1 {
			return fmt.Errorf("value %v has count %d", v, c)
		}
		pairs++
		sum += c
	}
	if pairs != d {
		return fmt.Errorf("Distinct yielded %d values, the map holds %d", pairs, d)
	}
	if sum != n {
		return fmt.Errorf("counts add up to %d, Len() = %d", sum, n)
	}
	return nil
}

// total returns the number of values in the model want.
func total(want map[int]int) int {
	n := 0
	for _, c := range want {
		n += c
	}
	return n
}

// sameMultiset returns an error if m differs from want, a map from each
// present value to its count, in Len, Count, All or Distinct.
func sameMultiset(m Multiset[int], want map[int]int) error {
	if n := m.Len(); n != total(want) {
		return fmt.Errorf("Len() = %d, want %d", n, total(want))
	}
	got := make(map[int]int)
	for v := range m.All() {
		got[v]++
	}
	if !stdmaps.Equal(got, want) {
		return fmt.Errorf("All yielded %v, want %v", got, want)
	}
	d, ok := m.(distincter[int])
	if !ok {
		return fmt.Errorf("%T has no Distinct method", m)
	}
	got = make(map[int]int)
	for v, c := range d.Distinct() {
		if _, dup := got[v]; dup {
			return fmt.Errorf("Distinct yielded %d twice", v)
		}
		got[v] = c
	}
	if !stdmaps.Equal(got, want) {
		return fmt.Errorf("Distinct yielded %v, want %v", got, want)
	}
	for v, c := range want {
		if g := m.Count(v); g != c {
			return fmt.Errorf("Count(%d) = %d, want %d", v, g, c)
		}
	}
	return nil
}

// mustEqual fails t if m does not hold exactly want.
func mustEqual(t *testing.T, m Multiset[int], want map[int]int) {
	t.Helper()
	if err := sameMultiset(m, want); err != nil {
		t.Fatal(err)
	}
}

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != want {
			t.Errorf("panic = %v, want %q", r, want)
		}
	}()
	f()
}

// testMultiset runs the Multiset contract against the multisets newMultiset
// returns. Every implementation test calls it.
func testMultiset(t *testing.T, newMultiset func() Multiset[int]) {
	t.Run("Empty", func(t *testing.T) {
		m := newMultiset()
		mustValid(t, m)
		if n := m.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if c := m.Count(1); c != 0 {
			t.Errorf("Count(1) = %d, want 0", c)
		}
		if m.Remove(1) {
			t.Error("Remove(1) = true on an empty multiset")
		}
		for v := range m.All() {
			t.Errorf("All yielded %d on an empty multiset", v)
		}
		if s := m.String(); s != "[]" {
			t.Errorf("String() = %q, want []", s)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]int{})
	})

	t.Run("Add", func(t *testing.T) {
		m, want := newMultiset(), map[int]int{}
		for _, v := range []int{3, 1, 3, -2, 3, 1, 0, 1_000_000, 0} {
			m.Add(v)
			want[v]++
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		for _, v := range []int{2, -1, 999_999} {
			if c := m.Count(v); c != 0 {
				t.Errorf("Count(%d) = %d for an absent value", v, c)
			}
		}
	})

	t.Run("Remove", func(t *testing.T) {
		m, want := newMultiset(), map[int]int{}
		for i := range 30 {
			m.Add(i % 7)
			want[i%7]++
		}
		for _, v := range []int{0, 6, 6, 6, 6, 6, 9, 3, -1, 0, 0, 0, 0} {
			_, present := want[v]
			if got := m.Remove(v); got != present {
				t.Fatalf("Remove(%d) = %v, want %v", v, got, present)
			}
			if want[v]--; want[v] <= 0 {
				delete(want, v)
			}
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		if c := m.Count(6); c != 0 {
			t.Errorf("Count(6) = %d after removing every copy", c)
		}
	})

	t.Run("All", func(t *testing.T) {
		m := newMultiset()
		in := []int{5, 2, 5, 9, 2, 5, -4}
		for _, v := range in {
			m.Add(v)
		}
		got := slices.Sorted(m.All())
		if want := slices.Sorted(slices.Values(in)); !slices.Equal(got, want) {
			t.Errorf("All yielded %v, want %v in some order", got, want)
		}
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		m := newMultiset()
		for i := range 20 {
			m.Add(i % 4) // five copies each of 0 to 3
		}
		// A break inside the copies of the first value, then one after it.
		for _, stop := range []int{1, 3, 7, 20} {
			n := 0
			for range m.All() {
				n++
				if n == stop {
					break
				}
			}
			if n != stop {
				t.Errorf("All yielded %d values before the break, want %d", n, stop)
			}
		}
		n := 0
		for range m.(distincter[int]).Distinct() {
			n++
			if n == 2 {
				break
			}
		}
		if n != 2 {
			t.Errorf("Distinct yielded %d pairs before the break, want 2", n)
		}
	})

	t.Run("AllIsLazy", func(t *testing.T) {
		// An iterator taken before a change sees the multiset as it is
		// when the loop runs, not when All was called.
		m := newMultiset()
		all, distinct := m.All(), m.(distincter[int]).Distinct()
		m.Add(2)
		m.Add(2)
		m.Add(8)
		if got := slices.Sorted(all); !slices.Equal(got, []int{2, 2, 8}) {
			t.Errorf("All taken before the Adds yielded %v, want [2 2 8]", got)
		}
		m.Remove(2)
		got := make(map[int]int)
		for v, c := range distinct {
			got[v] = c
		}
		if want := map[int]int{2: 1, 8: 1}; !stdmaps.Equal(got, want) {
			t.Errorf("Distinct taken before the changes yielded %v, want %v", got, want)
		}
		m.Clear()
		for v := range all {
			t.Errorf("All yielded %d after Clear", v)
		}
	})

	t.Run("String", func(t *testing.T) {
		m := newMultiset()
		for range 3 {
			m.Add(7)
		}
		if got := m.String(); got != "[7 7 7]" {
			t.Errorf("String() = %q, want [7 7 7]", got)
		}
		m.Add(-1)
		m.Add(12)
		s := m.String()
		if want := container.String(m.All()); s != want {
			t.Errorf("String() = %q, want All formatted as %q", s, want)
		}
		var got []int
		for f := range strings.FieldsSeq(strings.Trim(s, "[]")) {
			v, err := strconv.Atoi(f)
			if err != nil {
				t.Fatalf("String() = %q: %v", s, err)
			}
			got = append(got, v)
		}
		slices.Sort(got)
		if want := []int{-1, 7, 7, 7, 12}; !slices.Equal(got, want) {
			t.Errorf("String() = %q, want the values %v", s, want)
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		m := newMultiset()
		for i := range 100 {
			m.Add(i % 10)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]int{})
		m.Add(4)
		m.Add(4)
		m.Add(2)
		mustValid(t, m)
		mustEqual(t, m, map[int]int{4: 2, 2: 1})
	})

	t.Run("Random", func(t *testing.T) {
		// A differential test against a Go map of counts. Few distinct
		// values, so most of them have several copies.
		r := rand.New(rand.NewPCG(1, 2))
		m, want := newMultiset(), map[int]int{}
		for step := range 5000 {
			v := r.IntN(40) - 20
			switch p := r.IntN(100); {
			case p < 50:
				m.Add(v)
				want[v]++
			case p < 85:
				if got := m.Remove(v); got != (want[v] > 0) {
					t.Fatalf("step %d: Remove(%d) = %v, want %v", step, v, got, !got)
				}
				if want[v]--; want[v] <= 0 {
					delete(want, v)
				}
			case p < 99:
				if got := m.Count(v); got != want[v] {
					t.Fatalf("step %d: Count(%d) = %d, want %d", step, v, got, want[v])
				}
			default:
				m.Clear()
				clear(want)
			}
			if n := m.Len(); n != total(want) {
				t.Fatalf("step %d: Len() = %d, want %d", step, n, total(want))
			}
			if step%50 == 0 {
				mustValid(t, m)
				if err := sameMultiset(m, want); err != nil {
					t.Fatalf("step %d: %v", step, err)
				}
			}
		}
		mustValid(t, m)
		mustEqual(t, m, want)
	})
}
