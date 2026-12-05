package set

import (
	"fmt"
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/maxclav/ds/container"
)

// mapSet is a minimal Set used to test the package functions.
type mapSet[T comparable] map[T]struct{}

func newMapSet[T comparable](values ...T) mapSet[T] {
	s := mapSet[T]{}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

func (s mapSet[T]) Add(value T) bool {
	if s.Contains(value) {
		return false
	}
	s[value] = struct{}{}
	return true
}

func (s mapSet[T]) Remove(value T) bool {
	if !s.Contains(value) {
		return false
	}
	delete(s, value)
	return true
}

func (s mapSet[T]) Clear()                { clear(s) }
func (s mapSet[T]) Contains(value T) bool { _, ok := s[value]; return ok }
func (s mapSet[T]) Len() int              { return len(s) }
func (s mapSet[T]) All() iter.Seq[T]      { return maps.Keys(s) }
func (s mapSet[T]) String() string        { return container.String(s.All()) }

func TestOperations(t *testing.T) {
	a, b := newMapSet(1, 2, 3), newMapSet(2, 3, 4)
	tests := []struct {
		name string
		seq  iter.Seq[int]
		want []int
	}{
		{"Union", Union(a, b), []int{1, 2, 3, 4}},
		{"Intersection", Intersection(a, b), []int{2, 3}},
		{"Intersection larger first", Intersection(newMapSet(1, 2, 3, 4, 5), b), []int{2, 3, 4}},
		{"Difference", Difference(a, b), []int{1}},
		{"SymmetricDifference", SymmetricDifference(a, b), []int{1, 4}},
	}
	for _, tt := range tests {
		if got := slices.Sorted(tt.seq); !slices.Equal(got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
		}
		for range tt.seq {
			break // stopping early must not panic
		}
	}
}

func TestRelations(t *testing.T) {
	small, big, other := newMapSet(1, 2), newMapSet(1, 2, 3), newMapSet(7)
	if !IsSubset(small, big) || IsSubset(big, small) {
		t.Error("IsSubset")
	}
	if !Equal(small, newMapSet(2, 1)) || Equal(small, big) {
		t.Error("Equal")
	}
	if !IsDisjoint(small, other) || IsDisjoint(small, big) {
		t.Error("IsDisjoint")
	}
}

// impls builds each Set[int] implementation from values.
var impls = []struct {
	name string
	new  func(values ...int) Set[int]
}{
	{"HashSet", func(v ...int) Set[int] { return NewHashSet(v...) }},
	{"LinkedHashSet", func(v ...int) Set[int] { return NewLinkedHashSet(v...) }},
	{"TreeSet", func(v ...int) Set[int] { return NewTreeSet(v...) }},
	{"Bitset", func(v ...int) Set[int] { return NewBitset(v...) }},
}

// invariantChecker is implemented, in the test files, by every set type:
// checkInvariants reports the first broken structural invariant.
type invariantChecker interface{ checkInvariants() error }

// mustValid fails t if s breaks one of its structural invariants.
func mustValid(t *testing.T, s any) {
	t.Helper()
	c, ok := s.(invariantChecker)
	if !ok {
		t.Fatalf("%T has no checkInvariants method", s)
	}
	if err := c.checkInvariants(); err != nil {
		t.Fatalf("%T: %v", s, err)
	}
}

// checkWalk returns an error unless All yields exactly Len values, each of
// which Contains reports present. Every checkInvariants starts with it.
func checkWalk[T any](s Set[T]) error {
	n := 0
	for v := range s.All() {
		if !s.Contains(v) {
			return fmt.Errorf("All yielded %v, which Contains reports absent", v)
		}
		n++
	}
	if n != s.Len() {
		return fmt.Errorf("All yielded %d values, Len() = %d", n, s.Len())
	}
	return nil
}

// model returns the reference model of a set holding values.
func model(values ...int) map[int]bool {
	want := map[int]bool{}
	for _, v := range values {
		want[v] = true
	}
	return want
}

// sameSet returns an error if s and want differ in length, in lookups or
// in the values All yields.
func sameSet(s Set[int], want map[int]bool) error {
	if n := s.Len(); n != len(want) {
		return fmt.Errorf("Len() = %d, want %d", n, len(want))
	}
	got := map[int]bool{}
	for v := range s.All() {
		if got[v] {
			return fmt.Errorf("All yielded %d twice", v)
		}
		got[v] = true
	}
	if !maps.Equal(got, want) {
		return fmt.Errorf("All yielded %v, want %v", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
	for v := range want {
		if !s.Contains(v) {
			return fmt.Errorf("Contains(%d) = false, want true", v)
		}
	}
	return nil
}

// mustEqual fails t if s does not hold exactly want.
func mustEqual(t *testing.T, s Set[int], want map[int]bool) {
	t.Helper()
	if err := sameSet(s, want); err != nil {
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

// mustRemoveWhileWalking checks the hash sets' promise that removing the
// value All just yielded is safe: the walk still yields every value once.
func mustRemoveWhileWalking(t *testing.T, s Set[int]) {
	t.Helper()
	for v := range 300 {
		s.Add(v)
	}
	seen := map[int]bool{}
	for v := range s.All() {
		if seen[v] {
			t.Fatalf("All yielded %d twice", v)
		}
		seen[v] = true
		if !s.Remove(v) {
			t.Fatalf("Remove(%d) = false during the walk", v)
		}
	}
	if len(seen) != 300 || s.Len() != 0 {
		t.Fatalf("the walk yielded %d of 300 values and left Len() = %d", len(seen), s.Len())
	}
}

// An op is one step of a differential test, drawn at random or decoded
// from fuzz input.
type op struct{ kind, value int }

const (
	opAdd      = iota
	opRemove   // also checks Contains
	opContains // also checks Len
	opExtra    // walks All with an early break, then the target's own operation
	opClear
)

func (o op) String() string {
	return fmt.Sprintf("%s(%d)", [...]string{"Add", "Remove", "Contains", "Extra", "Clear"}[o.kind], o.value)
}

// run applies o to s and returns an error if the result disagrees with
// want, the model before o.
func (o op) run(s Set[int], want map[int]bool) error {
	present := want[o.value]
	switch o.kind {
	case opAdd:
		if got := s.Add(o.value); got == present {
			return fmt.Errorf("Add(%d) = %v, want %v", o.value, got, !present)
		}
	case opRemove:
		if got := s.Remove(o.value); got != present {
			return fmt.Errorf("Remove(%d) = %v, want %v", o.value, got, present)
		}
		if s.Contains(o.value) {
			return fmt.Errorf("Contains(%d) = true after Remove", o.value)
		}
	case opContains:
		if got := s.Contains(o.value); got != present {
			return fmt.Errorf("Contains(%d) = %v, want %v", o.value, got, present)
		}
	case opExtra:
		k, n := mod(o.value, len(want)+1), 0
		for range s.All() {
			if n == k {
				break
			}
			n++
		}
		if n != k {
			return fmt.Errorf("All yielded %d values before the break, want %d", n, k)
		}
	case opClear:
		s.Clear()
	}
	return nil
}

// mod returns a modulo m in [0, m), even for a negative a.
func mod(a, m int) int { return (a%m + m) % m }

// update applies o to the model.
func (o op) update(want map[int]bool) {
	switch o.kind {
	case opAdd:
		want[o.value] = true
	case opRemove:
		delete(want, o.value)
	case opClear:
		clear(want)
	}
}

// randomOps returns n random ops on values in [lo, hi).
func randomOps(rng *rand.Rand, n, lo, hi int) []op {
	ops := make([]op, n)
	for i := range ops {
		o := op{value: lo + rng.IntN(hi-lo)}
		switch r := rng.IntN(100); {
		case r < 45:
			o.kind = opAdd
		case r < 75:
			o.kind = opRemove
		case r < 92:
			o.kind = opContains
		case r < 99:
			o.kind = opExtra
		default:
			o.kind = opClear
		}
		ops[i] = o
	}
	return ops
}

// replay applies ops to each set in ss and to a Go map, and fails on the
// first difference or broken invariant. extra, if not nil, runs after
// every op with the updated model, for the target's own checks and
// operations (it may change the model along with the set).
func replay(t *testing.T, ops []op, ss []Set[int], extra func(o op, want map[int]bool) error) {
	t.Helper()
	want := map[int]bool{}
	for i, o := range ops {
		for _, s := range ss {
			if err := o.run(s, want); err != nil {
				t.Fatalf("op %d %v on %T: %v", i, o, s, err)
			}
		}
		o.update(want)
		if extra != nil {
			if err := extra(o, want); err != nil {
				t.Fatalf("op %d %v: %v", i, o, err)
			}
		}
		for _, s := range ss {
			err := s.(invariantChecker).checkInvariants()
			if err == nil {
				err = sameSet(s, want)
			}
			if err != nil {
				t.Fatalf("op %d %v on %T: %v", i, o, s, err)
			}
		}
	}
}

// testSet runs the Set contract against the sets newSet returns. Every
// implementation test calls it. The values are non-negative so that Bitset
// can run it too.
func testSet(t *testing.T, newSet func() Set[int]) {
	t.Run("Empty", func(t *testing.T) {
		s := newSet()
		mustValid(t, s)
		if n := s.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		for _, v := range []int{0, 1, -1} {
			if s.Contains(v) {
				t.Errorf("Contains(%d) = true on an empty set", v)
			}
			if s.Remove(v) {
				t.Errorf("Remove(%d) = true on an empty set", v)
			}
		}
		for v := range s.All() {
			t.Errorf("All yielded %d on an empty set", v)
		}
		if got := s.String(); got != "[]" {
			t.Errorf("String() = %q, want []", got)
		}
		s.Clear()
		mustValid(t, s)
		mustEqual(t, s, model())
	})

	t.Run("AddContains", func(t *testing.T) {
		s, want := newSet(), model()
		for _, v := range []int{5, 0, 42, 7, 63, 64, 65, 1_000, 128} {
			if !s.Add(v) {
				t.Fatalf("Add(%d) = false for a new value", v)
			}
			if s.Add(v) {
				t.Fatalf("Add(%d) = true twice", v)
			}
			want[v] = true
			mustValid(t, s)
			mustEqual(t, s, want)
		}
		for _, v := range []int{1, 6, 62, 66, 127, 999, 1_001, -1, 1 << 20} {
			if s.Contains(v) {
				t.Errorf("Contains(%d) = true for an absent value", v)
			}
		}
	})

	t.Run("Remove", func(t *testing.T) {
		s, want := newSet(), model()
		for v := range 20 {
			s.Add(v)
			want[v] = true
		}
		for _, v := range []int{0, 19, 10, 99, 5, -1, 6, 4} {
			if got := s.Remove(v); got != want[v] {
				t.Fatalf("Remove(%d) = %v, want %v", v, got, want[v])
			}
			if s.Remove(v) {
				t.Fatalf("Remove(%d) = true twice", v)
			}
			delete(want, v)
			mustValid(t, s)
			mustEqual(t, s, want)
		}
	})

	t.Run("Many", func(t *testing.T) {
		s, want := newSet(), model()
		perm := rand.New(rand.NewPCG(1, 2)).Perm(1000)
		for _, v := range perm {
			s.Add(v)
			want[v] = true
		}
		mustValid(t, s)
		mustEqual(t, s, want)
		for i, v := range slices.Backward(perm) {
			if !s.Remove(v) {
				t.Fatalf("Remove(%d) = false", v)
			}
			delete(want, v)
			if i%100 == 0 {
				mustValid(t, s)
				mustEqual(t, s, want)
			}
		}
		mustEqual(t, s, model())
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		s := newSet()
		for v := range 200 {
			s.Add(v)
		}
		n := 0
		for range s.All() {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("All yielded %d values before the break, want 3", n)
		}
	})

	t.Run("String", func(t *testing.T) {
		s := newSet()
		s.Add(1)
		if got := s.String(); got != "[1]" {
			t.Errorf("String() = %q, want [1]", got)
		}
		s.Add(2)
		if got := s.String(); got != "[1 2]" && got != "[2 1]" {
			t.Errorf("String() = %q, want [1 2] in any order", got)
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		s := newSet()
		for v := range 100 {
			s.Add(v)
		}
		s.Clear()
		mustValid(t, s)
		mustEqual(t, s, model())
		if s.Contains(5) {
			t.Error("Contains(5) = true after Clear")
		}
		for _, v := range []int{3, 1, 2} {
			if !s.Add(v) {
				t.Errorf("Add(%d) = false after Clear", v)
			}
		}
		mustValid(t, s)
		mustEqual(t, s, model(1, 2, 3))
	})

	t.Run("Random", func(t *testing.T) {
		// A differential test against a Go map.
		rng := rand.New(rand.NewPCG(1, 2))
		replay(t, randomOps(rng, 4000, 0, 150), []Set[int]{newSet()}, nil)
	})
}

func TestConstructors(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int
	}{
		{"none", nil, nil},
		{"one", []int{7}, []int{7}},
		{"duplicates", []int{3, 1, 3, 2, 1}, []int{1, 2, 3}},
		{"words apart", []int{1_000, 0, 64, 63}, []int{0, 63, 64, 1_000}},
	}
	for _, k := range impls {
		for _, tt := range tests {
			t.Run(k.name+"/"+tt.name, func(t *testing.T) {
				s := k.new(tt.values...)
				mustValid(t, s)
				mustEqual(t, s, model(tt.want...))
			})
		}
	}
}

// mustNotAllocate fails t if Contains allocates on s, for a hit or a miss.
func mustNotAllocate[T comparable](t *testing.T, s Set[T], hit, miss T) {
	t.Helper()
	s.Add(hit) // Contains on an empty set returns before hashing
	if n := testing.AllocsPerRun(100, func() { s.Contains(hit); s.Contains(miss) }); n != 0 {
		t.Errorf("%T: Contains allocates %v times per run, want 0", s, n)
	}
}

// TestComparableContainsDoesNotAllocate guards the comparable constructors:
// maphash.Comparable hashes ints and strings without allocating.
func TestComparableContainsDoesNotAllocate(t *testing.T) {
	mustNotAllocate(t, NewHashSet[int](), 1, 2)
	mustNotAllocate(t, NewHashSet[string](), "one", "two")
	mustNotAllocate(t, NewLinkedHashSet[int](), 1, 2)
	mustNotAllocate(t, NewLinkedHashSet[string](), "one", "two")
}

func TestConstructorPanics(t *testing.T) {
	tests := []struct {
		name string
		want string
		f    func()
	}{
		{"NewHashSetFunc", "set: nil hasher", func() { NewHashSetFunc[int](nil) }},
		{"NewLinkedHashSetFunc", "set: nil hasher", func() { NewLinkedHashSetFunc[int](nil) }},
		{"NewTreeSetFunc", "set: nil compare function", func() { NewTreeSetFunc[int](nil) }},
		{"NewBitset", "set: negative value", func() { NewBitset(1, -1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}

// TestOperationsMixedKinds runs the package functions on every pair of
// implementations, the mapSet fake included.
func TestOperationsMixedKinds(t *testing.T) {
	kinds := append(slices.Clone(impls), struct {
		name string
		new  func(values ...int) Set[int]
	}{"mapSet", func(v ...int) Set[int] { return newMapSet(v...) }})
	for _, ka := range kinds {
		for _, kb := range kinds {
			t.Run(ka.name+"/"+kb.name, func(t *testing.T) {
				a, b := ka.new(1, 2, 3, 64), kb.new(2, 3, 4, 200)
				ops := []struct {
					name string
					seq  iter.Seq[int]
					want []int
				}{
					{"Union", Union(a, b), []int{1, 2, 3, 4, 64, 200}},
					{"Intersection", Intersection(a, b), []int{2, 3}},
					{"Intersection with empty", Intersection(a, kb.new()), nil},
					{"Difference", Difference(a, b), []int{1, 64}},
					{"Difference reversed", Difference(b, a), []int{4, 200}},
					{"SymmetricDifference", SymmetricDifference(a, b), []int{1, 4, 64, 200}},
				}
				for _, tt := range ops {
					if got := slices.Sorted(tt.seq); !slices.Equal(got, tt.want) {
						t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
					}
					n := 0
					for range tt.seq {
						n++
						break
					}
					if want := min(1, len(tt.want)); n != want {
						t.Errorf("%s yielded %d values before the break, want %d", tt.name, n, want)
					}
				}
				relations := []struct {
					name      string
					got, want bool
				}{
					{"IsSubset(a, b)", IsSubset(a, b), false},
					{"IsSubset({2 3}, b)", IsSubset(ka.new(2, 3), b), true},
					{"IsSubset({}, b)", IsSubset(ka.new(), b), true},
					{"Equal(a, b)", Equal(a, b), false},
					{"Equal(a, {64 3 2 1})", Equal(a, kb.new(64, 3, 2, 1)), true},
					{"Equal({}, {})", Equal(ka.new(), kb.new()), true},
					{"IsDisjoint(a, b)", IsDisjoint(a, b), false},
					{"IsDisjoint(a, {5 100})", IsDisjoint(a, kb.new(5, 100)), true},
				}
				for _, r := range relations {
					if r.got != r.want {
						t.Errorf("%s = %v, want %v", r.name, r.got, r.want)
					}
				}
			})
		}
	}
}
