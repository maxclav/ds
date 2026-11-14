package set

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants checks that the walks agree with the tree's own order:
// the i-th value All yields has rank i and is Select(i), so the values come
// strictly increasing, Backward yields the same ranks in reverse, and Len
// counts them.
func (s *TreeSet[T]) checkInvariants() error {
	if err := checkWalk(s); err != nil {
		return err
	}
	i := 0
	for v := range s.All() {
		if r := s.Rank(v); r != i {
			return fmt.Errorf("All: value %v at index %d has rank %d", v, i, r)
		}
		if w, ok := s.Select(i); !ok || s.Rank(w) != i {
			return fmt.Errorf("Select(%d) = (%v, %v), want the value of rank %d", i, w, ok, i)
		}
		i++
	}
	for v := range s.Backward() {
		i--
		if r := s.Rank(v); r != i {
			return fmt.Errorf("Backward: value %v at index %d has rank %d", v, i, r)
		}
	}
	if i != 0 {
		return fmt.Errorf("Backward yielded %d values, Len() = %d", s.Len()-i, s.Len())
	}
	return nil
}

func TestTreeSet(t *testing.T) {
	testSet(t, func() Set[int] { return NewTreeSet[int]() })
}

func reverse(a, b int) int { return cmp.Compare(b, a) }

func TestTreeSetReverseOrder(t *testing.T) {
	testSet(t, func() Set[int] { return NewTreeSetFunc(reverse) })
	s := NewTreeSetFunc(reverse, 2, 3, 1)
	if got, want := s.String(), "[3 2 1]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if v, ok := s.Min(); v != 3 || !ok {
		t.Errorf("Min() = (%d, %v), want (3, true): the smallest in the set's order", v, ok)
	}
}

// mustValue fails t unless (v, ok) is want, or (0, false) when want is -1.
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

func TestTreeSetOrderQueries(t *testing.T) {
	s := NewTreeSet[int]()
	for v := 100; v >= 10; v -= 10 {
		s.Add(v)
	}
	mustValid(t, s)
	tests := []struct {
		value          int
		floor, ceiling int // -1 for none
		rank           int
		selected       int // Select(value/10); -1 for none
	}{
		{value: -5, floor: -1, ceiling: 10, rank: 0, selected: -1},
		{value: 5, floor: -1, ceiling: 10, rank: 0, selected: 10},
		{value: 10, floor: 10, ceiling: 10, rank: 0, selected: 20},
		{value: 15, floor: 10, ceiling: 20, rank: 1, selected: 20},
		{value: 55, floor: 50, ceiling: 60, rank: 5, selected: 60},
		{value: 90, floor: 90, ceiling: 90, rank: 8, selected: 100},
		{value: 100, floor: 100, ceiling: 100, rank: 9, selected: -1},
		{value: 101, floor: 100, ceiling: -1, rank: 10, selected: -1},
	}
	for _, tt := range tests {
		v, ok := s.Floor(tt.value)
		mustValue(t, fmt.Sprintf("Floor(%d)", tt.value), v, ok, tt.floor)
		v, ok = s.Ceiling(tt.value)
		mustValue(t, fmt.Sprintf("Ceiling(%d)", tt.value), v, ok, tt.ceiling)
		if r := s.Rank(tt.value); r != tt.rank {
			t.Errorf("Rank(%d) = %d, want %d", tt.value, r, tt.rank)
		}
		i := tt.value / 10
		if tt.value < 0 {
			i = -1
		}
		v, ok = s.Select(i)
		mustValue(t, fmt.Sprintf("Select(%d)", i), v, ok, tt.selected)
	}
	v, ok := s.Min()
	mustValue(t, "Min()", v, ok, 10)
	v, ok = s.Max()
	mustValue(t, "Max()", v, ok, 100)
	if got, want := slices.Collect(s.All()), []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}; !slices.Equal(got, want) {
		t.Errorf("All = %v, want %v", got, want)
	}
	if got, want := slices.Collect(s.Backward()), []int{100, 90, 80, 70, 60, 50, 40, 30, 20, 10}; !slices.Equal(got, want) {
		t.Errorf("Backward = %v, want %v", got, want)
	}
	var newest []int
	for v := range s.Backward() {
		if newest = append(newest, v); len(newest) == 2 {
			break
		}
	}
	if !slices.Equal(newest, []int{100, 90}) {
		t.Errorf("Backward with a break after 2 = %v, want [100 90]", newest)
	}

	empty := NewTreeSet[int]()
	for name, f := range map[string]func() (int, bool){
		"Min":        empty.Min,
		"Max":        empty.Max,
		"Floor(1)":   func() (int, bool) { return empty.Floor(1) },
		"Ceiling(1)": func() (int, bool) { return empty.Ceiling(1) },
		"Select(0)":  func() (int, bool) { return empty.Select(0) },
	} {
		v, ok := f()
		mustValue(t, name+" on an empty set", v, ok, -1)
	}
	if r := empty.Rank(1); r != 0 {
		t.Errorf("Rank(1) on an empty set = %d, want 0", r)
	}
	for v := range empty.Backward() {
		t.Errorf("Backward yielded %d on an empty set", v)
	}
}

