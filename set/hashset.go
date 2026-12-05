package set

import (
	"hash/maphash"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

var _ Set[int] = (*HashSet[int])(nil)

// HashSet is an unordered set: a maps.HashMap whose keys are the values and
// whose values are empty structs, so Add, Remove and Contains run in O(1)
// expected time. All yields the values in unspecified order.
//
// The standard library equivalent is a map[T]struct{}.
//
// The zero value is not usable: create a HashSet with NewHashSet or
// NewHashSetFunc.
type HashSet[T any] struct {
	m *maps.HashMap[T, struct{}]
}

// NewHashSet returns a HashSet holding values that compares them with ==
// and hashes them with maphash.Comparable, which does not allocate for
// values without pointers (ints, strings, structs of those). NewHashSet
// runs in O(k) expected time for k values.
func NewHashSet[T comparable](values ...T) *HashSet[T] {
	return newHashSet(maps.NewHashMap[T, struct{}](), values)
}

// NewHashSetFunc returns a HashSet holding values that hashes and compares
// them with hasher, so values need not be comparable and equality can be
// custom (for example case-insensitive strings). Of several equal values,
// the first one is kept. NewHashSetFunc runs in O(k) expected time for k
// values.
func NewHashSetFunc[T any](hasher maphash.Hasher[T], values ...T) *HashSet[T] {
	if hasher == nil {
		panic("set: nil hasher")
	}
	return newHashSet(maps.NewHashMapFunc[T, struct{}](hasher), values)
}

// newHashSet returns a HashSet over the empty map m, holding values.
func newHashSet[T any](m *maps.HashMap[T, struct{}], values []T) *HashSet[T] {
	s := &HashSet[T]{m: m}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

// Add adds value and reports whether it was new. Add runs in O(1) amortized
// expected time.
func (s *HashSet[T]) Add(value T) bool { return putNew(s.m, value) }

// Remove removes value and reports whether it was present. Remove runs in
// O(1) expected time.
func (s *HashSet[T]) Remove(value T) bool { return s.m.Remove(value) }

// Contains reports whether value is in the set. Contains runs in O(1)
// expected time.
func (s *HashSet[T]) Contains(value T) bool { return s.m.Contains(value) }

// Len returns the number of values. Len runs in O(1).
func (s *HashSet[T]) Len() int { return s.m.Len() }

// Clear removes every value and releases the table. Clear runs in O(1).
func (s *HashSet[T]) Clear() { s.m.Clear() }

// All yields every value in unspecified order. Removing the value just
// yielded is safe; any other change during the loop has unspecified
// results. A full walk runs in O(n + b) for b buckets.
func (s *HashSet[T]) All() iter.Seq[T] { return keys(s.m.All()) }

// String formats the values like a slice, in unspecified order: [1 2 3].
// String runs in O(n + b) for b buckets.
func (s *HashSet[T]) String() string { return container.String(s.All()) }

// putNew puts key in m and reports whether it was new. A Put of a key
// already present leaves Len unchanged, so comparing Len before and after
// costs one lookup instead of a Contains followed by a Put.
func putNew[T any](m maps.Map[T, struct{}], key T) bool {
	n := m.Len()
	m.Put(key, struct{}{})
	return m.Len() > n
}

// keys turns the entries of a map into the sequence of its keys.
func keys[K, V any](seq iter.Seq2[K, V]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range seq {
			if !yield(k) {
				return
			}
		}
	}
}
