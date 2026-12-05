package maps

import (
	"fmt"
	"hash/maphash"
	"iter"
	stdmaps "maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// invariantChecker is implemented, in the test files, by every map type:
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

// sameMap returns an error if m and want differ in length, in lookups, or
// in the pairs All yields.
func sameMap[K, V comparable](m Map[K, V], want map[K]V) error {
	if n := m.Len(); n != len(want) {
		return fmt.Errorf("Len() = %d, want %d", n, len(want))
	}
	got := make(map[K]V)
	for k, v := range m.All() {
		if _, dup := got[k]; dup {
			return fmt.Errorf("All yielded key %v twice", k)
		}
		got[k] = v
	}
	if !stdmaps.Equal(got, want) {
		return fmt.Errorf("All yielded %v, want %v", got, want)
	}
	for k, v := range want {
		if g, ok := m.Get(k); g != v || !ok {
			return fmt.Errorf("Get(%v) = (%v, %v), want (%v, true)", k, g, ok, v)
		}
		if !m.Contains(k) {
			return fmt.Errorf("Contains(%v) = false, want true", k)
		}
	}
	return nil
}

// mustEqual fails t if m does not hold exactly want.
func mustEqual[K, V comparable](t *testing.T, m Map[K, V], want map[K]V) {
	t.Helper()
	if err := sameMap(m, want); err != nil {
		t.Fatal(err)
	}
}

// keys returns the keys seq yields, in order.
func keys[K, V any](seq iter.Seq2[K, V]) []K {
	var ks []K
	for k := range seq {
		ks = append(ks, k)
	}
	return ks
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

// testMap runs the Map contract against the maps newMap returns. Every
// implementation test calls it.
func testMap(t *testing.T, newMap func() Map[int, string]) {
	t.Run("Empty", func(t *testing.T) {
		m := newMap()
		mustValid(t, m)
		if n := m.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if v, ok := m.Get(1); v != "" || ok {
			t.Errorf(`Get(1) = (%q, %v), want ("", false)`, v, ok)
		}
		if m.Contains(1) {
			t.Error("Contains(1) = true on an empty map")
		}
		if m.Remove(1) {
			t.Error("Remove(1) = true on an empty map")
		}
		for k := range m.All() {
			t.Errorf("All yielded %d on an empty map", k)
		}
		if s := m.String(); s != "map[]" {
			t.Errorf("String() = %q, want map[]", s)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]string{})
	})

	t.Run("PutGet", func(t *testing.T) {
		m, want := newMap(), map[int]string{}
		for _, k := range []int{5, -3, 0, 42, 7, 1_000_000, -1} {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		for _, k := range []int{1, 6, -2, 999_999} {
			if v, ok := m.Get(k); v != "" || ok {
				t.Errorf(`Get(%d) = (%q, %v), want ("", false)`, k, v, ok)
			}
			if m.Contains(k) {
				t.Errorf("Contains(%d) = true for an absent key", k)
			}
		}
	})

	t.Run("Replace", func(t *testing.T) {
		m := newMap()
		for i := range 20 {
			m.Put(i%5, "v"+strconv.Itoa(i))
			mustValid(t, m)
		}
		mustEqual(t, m, map[int]string{0: "v15", 1: "v16", 2: "v17", 3: "v18", 4: "v19"})
	})

	t.Run("Remove", func(t *testing.T) {
		m, want := newMap(), map[int]string{}
		for k := range 20 {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
		}
		for _, k := range []int{0, 19, 10, 99, 5, -1, 6, 4} {
			_, present := want[k]
			if got := m.Remove(k); got != present {
				t.Fatalf("Remove(%d) = %v, want %v", k, got, present)
			}
			if m.Remove(k) {
				t.Fatalf("Remove(%d) = true twice", k)
			}
			delete(want, k)
			mustValid(t, m)
			mustEqual(t, m, want)
		}
	})

	t.Run("Many", func(t *testing.T) {
		// Enough keys to make the hash maps grow several times and the
		// trees and tries several levels deep.
		m, want := newMap(), map[int]string{}
		perm := rand.New(rand.NewPCG(1, 2)).Perm(1000)
		for _, k := range perm {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
		}
		mustValid(t, m)
		mustEqual(t, m, want)
		for i, k := range slices.Backward(perm) {
			if !m.Remove(k) {
				t.Fatalf("Remove(%d) = false", k)
			}
			delete(want, k)
			if i%100 == 0 {
				mustValid(t, m)
				mustEqual(t, m, want)
			}
		}
		mustValid(t, m)
		mustEqual(t, m, want)
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		m := newMap()
		for k := range 50 {
			m.Put(k, strconv.Itoa(k))
		}
		n := 0
		for range m.All() {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("All yielded %d pairs before the break, want 3", n)
		}
	})

	t.Run("String", func(t *testing.T) {
		m := newMap()
		m.Put(1, "a")
		if s := m.String(); s != "map[1:a]" {
			t.Errorf("String() = %q, want map[1:a]", s)
		}
		m.Put(2, "b")
		if s := m.String(); s != "map[1:a 2:b]" && s != "map[2:b 1:a]" {
			t.Errorf("String() = %q, want map[1:a 2:b] in any order", s)
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		m := newMap()
		for k := range 100 {
			m.Put(k, strconv.Itoa(k))
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]string{})
		if m.Contains(5) {
			t.Error("Contains(5) = true after Clear")
		}
		for _, k := range []int{3, 1, 2} {
			m.Put(k, strconv.Itoa(k))
		}
		mustValid(t, m)
		mustEqual(t, m, map[int]string{1: "1", 2: "2", 3: "3"})
	})

	t.Run("Random", func(t *testing.T) {
		// A differential test against a Go map.
		rng := rand.New(rand.NewPCG(1, 2))
		m, want := newMap(), map[int]string{}
		for i := range 4000 {
			k := rng.IntN(150)
			w, present := want[k]
			switch op := rng.IntN(100); {
			case op < 50:
				m.Put(k, strconv.Itoa(i))
				want[k] = strconv.Itoa(i)
			case op < 80:
				if got := m.Remove(k); got != present {
					t.Fatalf("step %d: Remove(%d) = %v, want %v", i, k, got, present)
				}
				delete(want, k)
			case op < 99:
				if v, ok := m.Get(k); v != w || ok != present {
					t.Fatalf("step %d: Get(%d) = (%q, %v), want (%q, %v)", i, k, v, ok, w, present)
				}
				if got := m.Contains(k); got != present {
					t.Fatalf("step %d: Contains(%d) = %v, want %v", i, k, got, present)
				}
			default:
				m.Clear()
				clear(want)
			}
			mustValid(t, m)
			if n := m.Len(); n != len(want) {
				t.Fatalf("step %d: Len() = %d, want %d", i, n, len(want))
			}
			if i%200 == 0 {
				mustEqual(t, m, want)
			}
		}
		mustEqual(t, m, want)
	})
}

// constHasher gives every key the same hash: the worst case, where all
// keys collide.
type constHasher[K comparable] struct{}

func (constHasher[K]) Hash(*maphash.Hash, K) {}
func (constHasher[K]) Equal(x, y K) bool     { return x == y }

func TestCollisions(t *testing.T) {
	for _, tt := range []struct {
		name string
		new  func() Map[int, string]
	}{
		{"HashMap", func() Map[int, string] { return NewHashMapFunc[int, string](constHasher[int]{}) }},
		{"LinkedHashMap", func() Map[int, string] { return NewLinkedHashMapFunc[int, string](constHasher[int]{}) }},
		{"HAMT", func() Map[int, string] { return NewHAMTFunc[int, string](constHasher[int]{}) }},
	} {
		t.Run(tt.name, func(t *testing.T) { testMap(t, tt.new) })
	}
}

func TestCaseInsensitiveHasher(t *testing.T) {
	for _, tt := range []struct {
		name string
		new  func() Map[string, int]
	}{
		{"HashMap", func() Map[string, int] { return NewHashMapFunc[string, int](caseInsensitive{}) }},
		{"LinkedHashMap", func() Map[string, int] { return NewLinkedHashMapFunc[string, int](caseInsensitive{}) }},
		{"HAMT", func() Map[string, int] { return NewHAMTFunc[string, int](caseInsensitive{}) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.new()
			m.Put("Go", 1)
			m.Put("rust", 2)
			m.Put("GO", 3) // the same key as "Go"
			mustValid(t, m)
			for _, k := range []string{"go", "Go", "GO", "gO"} {
				if v, ok := m.Get(k); v != 3 || !ok {
					t.Errorf("Get(%q) = (%d, %v), want (3, true)", k, v, ok)
				}
			}
			if !m.Contains("RUST") {
				t.Error(`Contains("RUST") = false, want true`)
			}
			// The key stored first keeps its spelling.
			if got := slices.Sorted(slices.Values(keys(m.All()))); !slices.Equal(got, []string{"Go", "rust"}) {
				t.Errorf("keys = %q, want [Go rust]", got)
			}
			if !m.Remove("gO") {
				t.Error(`Remove("gO") = false, want true`)
			}
			if m.Remove("go") {
				t.Error(`Remove("go") = true twice`)
			}
			mustValid(t, m)
			mustEqual(t, m, map[string]int{"rust": 2})
		})
	}
}

// mustNotAllocate fails t if Get allocates on m, for a hit or a miss.
func mustNotAllocate[K comparable](t *testing.T, m Map[K, int], hit, miss K) {
	t.Helper()
	m.Put(hit, 1) // Get on an empty map returns before hashing
	if n := testing.AllocsPerRun(100, func() { m.Get(hit); m.Get(miss) }); n != 0 {
		t.Errorf("%T: Get allocates %v times per run, want 0", m, n)
	}
}

// TestComparableGetDoesNotAllocate guards the comparable constructors:
// maphash.Comparable hashes ints and strings without allocating.
func TestComparableGetDoesNotAllocate(t *testing.T) {
	for _, tt := range []struct {
		name string
		ints Map[int, int]
		strs Map[string, int]
	}{
		{"HashMap", NewHashMap[int, int](), NewHashMap[string, int]()},
		{"LinkedHashMap", NewLinkedHashMap[int, int](), NewLinkedHashMap[string, int]()},
		{"HAMT", NewHAMT[int, int](), NewHAMT[string, int]()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mustNotAllocate(t, tt.ints, 1, 2)
			mustNotAllocate(t, tt.strs, "one", "two")
		})
	}
}

func TestHAMTCloneIndependence(t *testing.T) {
	// Random changes to a growing family of clones: each version must see
	// its own changes and nothing else.
	type version struct {
		m    *HAMT[int, string]
		want map[int]string
	}
	rng := rand.New(rand.NewPCG(1, 2))
	versions := []version{{NewHAMT[int, string](), map[int]string{}}}
	for i := range 4000 {
		v := versions[rng.IntN(len(versions))]
		k := rng.IntN(100)
		switch op := rng.IntN(40); {
		case op == 0 && len(versions) < 20:
			versions = append(versions, version{v.m.Clone(), stdmaps.Clone(v.want)})
		case op < 25:
			v.m.Put(k, strconv.Itoa(i))
			v.want[k] = strconv.Itoa(i)
		default:
			_, present := v.want[k]
			if got := v.m.Remove(k); got != present {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", i, k, got, present)
			}
			delete(v.want, k)
		}
		if i%100 == 0 {
			for j, v := range versions {
				if err := sameMap(v.m, v.want); err != nil {
					t.Fatalf("step %d, version %d: %v", i, j, err)
				}
			}
		}
	}
	for j, v := range versions {
		mustValid(t, v.m)
		if err := sameMap(v.m, v.want); err != nil {
			t.Fatalf("version %d: %v", j, err)
		}
	}
	if len(versions) < 10 {
		t.Errorf("only %d versions, the test needs more clones", len(versions))
	}
}

func TestConstructorPanics(t *testing.T) {
	tests := []struct {
		name string
		want string
		f    func()
	}{
		{"NewHashMapFunc", "maps: nil hasher", func() { NewHashMapFunc[int, int](nil) }},
		{"NewLinkedHashMapFunc", "maps: nil hasher", func() { NewLinkedHashMapFunc[int, int](nil) }},
		{"NewHAMTFunc", "maps: nil hasher", func() { NewHAMTFunc[int, int](nil) }},
		{"NewTreeMapFunc", "maps: nil compare function", func() { NewTreeMapFunc[int, int](nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}
