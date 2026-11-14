package multimap

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// TreeMultimap is a sorted multimap: a maps.TreeMap (a red-black tree) from
// each key to the slice of its values, in insertion order. A key is in the
// tree exactly when it has at least one value, and the same pair can be
// stored more than once. All and Keys walk the keys in increasing order. Put,
// RemoveAll and the lookup of Get run in O(log k) for k keys; Remove also
// scans the values under its key.
//
// The standard library has no sorted map. Guava's TreeMultimap is the Java
// equivalent, except that it also sorts the values under a key and drops
// duplicate pairs, where this one keeps them in insertion order.
//
// The zero value is not usable: create a TreeMultimap with NewTreeMultimap or
// NewTreeMultimapFunc.
type TreeMultimap[K, V any] struct {
	m       *maps.TreeMap[K, []V] // never holds an empty slice
	compare func(a, b K) int
	equal   func(a, b V) bool
	size    int // key-value pairs
}

var _ Multimap[int, string] = (*TreeMultimap[int, string])(nil)

// NewTreeMultimap returns an empty TreeMultimap whose keys are ordered by
// cmp.Compare and whose values are compared with ==.
func NewTreeMultimap[K cmp.Ordered, V comparable]() *TreeMultimap[K, V] {
	return NewTreeMultimapFunc(cmp.Compare[K], equalOf[V])
}

// NewTreeMultimapFunc returns an empty TreeMultimap whose keys are ordered by
// compare, which returns a negative number, zero or a positive number like
// cmp.Compare (keys that compare equal are the same key), and whose values
// are compared by equal (which Remove uses to find the value to remove).
func NewTreeMultimapFunc[K, V any](compare func(a, b K) int, equal func(a, b V) bool) *TreeMultimap[K, V] {
	if compare == nil {
		panic("multimap: nil compare function")
	}
	mustEqualFunc(equal)
	return &TreeMultimap[K, V]{m: maps.NewTreeMapFunc[K, []V](compare), compare: compare, equal: equal}
}

// Len returns the number of key-value pairs. Len runs in O(1).
func (m *TreeMultimap[K, V]) Len() int { return m.size }

// Clear removes every pair. Clear runs in O(1).
func (m *TreeMultimap[K, V]) Clear() {
	m.m.Clear()
	m.size = 0
}

// Put adds value under key, after the values already there. Putting a pair
// that is already present stores it a second time. Put runs in O(log k) for
// k keys (amortized, for the append).
func (m *TreeMultimap[K, V]) Put(key K, value V) {
	vs, _ := m.m.Get(key)
	m.m.Put(key, append(vs, value))
	m.size++
}

// Get yields the values under key in insertion order, and nothing if key is
// absent. The key is looked up when the loop starts; changing the multimap
// during the loop has unspecified results. Get runs in O(log k) for k keys,
// plus O(1) per value yielded.
func (m *TreeMultimap[K, V]) Get(key K) iter.Seq[V] {
	return func(yield func(V) bool) {
		vs, _ := m.m.Get(key)
		for _, v := range vs {
			if !yield(v) {
				return
			}
		}
	}
}

// Remove removes the first value under key equal to value and reports
// whether there was one. The key goes with its last value. Remove runs in
// O(log k + j) for k keys and the j values under key.
func (m *TreeMultimap[K, V]) Remove(key K, value V) bool {
	vs, _ := m.m.Get(key)
	vs, ok := removeFirst(vs, value, m.equal)
	if !ok {
		return false
	}
	if len(vs) == 0 {
		m.m.Remove(key)
	} else {
		m.m.Put(key, vs)
	}
	m.size--
	return true
}

// RemoveAll removes key and all its values. RemoveAll runs in O(log k) for k
// keys.
func (m *TreeMultimap[K, V]) RemoveAll(key K) {
	if vs, ok := m.m.Get(key); ok {
		m.m.Remove(key)
		m.size -= len(vs)
	}
}

// All yields every key-value pair in increasing key order, and the values
// under each key in insertion order. Changing the multimap during the loop
// has unspecified results. A full walk runs in O(n).
func (m *TreeMultimap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, vs := range m.m.All() {
			for _, v := range vs {
				if !yield(k, v) {
					return
				}
			}
		}
	}
}

// Keys yields each key once, in increasing order. Changing the multimap
// during the loop has unspecified results: removing keys rebalances the tree
// under the walk, which can then skip keys, so collect them first
// (slices.Collect) to remove some. A full walk runs in O(k) for k keys.
func (m *TreeMultimap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// String formats the pairs like a map in key order, a key once per value:
// map[1:a 1:b 2:c]. String runs in O(n).
func (m *TreeMultimap[K, V]) String() string { return container.String2(m.All()) }
