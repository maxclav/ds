package multimap

import (
	"fmt"
	"iter"
	stdmaps "maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// invariantChecker is implemented, in the test files, by every multimap
// type: checkInvariants reports the first broken structural invariant.
type invariantChecker interface{ checkInvariants() error }

// keyer is implemented by every multimap type: Keys is not part of the
// Multimap interface.
type keyer interface{ Keys() iter.Seq[int] }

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

// model is the reference multimap: a Go map from each key to its values in
// insertion order. It never holds an empty slice.
type model map[int][]int

func (w model) put(k, v int) { w[k] = append(w[k], v) }

// remove deletes the first v under k and reports whether there was one.
func (w model) remove(k, v int) bool {
	i := slices.Index(w[k], v)
	if i < 0 {
		return false
	}
	if w[k] = slices.Delete(w[k], i, i+1); len(w[k]) == 0 {
		delete(w, k)
	}
	return true
}

// len counts the key-value pairs.
func (w model) len() int {
	n := 0
	for _, vs := range w {
		n += len(vs)
	}
	return n
}

// sameMultimap returns an error if m and want differ in Len, in the pairs
// All yields, in Get or in Keys. Both implementations document that All
// yields the pairs key by key, so it also checks that a key never comes
// back once All has moved past it.
func sameMultimap(m Multimap[int, int], want model) error {
	if n := m.Len(); n != want.len() {
		return fmt.Errorf("Len() = %d, want %d", n, want.len())
	}
	got, done := model{}, map[int]bool{}
	prev, started := 0, false
	for k, v := range m.All() {
		if started && k != prev {
			done[prev] = true
		}
		if done[k] {
			return fmt.Errorf("All yielded key %d again after other keys", k)
		}
		got.put(k, v)
		prev, started = k, true
	}
	if !stdmaps.EqualFunc(got, want, slices.Equal) {
		return fmt.Errorf("All yielded %v, want %v", got, want)
	}
	for k, vs := range want {
		if g := slices.Collect(m.Get(k)); !slices.Equal(g, vs) {
			return fmt.Errorf("Get(%d) yielded %v, want %v", k, g, vs)
		}
	}
	ks := slices.Sorted(m.(keyer).Keys())
	if wk := slices.Sorted(stdmaps.Keys(want)); !slices.Equal(ks, wk) {
		return fmt.Errorf("Keys yielded %v, want %v", ks, wk)
	}
	return nil
}

// mustEqual fails t if m does not hold exactly want.
func mustEqual(t *testing.T, m Multimap[int, int], want model) {
	t.Helper()
	if err := sameMultimap(m, want); err != nil {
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

// randomOps applies steps random operations to m and to a model, comparing
// every result and checking m's invariants and length after each step and
// its whole content every 100 steps. check, if not nil, runs after every
// step with the updated model, for the implementation's own checks. Keys
// and values are drawn from small ranges so that keys gather several
// values, duplicates included, and Remove often finds what it looks for.
func randomOps(t *testing.T, m Multimap[int, int], seed uint64, steps int, check func(want model) error) {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 2))
	want := model{}
	for i := range steps {
		k, v := rng.IntN(20), rng.IntN(6)
		switch r := rng.IntN(100); {
		case r < 50:
			m.Put(k, v)
			want.put(k, v)
		case r < 75:
			if got, w := m.Remove(k, v), want.remove(k, v); got != w {
				t.Fatalf("step %d: Remove(%d, %d) = %v, want %v", i, k, v, got, w)
			}
		case r < 83:
			m.RemoveAll(k)
			delete(want, k)
		case r < 99:
			if got := slices.Collect(m.Get(k)); !slices.Equal(got, want[k]) {
				t.Fatalf("step %d: Get(%d) yielded %v, want %v", i, k, got, want[k])
			}
		default:
			m.Clear()
			clear(want)
		}
		if err := m.(invariantChecker).checkInvariants(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if n := m.Len(); n != want.len() {
			t.Fatalf("step %d: Len() = %d, want %d", i, n, want.len())
		}
		if check != nil {
			if err := check(want); err != nil {
				t.Fatalf("step %d: %v", i, err)
			}
		}
		if i%100 == 0 {
			if err := sameMultimap(m, want); err != nil {
				t.Fatalf("step %d: %v", i, err)
			}
		}
	}
	if err := sameMultimap(m, want); err != nil {
		t.Fatalf("at the end: %v", err)
	}
}

// testMultimap runs the Multimap contract against the multimaps newMultimap
// returns. Every implementation test calls it.
func testMultimap(t *testing.T, newMultimap func() Multimap[int, int]) {
	t.Run("Empty", func(t *testing.T) {
		m := newMultimap()
		mustValid(t, m)
		if n := m.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		for v := range m.Get(1) {
			t.Errorf("Get(1) yielded %d on an empty multimap", v)
		}
		if m.Remove(1, 1) {
			t.Error("Remove(1, 1) = true on an empty multimap")
		}
		m.RemoveAll(1)
		for k, v := range m.All() {
			t.Errorf("All yielded %d:%d on an empty multimap", k, v)
		}
		for k := range m.(keyer).Keys() {
			t.Errorf("Keys yielded %d on an empty multimap", k)
		}
		if s := m.String(); s != "map[]" {
			t.Errorf("String() = %q, want map[]", s)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, model{})
	})

	t.Run("PutGet", func(t *testing.T) {
		m, want := newMultimap(), model{}
		pairs := [][2]int{{5, 50}, {-3, 30}, {5, 51}, {0, 0}, {5, 50}, {42, 1}, {-3, 30}, {5, 49}}
		for _, p := range pairs {
			m.Put(p[0], p[1])
			want.put(p[0], p[1])
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		if got, w := slices.Collect(m.Get(5)), []int{50, 51, 50, 49}; !slices.Equal(got, w) {
			t.Errorf("Get(5) yielded %v, want %v (insertion order, duplicates kept)", got, w)
		}
		for _, k := range []int{1, 4, 6, -2, 41} {
			for v := range m.Get(k) {
				t.Errorf("Get(%d) yielded %d for an absent key", k, v)
			}
		}
	})

	t.Run("Remove", func(t *testing.T) {
		m, want := newMultimap(), model{}
		for _, p := range [][2]int{{1, 5}, {1, 5}, {1, 6}, {1, 5}, {2, 7}, {3, 8}} {
			m.Put(p[0], p[1])
			want.put(p[0], p[1])
		}
		tests := []struct {
			key, value int
			want       bool
			values     []int // Get(key) afterwards
		}{
			{key: 1, value: 5, want: true, values: []int{5, 6, 5}}, // the first 5 goes
			{key: 1, value: 7, want: false, values: []int{5, 6, 5}},
			{key: 9, value: 5, want: false, values: nil},
			{key: 1, value: 5, want: true, values: []int{6, 5}},
			{key: 1, value: 5, want: true, values: []int{6}},
			{key: 1, value: 5, want: false, values: []int{6}},
			{key: 1, value: 6, want: true, values: nil}, // the last value takes the key
			{key: 1, value: 6, want: false, values: nil},
			{key: 2, value: 7, want: true, values: nil},
		}
		for _, tt := range tests {
			if got := m.Remove(tt.key, tt.value); got != tt.want {
				t.Fatalf("Remove(%d, %d) = %v, want %v", tt.key, tt.value, got, tt.want)
			}
			want.remove(tt.key, tt.value)
			if got := slices.Collect(m.Get(tt.key)); !slices.Equal(got, tt.values) {
				t.Fatalf("after Remove(%d, %d), Get(%d) yielded %v, want %v", tt.key, tt.value, tt.key, got, tt.values)
			}
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		if got := slices.Collect(m.(keyer).Keys()); !slices.Equal(got, []int{3}) {
			t.Errorf("Keys yielded %v, want [3]", got)
		}
	})

	t.Run("RemoveAll", func(t *testing.T) {
		m, want := newMultimap(), model{}
		for k := range 5 {
			for v := range k + 1 {
				m.Put(k, v)
				want.put(k, v)
			}
		}
		for _, k := range []int{3, 0, 9, 3, 4} {
			m.RemoveAll(k)
			delete(want, k)
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		m.Put(3, 33) // a removed key starts afresh
		want.put(3, 33)
		mustValid(t, m)
		mustEqual(t, m, want)
	})

	t.Run("ClearReuse", func(t *testing.T) {
		m := newMultimap()
		for i := range 100 {
			m.Put(i%7, i)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, model{})
		m.Put(1, 10)
		m.Put(1, 11)
		mustValid(t, m)
		mustEqual(t, m, model{1: {10, 11}})
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		m := newMultimap()
		for i := range 50 {
			m.Put(i%10, i)
		}
		n := 0
		for range m.All() {
			if n++; n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("All yielded %d pairs before the break, want 3", n)
		}
		n = 0
		for range m.Get(4) {
			if n++; n == 2 {
				break
			}
		}
		if n != 2 {
			t.Errorf("Get yielded %d values before the break, want 2", n)
		}
		n = 0
		for range m.(keyer).Keys() {
			if n++; n == 4 {
				break
			}
		}
		if n != 4 {
			t.Errorf("Keys yielded %d keys before the break, want 4", n)
		}
	})

	t.Run("GetIsLazy", func(t *testing.T) {
		// Get looks the key up when the loop starts, not when Get is called.
		m := newMultimap()
		values := m.Get(1)
		m.Put(1, 10)
		m.Put(1, 20)
		if got := slices.Collect(values); !slices.Equal(got, []int{10, 20}) {
			t.Errorf("Get(1) yielded %v, want [10 20]", got)
		}
		m.RemoveAll(1)
		for v := range values {
			t.Errorf("Get(1) yielded %d after RemoveAll(1)", v)
		}
	})

	t.Run("String", func(t *testing.T) {
		m := newMultimap()
		m.Put(7, 2)
		m.Put(7, 1)
		m.Put(7, 2)
		if got, want := m.String(), "map[7:2 7:1 7:2]"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})

	t.Run("Random", func(t *testing.T) {
		randomOps(t, newMultimap(), 1, 3000, nil)
	})
}
