package multimap

import (
	"hash/maphash"
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// HashMultimap is a multimap built on a hash table: a maps.HashMap from each
// key to the slice of its values, in insertion order. A key is in the table
// exactly when it has at least one value, and the same pair can be stored
// more than once. Put, RemoveAll and the lookup of Get run in O(1) expected
// time; Remove also scans the values under its key.
//
// The standard library has no generic multimap; url.Values and http.Header
// are multimaps from strings to strings built the same way, as a
// map[string][]string. Guava's ArrayListMultimap is the Java equivalent.
//
// The zero value is not usable: create a HashMultimap with NewHashMultimap or
// NewHashMultimapFunc.
type HashMultimap[K, V any] struct {
	m     *maps.HashMap[K, []V] // never holds an empty slice
	equal func(a, b V) bool
	size  int // key-value pairs
}

var _ Multimap[int, string] = (*HashMultimap[int, string])(nil)

// NewHashMultimap returns an empty HashMultimap that hashes keys with
// maphash.ComparableHasher and compares keys and values with ==.
func NewHashMultimap[K, V comparable]() *HashMultimap[K, V] {
	return NewHashMultimapFunc[K](maphash.ComparableHasher[K]{}, equalOf[V])
}

// NewHashMultimapFunc returns an empty HashMultimap whose keys are hashed and
// compared by hasher, and whose values are compared by equal (which Remove
// uses to find the value to remove).
func NewHashMultimapFunc[K, V any](hasher maphash.Hasher[K], equal func(a, b V) bool) *HashMultimap[K, V] {
	if hasher == nil {
		panic("multimap: nil hasher")
	}
	mustEqualFunc(equal)
	return &HashMultimap[K, V]{m: maps.NewHashMapFunc[K, []V](hasher), equal: equal}
}

// equalOf compares two values with ==.
func equalOf[V comparable](a, b V) bool { return a == b }

func mustEqualFunc[V any](equal func(a, b V) bool) {
	if equal == nil {
		panic("multimap: nil equal function")
	}
}

// removeFirst deletes the first element of vs that equal reports equal to
// value and reports whether there was one. slices.Delete zeroes the slot it
// frees, so the removed value can be collected.
func removeFirst[V any](vs []V, value V, equal func(a, b V) bool) ([]V, bool) {
	i := slices.IndexFunc(vs, func(v V) bool { return equal(v, value) })
	if i < 0 {
		return vs, false
	}
	return slices.Delete(vs, i, i+1), true
}

// Len returns the number of key-value pairs. Len runs in O(1).
func (m *HashMultimap[K, V]) Len() int { return m.size }

// Clear removes every pair and releases the table. Clear runs in O(1).
func (m *HashMultimap[K, V]) Clear() {
	m.m.Clear()
	m.size = 0
}

// Put adds value under key, after the values already there. Putting a pair
// that is already present stores it a second time. Put runs in O(1)
// amortized expected time.
func (m *HashMultimap[K, V]) Put(key K, value V) {
	vs, _ := m.m.Get(key)
	m.m.Put(key, append(vs, value))
	m.size++
}

// Get yields the values under key in insertion order, and nothing if key is
// absent. The key is looked up when the loop starts; changing the multimap
// during the loop has unspecified results. Get runs in O(1) expected time,
// plus O(1) per value yielded.
func (m *HashMultimap[K, V]) Get(key K) iter.Seq[V] {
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
// O(1 + k) expected time for the k values under key.
func (m *HashMultimap[K, V]) Remove(key K, value V) bool {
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

// RemoveAll removes key and all its values. RemoveAll runs in O(1) expected
// time.
func (m *HashMultimap[K, V]) RemoveAll(key K) {
	if vs, ok := m.m.Get(key); ok {
		m.m.Remove(key)
		m.size -= len(vs)
	}
}

// All yields every key-value pair, key by key in unspecified order, and the
// values under each key in insertion order. Changing the multimap during the
// loop has unspecified results. A full walk runs in O(n + b) for b buckets.
func (m *HashMultimap[K, V]) All() iter.Seq2[K, V] {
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

// Keys yields each key once, in unspecified order. Changing the multimap
// during the loop has unspecified results. A full walk runs in O(k + b) for
// k keys and b buckets.
func (m *HashMultimap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range m.m.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// String formats the pairs like a map, a key once per value, in the order of
// All: map[a:1 a:2 b:3]. String runs in O(n + b) for b buckets.
func (m *HashMultimap[K, V]) String() string { return container.String2(m.All()) }
