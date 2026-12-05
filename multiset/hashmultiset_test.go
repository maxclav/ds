package multiset

import (
	"hash/maphash"
	stdmaps "maps"
	"math/rand/v2"
	"strings"
	"testing"
)

// checkInvariants checks the counts against the table and the running
// total.
func (m *HashMultiset[T]) checkInvariants() error {
	return checkCounts(m.Distinct(), m.counts.Len(), m.n)
}

// modHasher hashes an int by its remainder mod 4, so every value collides
// with a quarter of the others and the table's chains get long.
type modHasher struct{}

func (modHasher) Hash(h *maphash.Hash, v int) { maphash.WriteComparable(h, v%4) }
func (modHasher) Equal(x, y int) bool         { return x == y }

// foldHasher hashes and compares strings ignoring letter case.
type foldHasher struct{}

func (foldHasher) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (foldHasher) Equal(x, y string) bool         { return strings.EqualFold(x, y) }

func TestHashMultiset(t *testing.T) {
	testMultiset(t, func() Multiset[int] { return NewHashMultiset[int]() })
}

func TestHashMultisetCollisions(t *testing.T) {
	testMultiset(t, func() Multiset[int] { return NewHashMultisetFunc[int](modHasher{}) })
}

// TestComparableCountDoesNotAllocate guards NewHashMultiset:
// maphash.Comparable hashes ints and strings without allocating.
func TestComparableCountDoesNotAllocate(t *testing.T) {
	ints := NewHashMultiset(1) // Count on an empty multiset returns before hashing
	strs := NewHashMultiset("one")
	count := func() { ints.Count(1); ints.Count(2); strs.Count("one"); strs.Count("two") }
	if n := testing.AllocsPerRun(100, count); n != 0 {
		t.Errorf("Count allocates %v times per run, want 0", n)
	}
}

func TestNewHashMultiset(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   map[int]int
	}{
		{"none", nil, map[int]int{}},
		{"one", []int{4}, map[int]int{4: 1}},
		{"repeats", []int{4, 4, 4}, map[int]int{4: 3}},
		{"mixed", []int{1, 2, 1, 3, 2, 1}, map[int]int{1: 3, 2: 2, 3: 1}},
		{"zero and negatives", []int{0, -1, 0, -1, -1}, map[int]int{0: 2, -1: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, m := range []*HashMultiset[int]{
				NewHashMultiset(tt.values...),
				NewHashMultisetFunc[int](modHasher{}, tt.values...),
			} {
				mustValid(t, m)
				mustEqual(t, m, tt.want)
			}
		})
	}
}

func TestHashMultisetFoldCase(t *testing.T) {
	m := NewHashMultisetFunc[string](foldHasher{}, "Go", "go", "GO", "Rust")
	tests := []struct {
		value string
		count int
	}{
		{"go", 3}, {"gO", 3}, {"rust", 1}, {"RUST", 1}, {"zig", 0},
	}
	for _, tt := range tests {
		if got := m.Count(tt.value); got != tt.count {
			t.Errorf("Count(%q) = %d, want %d", tt.value, got, tt.count)
		}
	}
	if !m.Remove("rUsT") || m.Count("Rust") != 0 {
		t.Error("Remove(\"rUsT\") did not remove the copy of \"Rust\"")
	}
	// The copies are stored as the one that made the value present.
	if got := m.String(); got != "[Go Go Go]" {
		t.Errorf("String() = %q, want [Go Go Go]", got)
	}
	if n := m.Len(); n != 3 {
		t.Errorf("Len() = %d, want 3", n)
	}
	mustValid(t, m)
}

func TestHashMultisetCopiesTogether(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	m := NewHashMultiset[int]()
	for range 500 {
		m.Add(r.IntN(30))
	}
	done := make(map[int]bool)
	prev, started := 0, false
	for v := range m.All() {
		if started && v != prev {
			done[prev] = true
		}
		if done[v] {
			t.Fatalf("All yielded copies of %d apart", v)
		}
		prev, started = v, true
	}
}

func TestHashMultisetNilHasher(t *testing.T) {
	mustPanic(t, "multiset: nil hasher", func() { NewHashMultisetFunc[int](nil) })
}

func TestHashMultisetRandom(t *testing.T) {
	// A differential test of a case-insensitive multiset against a Go map
	// keyed by the lower-case value.
	r := rand.New(rand.NewPCG(1, 2))
	words := []string{"go", "rust", "zig", "c", "odin", "nim"}
	randomCase := func() string {
		b := []byte(words[r.IntN(len(words))])
		for i := range b {
			if r.IntN(2) == 0 {
				b[i] -= 'a' - 'A'
			}
		}
		return string(b)
	}
	m, want := NewHashMultisetFunc[string](foldHasher{}), map[string]int{}
	for step := range 3000 {
		s := randomCase()
		key := strings.ToLower(s)
		switch p := r.IntN(100); {
		case p < 50:
			m.Add(s)
			want[key]++
		case p < 85:
			if got := m.Remove(s); got != (want[key] > 0) {
				t.Fatalf("step %d: Remove(%q) = %v, want %v", step, s, got, !got)
			}
			if want[key]--; want[key] <= 0 {
				delete(want, key)
			}
		case p < 99:
			if got := m.Count(s); got != want[key] {
				t.Fatalf("step %d: Count(%q) = %d, want %d", step, s, got, want[key])
			}
		default:
			m.Clear()
			clear(want)
		}
		if err := m.checkInvariants(); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		got, pairs := make(map[string]int), 0
		for v, c := range m.Distinct() {
			got[strings.ToLower(v)] = c
			pairs++
		}
		if pairs != len(want) || !stdmaps.Equal(got, want) {
			t.Fatalf("step %d: Distinct yielded %v, want %v", step, got, want)
		}
	}
}
