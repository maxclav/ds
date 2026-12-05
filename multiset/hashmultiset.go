package multiset

import (
	"hash/maphash"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// HashMultiset is a multiset that keeps, in a maps.HashMap, how many copies
// of each distinct value are present, plus a running total so Len is O(1).
// A value's entry appears with its first copy and goes with its last, so
// every stored count is at least 1. Remove and Count run in O(1) expected
// time and Add in O(1) amortized expected time, and All yields the values
// in unspecified order, with the copies of a value next to each other.
//
// The standard library has no multiset: a Go map[T]int of counts is the
// usual stand-in. Guava's HashMultiset is the classic equivalent.
//
// The zero value is not usable: create a HashMultiset with NewHashMultiset
// or NewHashMultisetFunc.
type HashMultiset[T any] struct {
	counts *maps.HashMap[T, int] // distinct value to its count, always >= 1
	n      int                   // sum of the counts
}

var _ Multiset[int] = (*HashMultiset[int])(nil)

// NewHashMultiset returns a HashMultiset holding values, compared with ==
// and hashed with maphash.Comparable, which does not allocate for values
// without pointers (ints, strings, structs of those). It runs in O(k)
// expected time for k values.
func NewHashMultiset[T comparable](values ...T) *HashMultiset[T] {
	return newHashMultiset(maps.NewHashMap[T, int](), values)
}

// NewHashMultisetFunc returns a HashMultiset holding values, hashed and
// compared by hasher, so values need not be comparable and equality can be
// custom (for example case-insensitive strings). Values hasher reports
// equal are copies of one value, and All yields them as the copy that made
// the value present. It runs in O(k) expected time for k values.
func NewHashMultisetFunc[T any](hasher maphash.Hasher[T], values ...T) *HashMultiset[T] {
	if hasher == nil {
		panic("multiset: nil hasher")
	}
	return newHashMultiset(maps.NewHashMapFunc[T, int](hasher), values)
}

// newHashMultiset returns a HashMultiset over the empty map counts, holding
// values.
func newHashMultiset[T any](counts *maps.HashMap[T, int], values []T) *HashMultiset[T] {
	m := &HashMultiset[T]{counts: counts}
	for _, v := range values {
		m.Add(v)
	}
	return m
}

// Len returns the number of values, counting every copy. Len runs in O(1).
func (m *HashMultiset[T]) Len() int { return m.n }

// Clear removes every value and releases the table. Clear runs in O(1).
func (m *HashMultiset[T]) Clear() {
	m.counts.Clear()
	m.n = 0
}

// String formats the values like a slice, in the order All yields them:
// [b a a]. String runs in O(n + b) for the b buckets of the table.
func (m *HashMultiset[T]) String() string { return container.String(m.All()) }

// Add adds one copy of value. Add runs in O(1) amortized expected time.
func (m *HashMultiset[T]) Add(value T) {
	c, _ := m.counts.Get(value)
	m.counts.Put(value, c+1)
	m.n++
}

// Remove removes one copy of value and reports whether there was one.
// Remove runs in O(1) expected time.
func (m *HashMultiset[T]) Remove(value T) bool {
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
// runs in O(1) expected time.
func (m *HashMultiset[T]) Count(value T) int {
	c, _ := m.counts.Get(value)
	return c
}

// All yields every value as many times as it is present, in unspecified
// order with the copies of a value together. Changing the multiset during
// the loop has unspecified results. A full walk runs in O(n + b) for the b
// buckets of the table.
func (m *HashMultiset[T]) All() iter.Seq[T] { return repeat(m.counts.All()) }

// Distinct yields each distinct value once with its count, in unspecified
// order. Changing the multiset during the loop has unspecified results.
// A full walk runs in O(d + b) for d distinct values and b buckets.
func (m *HashMultiset[T]) Distinct() iter.Seq2[T, int] { return m.counts.All() }

// repeat yields each value of counts as many times as its count says. Both
// multisets build All on it.
func repeat[T any](counts iter.Seq2[T, int]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v, c := range counts {
			for range c {
				if !yield(v) {
					return
				}
			}
		}
	}
}
