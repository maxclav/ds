package cache

import (
	"iter"

	"github.com/maxclav/ds/container"
)

// Cache maps keys to values and evicts an entry when it is full.
// Implementations differ only in which entry they evict. Each one indexes
// its entries with a Go map, so the O(1) costs its methods state are
// expected time, as for map operations.
type Cache[K comparable, V any] interface {
	container.Container
	Get(key K) (value V, ok bool)
	Put(key K, value V)
	// Remove deletes key and reports whether it was present.
	Remove(key K) bool
}

// checkCapacity panics unless capacity is at least 1.
func checkCapacity(capacity int) {
	if capacity < 1 {
		panic("cache: capacity must be at least 1")
	}
}

// node is one entry of a list. Policies that remember recently evicted keys
// (TwoQueue and ARC) keep them as ghost nodes holding the zero value.
type node[K comparable, V any] struct {
	key        K
	value      V
	prev, next *node[K, V]
	list       *list[K, V] // the list holding the node, nil when it is in none
	freq       int         // LFU and MFU: how many times the entry was used
	visited    bool        // Sieve: set by a hit, cleared by the hand
}

// list is the doubly linked list every policy is built on: a generic
// container/list trimmed to what the policies need. A sentinel root closes
// the ring, so inserting and unlinking have no special cases. Policies keep
// the most recent node at the front. The zero value is an empty list.
type list[K comparable, V any] struct {
	root node[K, V] // root.next is the front, root.prev is the back
	len  int
}

// front returns the first node, or nil if l is empty.
func (l *list[K, V]) front() *node[K, V] {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}

// back returns the last node, or nil if l is empty.
func (l *list[K, V]) back() *node[K, V] {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}

// before returns the node just in front of n, or nil if n is the front.
func (l *list[K, V]) before(n *node[K, V]) *node[K, V] {
	if n.prev == &l.root {
		return nil
	}
	return n.prev
}

// pushFront inserts n, which must be in no list, at the front of l.
func (l *list[K, V]) pushFront(n *node[K, V]) {
	if l.root.next == nil { // first use of a zero list
		l.root.next, l.root.prev = &l.root, &l.root
	}
	n.prev, n.next = &l.root, l.root.next
	l.root.next.prev = n
	l.root.next = n
	n.list = l
	l.len++
}

// remove unlinks n from l.
func (l *list[K, V]) remove(n *node[K, V]) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev, n.next, n.list = nil, nil, nil
	l.len--
}

// moveToFront moves n from the list holding it, l or another one, to the
// front of l.
func (l *list[K, V]) moveToFront(n *node[K, V]) {
	n.list.remove(n)
	l.pushFront(n)
}

// entries yields the key-value pairs of the lists, one list after the other,
// each from front to back.
func entries[K comparable, V any](lists ...*list[K, V]) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, l := range lists {
			for n := l.front(); n != nil && n != &l.root; n = n.next {
				if !yield(n.key, n.value) {
					return
				}
			}
		}
	}
}