func TestTreeSetStrings(t *testing.T) {
	s := NewTreeSet("pear", "apple", "fig", "apple")
	if got, want := s.String(), "[apple fig pear]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if v, ok := s.Ceiling("b"); v != "fig" || !ok {
		t.Errorf(`Ceiling("b") = (%q, %v), want ("fig", true)`, v, ok)
	}
}

// sortedChecker returns a replay check that queries the order methods at
// the op's value against the sorted model after every op. On opExtra it
// also compares the whole of All and Backward.
func sortedChecker(s *TreeSet[int]) func(o op, want map[int]bool) error {
	return func(o op, want map[int]bool) error {
		sorted := slices.Sorted(maps.Keys(want))
		x := o.value
		j, present := slices.BinarySearch(sorted, x)
		if r := s.Rank(x); r != j {
			return fmt.Errorf("Rank(%d) = %d, want %d", x, r, j)
		}
		// expect(name, i) checks a query's result against sorted[i], or
		// against (0, false) when i is outside sorted.
		expect := func(name string, i int) func(v int, ok bool) error {
			return func(v int, ok bool) error {
				if i < 0 || i >= len(sorted) {
					if v != 0 || ok {
						return fmt.Errorf("%s = (%d, %v), want (0, false)", name, v, ok)
					}
				} else if v != sorted[i] || !ok {
					return fmt.Errorf("%s = (%d, %v), want (%d, true)", name, v, ok, sorted[i])
				}
				return nil
			}
		}
		floor := j - 1
		if present {
			floor = j
		}
		i := x % (len(sorted) + 2) // sometimes out of range, negative for negative x
		err := errors.Join(
			expect(fmt.Sprintf("Floor(%d)", x), floor)(s.Floor(x)),
			expect(fmt.Sprintf("Ceiling(%d)", x), j)(s.Ceiling(x)),
			expect(fmt.Sprintf("Select(%d)", i), i)(s.Select(i)),
			expect("Min()", 0)(s.Min()),
			expect("Max()", len(sorted)-1)(s.Max()),
		)
		if err != nil || o.kind != opExtra {
			return err
		}
		if got := slices.Collect(s.All()); !slices.Equal(got, sorted) {
			return fmt.Errorf("All = %v, want %v", got, sorted)
		}
		slices.Reverse(sorted)
		if got := slices.Collect(s.Backward()); !slices.Equal(got, sorted) {
			return fmt.Errorf("Backward = %v, want %v", got, sorted)
		}
		return nil
	}
}

func TestTreeSetRandom(t *testing.T) {
	// A differential test against a Go map, with the order queries checked
	// against a sorted slice after every step.
	rng := rand.New(rand.NewPCG(1, 2))
	s := NewTreeSet[int]()
	replay(t, randomOps(rng, 3000, -20, 180), []Set[int]{s}, sortedChecker(s))
}
