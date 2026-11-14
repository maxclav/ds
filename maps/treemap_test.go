package maps

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// checkInvariants checks that the walks agree with the tree's own order:
// the i-th key All yields has rank i, so the keys come strictly
// increasing, Backward yields the same ranks in reverse, and Len counts
// them.
func (m *TreeMap[K, V]) checkInvariants() error {
	n, i := m.Len(), 0
	for k := range m.All() {
		if r := m.Rank(k); r != i {
			return fmt.Errorf("All: key %v at index %d has rank %d", k, i, r)
		}
		i++
	}
	if i != n {
		return fmt.Errorf("All yielded %d keys, Len() = %d", i, n)
	}
	for k := range m.Backward() {
		i--
		if r := m.Rank(k); r != i {
			return fmt.Errorf("Backward: key %v at index %d has rank %d", k, i, r)
		}
	}
	if i != 0 {
		return fmt.Errorf("Backward yielded %d keys, Len() = %d", n-i, n)
	}
	return nil
}

func TestTreeMap(t *testing.T) {
	testMap(t, func() Map[int, string] { return NewTreeMap[int, string]() })
}

func TestTreeMapReverseOrder(t *testing.T) {
	testMap(t, func() Map[int, string] {
		return NewTreeMapFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) })
	})
	m := NewTreeMapFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) })
	for _, k := range []int{2, 3, 1} {
		m.Put(k, strconv.Itoa(k))
	}
	if got, want := m.String(), "map[3:3 2:2 1:1]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// mustEntry fails t unless (k, v, ok) is the entry of key want, or absent
// when want is -1.
func mustEntry(t *testing.T, name string, k int, v string, ok bool, want int) {
	t.Helper()
	if want < 0 {
		if k != 0 || v != "" || ok {
			t.Errorf(`%s = (%d, %q, %v), want (0, "", false)`, name, k, v, ok)
		}
		return
	}
	if k != want || v != strconv.Itoa(want) || !ok {
		t.Errorf(`%s = (%d, %q, %v), want (%d, "%d", true)`, name, k, v, ok, want, want)
	}
}

func TestTreeMapOrderQueries(t *testing.T) {
	m := NewTreeMap[int, string]()
	for k := 10; k <= 100; k += 10 {
		m.Put(k, strconv.Itoa(k))
	}
	tests := []struct {
		key            int
		floor, ceiling int // -1 for none
		rank           int
		selectKey      int // Select(key/10); -1 for none
	}{
		{key: -5, floor: -1, ceiling: 10, rank: 0, selectKey: -1},
		{key: 5, floor: -1, ceiling: 10, rank: 0, selectKey: 10},
		{key: 10, floor: 10, ceiling: 10, rank: 0, selectKey: 20},
		{key: 15, floor: 10, ceiling: 20, rank: 1, selectKey: 20},
		{key: 55, floor: 50, ceiling: 60, rank: 5, selectKey: 60},
		{key: 90, floor: 90, ceiling: 90, rank: 8, selectKey: 100},
		{key: 100, floor: 100, ceiling: 100, rank: 9, selectKey: -1},
		{key: 101, floor: 100, ceiling: -1, rank: 10, selectKey: -1},
	}
	for _, tt := range tests {
		k, v, ok := m.Floor(tt.key)
		mustEntry(t, fmt.Sprintf("Floor(%d)", tt.key), k, v, ok, tt.floor)
		k, v, ok = m.Ceiling(tt.key)
		mustEntry(t, fmt.Sprintf("Ceiling(%d)", tt.key), k, v, ok, tt.ceiling)
		if r := m.Rank(tt.key); r != tt.rank {
			t.Errorf("Rank(%d) = %d, want %d", tt.key, r, tt.rank)
		}
		i := tt.key / 10
		if tt.key < 0 {
			i = -1
		}
		k, v, ok = m.Select(i)
		mustEntry(t, fmt.Sprintf("Select(%d)", i), k, v, ok, tt.selectKey)
	}
	k, v, ok := m.Min()
	mustEntry(t, "Min()", k, v, ok, 10)
	k, v, ok = m.Max()
	mustEntry(t, "Max()", k, v, ok, 100)
	if got, want := keys(m.Backward()), []int{100, 90, 80, 70, 60, 50, 40, 30, 20, 10}; !slices.Equal(got, want) {
		t.Errorf("Backward keys = %v, want %v", got, want)
	}

	empty := NewTreeMap[int, string]()
	for name, f := range map[string]func() (int, string, bool){
		"Min":        empty.Min,
		"Max":        empty.Max,
		"Floor(1)":   func() (int, string, bool) { return empty.Floor(1) },
		"Ceiling(1)": func() (int, string, bool) { return empty.Ceiling(1) },
		"Select(0)":  func() (int, string, bool) { return empty.Select(0) },
	} {
		k, v, ok := f()
		mustEntry(t, name+" on an empty map", k, v, ok, -1)
	}
	if r := empty.Rank(1); r != 0 {
		t.Errorf("Rank(1) on an empty map = %d, want 0", r)
	}
	for k := range empty.Backward() {
		t.Errorf("Backward yielded %d on an empty map", k)
	}
}

func TestTreeMapRandom(t *testing.T) {
	// A differential test against a sorted slice of keys, querying the
	// order methods at a random key after every step.
	rng := rand.New(rand.NewPCG(1, 2))
	m := NewTreeMap[int, string]()
	var sorted []int
	for i := range 3000 {
		k := rng.IntN(200)
		j, present := slices.BinarySearch(sorted, k)
		if rng.IntN(100) < 55 {
			m.Put(k, strconv.Itoa(k))
			if !present {
				sorted = slices.Insert(sorted, j, k)
			}
		} else {
			if got := m.Remove(k); got != present {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", i, k, got, present)
			}
			if present {
				sorted = slices.Delete(sorted, j, j+1)
			}
		}
		q := rng.IntN(210) - 5
		j, present = slices.BinarySearch(sorted, q)
		floor, ceiling, sel := -1, -1, -1
		if present {
			floor, ceiling = q, q
		} else {
			if j > 0 {
				floor = sorted[j-1]
			}
			if j < len(sorted) {
				ceiling = sorted[j]
			}
		}
		if s := q / 2; s >= 0 && s < len(sorted) {
			sel = sorted[s]
		}
		k2, v, ok := m.Floor(q)
		mustEntry(t, fmt.Sprintf("step %d: Floor(%d)", i, q), k2, v, ok, floor)
		k2, v, ok = m.Ceiling(q)
		mustEntry(t, fmt.Sprintf("step %d: Ceiling(%d)", i, q), k2, v, ok, ceiling)
		k2, v, ok = m.Select(q / 2)
		mustEntry(t, fmt.Sprintf("step %d: Select(%d)", i, q/2), k2, v, ok, sel)
		if r := m.Rank(q); r != j {
			t.Fatalf("step %d: Rank(%d) = %d, want %d", i, q, r, j)
		}
		if i%20 == 0 {
			mustValid(t, m)
			if got := keys(m.All()); !slices.Equal(got, sorted) {
				t.Fatalf("step %d: All keys = %v, want %v", i, got, sorted)
			}
		}
	}
	mustValid(t, m)
}
