package multimap

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strings"
	"testing"
)

// checkInvariants checks that no key holds an empty slice, that size counts
// the values under all keys, and that All yields as many keys as the table
// holds.
func (m *HashMultimap[K, V]) checkInvariants() error {
	keys, pairs := 0, 0
	for k, vs := range m.m.All() {
		if len(vs) == 0 {
			return fmt.Errorf("key %v holds no value", k)
		}
		keys++
		pairs += len(vs)
	}
	if keys != m.m.Len() {
		return fmt.Errorf("the table yielded %d keys, its Len() = %d", keys, m.m.Len())
	}
	if pairs != m.size {
		return fmt.Errorf("the keys hold %d values, size = %d", pairs, m.size)
	}
	return nil
}

// constHasher gives every key the same hash: the worst case, where all keys
// share one chain.
type constHasher struct{}

func (constHasher) Hash(*maphash.Hash, int) {}
func (constHasher) Equal(x, y int) bool     { return x == y }

// foldHasher is a maphash.Hasher for strings that ignores letter case.
type foldHasher struct{}

func (foldHasher) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (foldHasher) Equal(x, y string) bool         { return strings.EqualFold(x, y) }

func TestHashMultimap(t *testing.T) {
	testMultimap(t, func() Multimap[int, int] { return NewHashMultimap[int, int]() })
}

func TestHashMultimapCollisions(t *testing.T) {
	testMultimap(t, func() Multimap[int, int] {
		return NewHashMultimapFunc(constHasher{}, equalOf[int])
	})
}

// TestComparableGetDoesNotAllocate guards NewHashMultimap:
// maphash.Comparable hashes ints and strings without allocating.
func TestComparableGetDoesNotAllocate(t *testing.T) {
	ints, strs := NewHashMultimap[int, int](), NewHashMultimap[string, int]()
	ints.Put(1, 1) // Get on an empty multimap returns before hashing
	strs.Put("one", 1)
	get := func() {
		for range ints.Get(1) {
		}
		for range ints.Get(2) {
		}
		for range strs.Get("one") {
		}
		for range strs.Get("two") {
		}
	}
	if n := testing.AllocsPerRun(100, get); n != 0 {
		t.Errorf("Get allocates %v times per run, want 0", n)
	}
}

func TestHashMultimapFunc(t *testing.T) {
	// Case-insensitive keys, and values equal when they have the same
	// length, so Remove takes the first value of that length.
	m := NewHashMultimapFunc(foldHasher{}, func(a, b string) bool { return len(a) == len(b) })
	tests := []struct {
		op         string // "put", "remove" or "removeAll"
		key, value string
		want       bool // the result of Remove
		get        []string
		len        int
	}{
		{op: "put", key: "Fruit", value: "apple", get: []string{"apple"}, len: 1},
		{op: "put", key: "FRUIT", value: "fig", get: []string{"apple", "fig"}, len: 2},
		{op: "put", key: "fruit", value: "kiwi", get: []string{"apple", "fig", "kiwi"}, len: 3},
		{op: "put", key: "veg", value: "leek", get: []string{"leek"}, len: 4},
		{op: "remove", key: "fRuIt", value: "xxxx", want: true, get: []string{"apple", "fig"}, len: 3},
		{op: "remove", key: "fruit", value: "xx", want: false, get: []string{"apple", "fig"}, len: 3},
		{op: "remove", key: "fruit", value: "pearl", want: true, get: []string{"fig"}, len: 2},
		{op: "remove", key: "nut", value: "fig", want: false, get: nil, len: 2},
		{op: "removeAll", key: "VEG", get: nil, len: 1},
		{op: "remove", key: "Fruit", value: "abc", want: true, get: nil, len: 0},
	}
	for _, tt := range tests {
		switch tt.op {
		case "put":
			m.Put(tt.key, tt.value)
		case "remove":
			if got := m.Remove(tt.key, tt.value); got != tt.want {
				t.Fatalf("Remove(%q, %q) = %v, want %v", tt.key, tt.value, got, tt.want)
			}
		case "removeAll":
			m.RemoveAll(tt.key)
		}
		mustValid(t, m)
		if got := slices.Collect(m.Get(strings.ToUpper(tt.key))); !slices.Equal(got, tt.get) {
			t.Fatalf("after %s(%q, %q): Get yielded %q, want %q", tt.op, tt.key, tt.value, got, tt.get)
		}
		if n := m.Len(); n != tt.len {
			t.Fatalf("after %s(%q, %q): Len() = %d, want %d", tt.op, tt.key, tt.value, n, tt.len)
		}
	}

	// The key stored first is the one All and Keys yield.
	m.Put("Color", "red")
	m.Put("COLOR", "blue")
	if got, want := m.String(), "map[Color:red Color:blue]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got := slices.Collect(m.Keys()); !slices.Equal(got, []string{"Color"}) {
		t.Errorf("Keys yielded %q, want [Color]", got)
	}
}

func TestHashMultimapPanics(t *testing.T) {
	tests := []struct {
		name, want string
		f          func()
	}{
		{"nil hasher", "multimap: nil hasher", func() { NewHashMultimapFunc[int](nil, equalOf[int]) }},
		{"nil equal", "multimap: nil equal function", func() { NewHashMultimapFunc[int, int](constHasher{}, nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}

func TestHashMultimapRandom(t *testing.T) {
	// A differential test on top of the one in testMultimap: a hasher that
	// puts every key in one chain, and Keys checked against the model's
	// key set after every step.
	m := NewHashMultimapFunc(constHasher{}, equalOf[int])
	randomOps(t, m, 7, 5000, func(want model) error {
		n := 0
		for k := range m.Keys() {
			if _, ok := want[k]; !ok {
				return fmt.Errorf("Keys yielded %d, absent from the model", k)
			}
			n++
		}
		if n != len(want) {
			return fmt.Errorf("Keys yielded %d keys, want %d", n, len(want))
		}
		return nil
	})
}
