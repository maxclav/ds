package maps

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/searchtree"
)

// TreeMap is a sorted map: a thin wrapper around searchtree.RedBlackTree, a
// left-leaning red-black tree whose height stays below 2 log2(n). Put, Get
// and Remove run in O(log n), All walks the keys in increasing order, and
// the order queries Min, Max, Floor, Ceiling, Rank and Select come from the
// subtree sizes the tree keeps.
//
// The standard library has no sorted map; Java's TreeMap is the classic
// equivalent.
//
// The zero value is not usable: create a TreeMap with NewTreeMap or
// NewTreeMapFunc.
type TreeMap[K, V any] struct {
	tree *searchtree.RedBlackTree[K, V]
}

var _ Map[int, string] = (*TreeMap[int, string])(nil)

// NewTreeMap returns an empty TreeMap ordered by cmp.Compare.
func NewTreeMap[K cmp.Ordered, V any]() *TreeMap[K, V] {
	return NewTreeMapFunc[K, V](cmp.Compare[K])
}

// NewTreeMapFunc returns an empty TreeMap ordered by compare, which returns
// a negative number, zero or a positive number like cmp.Compare. Keys that
// compare equal are the same key.
func NewTreeMapFunc[K, V any](compare func(a, b K) int) *TreeMap[K, V] {
	if compare == nil {
		panic("maps: nil compare function")
	}
	return &TreeMap[K, V]{tree: searchtree.NewRedBlackTreeFunc[K, V](compare)}
}

// Len returns the number of entries. Len runs in O(1).
func (m *TreeMap[K, V]) Len() int { return m.tree.Len() }

// Clear removes every entry. Clear runs in O(1).
func (m *TreeMap[K, V]) Clear() { m.tree.Clear() }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (m *TreeMap[K, V]) String() string { return m.tree.String() }

// Put sets the value for key. If an equal key is already present, only its
// value changes. Put runs in O(log n).
func (m *TreeMap[K, V]) Put(key K, value V) { m.tree.Insert(key, value) }

// Get returns the value for key, or the zero value and false if key is
// absent. Get runs in O(log n).
func (m *TreeMap[K, V]) Get(key K) (value V, ok bool) { return m.tree.Search(key) }

// Contains reports whether key is present. Contains runs in O(log n).
func (m *TreeMap[K, V]) Contains(key K) bool {
	_, ok := m.tree.Search(key)
	return ok
}

// Remove deletes key and reports whether it was present. Remove runs in
// O(log n).
func (m *TreeMap[K, V]) Remove(key K) bool { return m.tree.Delete(key) }

// All yields every entry in increasing key order. Unlike the hash maps, the
// map must not change during the loop, not even by removing the key just
// yielded: Put and Remove rebalance the tree under the walk, which can then
// repeat or skip keys. Collect the keys first, then change the map. A full
// walk runs in O(n).
func (m *TreeMap[K, V]) All() iter.Seq2[K, V] { return m.tree.All() }

// Backward yields every entry in decreasing key order, with the same rules
// as All. A full walk runs in O(n).
func (m *TreeMap[K, V]) Backward() iter.Seq2[K, V] { return m.tree.Backward() }

// Min returns the smallest key and its value, or ok false if the map is
// empty. Min runs in O(log n).
func (m *TreeMap[K, V]) Min() (key K, value V, ok bool) { return m.tree.Min() }

// Max returns the largest key and its value, or ok false if the map is
// empty. Max runs in O(log n).
func (m *TreeMap[K, V]) Max() (key K, value V, ok bool) { return m.tree.Max() }

// Floor returns the largest key less than or equal to key, with its value,
// or ok false if there is none. Floor runs in O(log n).
func (m *TreeMap[K, V]) Floor(key K) (k K, value V, ok bool) { return m.tree.Floor(key) }

// Ceiling returns the smallest key greater than or equal to key, with its
// value, or ok false if there is none. Ceiling runs in O(log n).
func (m *TreeMap[K, V]) Ceiling(key K) (k K, value V, ok bool) { return m.tree.Ceiling(key) }

// Rank returns the number of keys strictly less than key, whether or not
// key is present. Rank runs in O(log n).
func (m *TreeMap[K, V]) Rank(key K) int { return m.tree.Rank(key) }

// Select returns the key of rank i (the i-th smallest, from 0) with its
// value, or ok false if i is outside [0, Len()). Select runs in O(log n).
func (m *TreeMap[K, V]) Select(i int) (key K, value V, ok bool) { return m.tree.Select(i) }
