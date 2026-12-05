package maps

import (
	"hash/maphash"
	"iter"

	"github.com/maxclav/ds/container"
)

// LinkedHashMap is a HashMap that remembers insertion order, like Java's
// LinkedHashMap. Its entries form a doubly linked list from the oldest key
// to the newest, and a HashMap indexes each key's entry, so lookups stay
// O(1) and All walks the list in insertion order. Putting a key that is
// already present only changes its value and keeps its position; removing
// a key and putting it again moves it to the back.
//
// The standard library has no equivalent.
//
// The zero value is not usable: create a LinkedHashMap with
// NewLinkedHashMap or NewLinkedHashMapFunc.
type LinkedHashMap[K, V any] struct {
	index      *HashMap[K, *linkedEntry[K, V]]
	head, tail *linkedEntry[K, V] // oldest and newest entries, nil when empty
}

type linkedEntry[K, V any] struct {
	key        K
	value      V
	prev, next *linkedEntry[K, V]
}

var _ Map[int, string] = (*LinkedHashMap[int, string])(nil)

// NewLinkedHashMap returns an empty LinkedHashMap that compares keys with ==
// and hashes them with maphash.Comparable.
func NewLinkedHashMap[K comparable, V any]() *LinkedHashMap[K, V] {
	return &LinkedHashMap[K, V]{index: NewHashMap[K, *linkedEntry[K, V]]()}
}

// NewLinkedHashMapFunc returns an empty LinkedHashMap whose keys are hashed
// and compared by hasher. It panics if hasher is nil.
func NewLinkedHashMapFunc[K, V any](hasher maphash.Hasher[K]) *LinkedHashMap[K, V] {
	return &LinkedHashMap[K, V]{index: NewHashMapFunc[K, *linkedEntry[K, V]](hasher)}
}

// Len returns the number of entries. Len runs in O(1).
func (m *LinkedHashMap[K, V]) Len() int { return m.index.Len() }

// Clear removes every entry. Clear runs in O(1).
func (m *LinkedHashMap[K, V]) Clear() {
	m.index.Clear()
	m.head, m.tail = nil, nil
}

// String formats the entries in insertion order like a map: map[b:2 a:1].
// String runs in O(n).
func (m *LinkedHashMap[K, V]) String() string { return container.String2(m.All()) }

// Put sets the value for key. A new key goes to the back of the order; a
// key already present keeps its position (and the key stored first). Put
// runs in O(1) amortized expected time.
func (m *LinkedHashMap[K, V]) Put(key K, value V) {
	if e, ok := m.index.Get(key); ok {
		e.value = value
		return
	}
	e := &linkedEntry[K, V]{key: key, value: value, prev: m.tail}
	if m.tail != nil {
		m.tail.next = e
	} else {
		m.head = e
	}
	m.tail = e
	m.index.Put(key, e)
}

// Get returns the value for key, or the zero value and false if key is
// absent. Get runs in O(1) expected time.
func (m *LinkedHashMap[K, V]) Get(key K) (value V, ok bool) {
	if e, ok := m.index.Get(key); ok {
		return e.value, true
	}
	return value, false
}

// Contains reports whether key is present. Contains runs in O(1) expected
// time.
func (m *LinkedHashMap[K, V]) Contains(key K) bool { return m.index.Contains(key) }

// Remove deletes key and reports whether it was present. Remove runs in
// O(1) expected time.
func (m *LinkedHashMap[K, V]) Remove(key K) bool {
	e, ok := m.index.delete(key)
	if !ok {
		return false
	}
	// e keeps its own links, so an All or Backward loop standing on e goes on.
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		m.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		m.tail = e.prev
	}
	return true
}

// All yields every entry from the oldest key to the newest. Removing the
// key just yielded is safe; any other change during the loop has
// unspecified results. A full walk runs in O(n).
func (m *LinkedHashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for e := m.head; e != nil; e = e.next {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}

// Backward yields every entry from the newest key to the oldest, with the
// same rules as All. A full walk runs in O(n).
func (m *LinkedHashMap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for e := m.tail; e != nil; e = e.prev {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}
