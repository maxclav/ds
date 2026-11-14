package multiset

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// TreeMultiset is a sorted multiset that keeps, in a maps.TreeMap (a
// red-black tree), how many copies of each distinct value are present,
// plus a running total so Len is O(1). A value's entry appears with its
// first copy and goes with its last, so every stored count is at least 1.
// With d distinct values, Add, Remove and Count run in O(log d), All and
// Backward walk the values in order, and Min, Max, Floor and Ceiling answer
// order queries in O(log d).
//
// The standard library has no sorted multiset: C++'s std::multiset and
// Guava's TreeMultiset are the classic equivalents.
//
// The zero value is not usable: create a TreeMultiset with NewTreeMultiset
// or NewTreeMultisetFunc.
type TreeMultiset[T any] struct {
	counts *maps.TreeMap[T, int] // distinct value to its count, always >= 1
	n      int                   // sum of the counts
}

var _ Multiset[int] = (*TreeMultiset[int])(nil)

// NewTreeMultiset returns a TreeMultiset holding values, ordered by
// cmp.Compare. It runs in O(k log k) for k values.
func NewTreeMultiset[T cmp.Ordered](values ...T) *TreeMultiset[T] {
	return NewTreeMultisetFunc(cmp.Compare[T], values...)
}

// NewTreeMultisetFunc returns a TreeMultiset holding values, ordered by
// compare, which returns a negative number, zero or a positive number like
// cmp.Compare. Values that compare equal are copies of one value, and All
// yields them as the copy that made the value present. It runs in
// O(k log k) for k values.
func NewTreeMultisetFunc[T any](compare func(a, b T) int, values ...T) *TreeMultiset[T] {
	if compare == nil {
		panic("multiset: nil compare function")
	}
	m := &TreeMultiset[T]{counts: maps.NewTreeMapFunc[T, int](compare)}
	for _, v := range values {
		m.Add(v)
	}
	return m
}

// Len returns the number of values, counting every copy. Len runs in O(1).
func (m *TreeMultiset[T]) Len() int { return m.n }

// Clear removes every value. Clear runs in O(1).
func (m *TreeMultiset[T]) Clear() {
	m.counts.Clear()
	m.n = 0
}

// String formats the values in increasing order like a slice: [1 2 2 3].
// String runs in O(n).
func (m *TreeMultiset[T]) String() string { return container.String(m.All()) }

// Add adds one copy of value. Add runs in O(log d).
func (m *TreeMultiset[T]) Add(value T) {
	c, _ := m.counts.Get(value)
	m.counts.Put(value, c+1)
	m.n++
}

// Remove removes one copy of value and reports whether there was one.
// Remove runs in O(log d).
func (m *TreeMultiset[T]) Remove(value T) bool {
	c, ok := m.counts.Get(value)
	if !ok {
		return false
	}
	if c == 1 {
		m.counts.Remove(value)
	} else {
		m.counts.Put(value, c-1)
	}
	m.n--
	return true
}

// Count returns how many copies of value are present, 0 if none. Count
// runs in O(log d).
func (m *TreeMultiset[T]) Count(value T) int {
	c, _ := m.counts.Get(value)
	return c
}

// All yields every value in increasing order, as many times as it is
// present. The multiset must not change during the loop: Add and Remove
// can rebalance the tree under the walk. A full walk runs in O(n).
func (m *TreeMultiset[T]) All() iter.Seq[T] { return repeat(m.counts.All()) }

// Backward yields every value in decreasing order, as many times as it is
// present, with the same rules as All. A full walk runs in O(n).
func (m *TreeMultiset[T]) Backward() iter.Seq[T] { return repeat(m.counts.Backward()) }

// Distinct yields each distinct value once, in increasing order, with its
// count, with the same rules as All. A full walk runs in O(d).
func (m *TreeMultiset[T]) Distinct() iter.Seq2[T, int] { return m.counts.All() }

// Min returns the smallest value, or the zero value and false if the
// multiset is empty. Min runs in O(log d).
func (m *TreeMultiset[T]) Min() (value T, ok bool) {
	value, _, ok = m.counts.Min()
	return value, ok
}

// Max returns the largest value, or the zero value and false if the
// multiset is empty. Max runs in O(log d).
func (m *TreeMultiset[T]) Max() (value T, ok bool) {
	value, _, ok = m.counts.Max()
	return value, ok
}

// Floor returns the largest value less than or equal to value, or the zero
// value and false if there is none. Floor runs in O(log d).
func (m *TreeMultiset[T]) Floor(value T) (floor T, ok bool) {
	floor, _, ok = m.counts.Floor(value)
	return floor, ok
}

// Ceiling returns the smallest value greater than or equal to value, or the
// zero value and false if there is none. Ceiling runs in O(log d).
func (m *TreeMultiset[T]) Ceiling(value T) (ceiling T, ok bool) {
	ceiling, _, ok = m.counts.Ceiling(value)
	return ceiling, ok
}
