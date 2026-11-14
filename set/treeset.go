package set

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

var _ Set[int] = (*TreeSet[int])(nil)

// TreeSet is a sorted set: a maps.TreeMap (a left-leaning red-black tree)
// whose keys are the values. Add, Remove and Contains run in O(log n), All
// walks the values in increasing order, and the order queries Min, Max,
// Floor, Ceiling, Rank and Select come from the subtree sizes the tree
// keeps.
//
// The standard library has no sorted set; Java's TreeSet is the classic
// equivalent.
//
// The zero value is not usable: create a TreeSet with NewTreeSet or
// NewTreeSetFunc.
type TreeSet[T any] struct {
	m *maps.TreeMap[T, struct{}]
}

// NewTreeSet returns a TreeSet holding values, ordered by cmp.Compare.
// NewTreeSet runs in O(k log k) for k values.
func NewTreeSet[T cmp.Ordered](values ...T) *TreeSet[T] {
	return NewTreeSetFunc(cmp.Compare[T], values...)
}

// NewTreeSetFunc returns a TreeSet holding values, ordered by compare,
// which returns a negative number, zero or a positive number like
// cmp.Compare. Values that compare equal are the same value: of several,
// the first one is kept. NewTreeSetFunc runs in O(k log k) for k values.
func NewTreeSetFunc[T any](compare func(a, b T) int, values ...T) *TreeSet[T] {
	if compare == nil {
		panic("set: nil compare function")
	}
	s := &TreeSet[T]{m: maps.NewTreeMapFunc[T, struct{}](compare)}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

// Add adds value and reports whether it was new. Add runs in O(log n).
func (s *TreeSet[T]) Add(value T) bool { return putNew(s.m, value) }

// Remove removes value and reports whether it was present. Remove runs in
// O(log n).
func (s *TreeSet[T]) Remove(value T) bool { return s.m.Remove(value) }

// Contains reports whether value is in the set. Contains runs in O(log n).
func (s *TreeSet[T]) Contains(value T) bool { return s.m.Contains(value) }

// Len returns the number of values. Len runs in O(1).
func (s *TreeSet[T]) Len() int { return s.m.Len() }

// Clear removes every value. Clear runs in O(1).
func (s *TreeSet[T]) Clear() { s.m.Clear() }

// All yields every value in increasing order. Unlike the hash sets, the set
// must not change during the loop, not even by removing the value just
// yielded: the tree rebalances under the walk, which can then repeat or skip
// values. Collect the values first, then change the set. A full walk runs in
// O(n).
func (s *TreeSet[T]) All() iter.Seq[T] { return keys(s.m.All()) }

// Backward yields every value in decreasing order, with the same rules as
// All. A full walk runs in O(n).
func (s *TreeSet[T]) Backward() iter.Seq[T] { return keys(s.m.Backward()) }

// Min returns the smallest value, or the zero value and false if the set is
// empty. Min runs in O(log n).
func (s *TreeSet[T]) Min() (T, bool) {
	v, _, ok := s.m.Min()
	return v, ok
}

// Max returns the largest value, or the zero value and false if the set is
// empty. Max runs in O(log n).
func (s *TreeSet[T]) Max() (T, bool) {
	v, _, ok := s.m.Max()
	return v, ok
}

// Floor returns the largest value less than or equal to value, or the zero
// value and false if there is none. Floor runs in O(log n).
func (s *TreeSet[T]) Floor(value T) (T, bool) {
	v, _, ok := s.m.Floor(value)
	return v, ok
}

// Ceiling returns the smallest value greater than or equal to value, or the
// zero value and false if there is none. Ceiling runs in O(log n).
func (s *TreeSet[T]) Ceiling(value T) (T, bool) {
	v, _, ok := s.m.Ceiling(value)
	return v, ok
}

// Rank returns the number of values strictly less than value, whether or
// not value is present. Rank runs in O(log n).
func (s *TreeSet[T]) Rank(value T) int { return s.m.Rank(value) }

// Select returns the value of rank i (the i-th smallest, from 0), or the
// zero value and false if i is outside [0, Len()). Select runs in O(log n).
func (s *TreeSet[T]) Select(i int) (T, bool) {
	v, _, ok := s.m.Select(i)
	return v, ok
}

// String formats the values in increasing order like a slice: [1 2 3].
// String runs in O(n).
func (s *TreeSet[T]) String() string { return container.String(s.All()) }
