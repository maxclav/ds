package set

import (
	"hash/maphash"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

var _ Set[int] = (*LinkedHashSet[int])(nil)

// LinkedHashSet is a HashSet that remembers insertion order, like Java's
// LinkedHashSet: a maps.LinkedHashMap whose keys are the values. Add,
// Remove and Contains run in O(1) expected time, and All yields the values
// from the oldest to the newest. Adding a value that is already present
// keeps its position; removing it and adding it again moves it to the back.
//
// The standard library has no equivalent.
//
// The zero value is not usable: create a LinkedHashSet with
// NewLinkedHashSet or NewLinkedHashSetFunc.
type LinkedHashSet[T any] struct {
	m *maps.LinkedHashMap[T, struct{}]
}

// NewLinkedHashSet returns a LinkedHashSet holding values, in that order,
// that compares them with == and hashes them with maphash.Comparable.
// NewLinkedHashSet runs in O(k) expected time for k values.
func NewLinkedHashSet[T comparable](values ...T) *LinkedHashSet[T] {
	return newLinkedHashSet(maps.NewLinkedHashMap[T, struct{}](), values)
}

// NewLinkedHashSetFunc returns a LinkedHashSet holding values, in that
// order, that hashes and compares them with hasher. Of several equal
// values, the first one is kept, at the first one's position.
// NewLinkedHashSetFunc runs in O(k) expected time for k values.
func NewLinkedHashSetFunc[T any](hasher maphash.Hasher[T], values ...T) *LinkedHashSet[T] {
	if hasher == nil {
		panic("set: nil hasher")
	}
	return newLinkedHashSet(maps.NewLinkedHashMapFunc[T, struct{}](hasher), values)
}

// newLinkedHashSet returns a LinkedHashSet over the empty map m, holding
// values in that order.
func newLinkedHashSet[T any](m *maps.LinkedHashMap[T, struct{}], values []T) *LinkedHashSet[T] {
	s := &LinkedHashSet[T]{m: m}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

// Add adds value at the back of the order and reports whether it was new.
// A value already present keeps its position. Add runs in O(1) amortized
// expected time.
func (s *LinkedHashSet[T]) Add(value T) bool { return putNew(s.m, value) }

// Remove removes value and reports whether it was present. Remove runs in
// O(1) expected time.
func (s *LinkedHashSet[T]) Remove(value T) bool { return s.m.Remove(value) }

// Contains reports whether value is in the set. Contains runs in O(1)
// expected time.
func (s *LinkedHashSet[T]) Contains(value T) bool { return s.m.Contains(value) }

// Len returns the number of values. Len runs in O(1).
func (s *LinkedHashSet[T]) Len() int { return s.m.Len() }

// Clear removes every value. Clear runs in O(1).
func (s *LinkedHashSet[T]) Clear() { s.m.Clear() }

// All yields every value from the oldest to the newest. Removing the value
// just yielded is safe; any other change during the loop has unspecified
// results. A full walk runs in O(n).
func (s *LinkedHashSet[T]) All() iter.Seq[T] { return keys(s.m.All()) }

// Backward yields every value from the newest to the oldest, with the same
// rules as All. A full walk runs in O(n).
func (s *LinkedHashSet[T]) Backward() iter.Seq[T] { return keys(s.m.Backward()) }

// String formats the values in insertion order like a slice: [3 1 2].
// String runs in O(n).
func (s *LinkedHashSet[T]) String() string { return container.String(s.All()) }
