package cache

import "github.com/maxclav/ds/container"

// FIFO is a first in, first out cache: when full, it evicts the entry that
// was inserted first, however often it was used. Neither Get nor updating a
// key changes the eviction order. A map indexes a queue of entries, newest
// at the front, so every operation runs in O(1). Use NewFIFO: the zero value
// has no capacity.
type FIFO[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	queue    list[K, V] // newest at the front, next victim at the back
}

var _ Cache[int, int] = (*FIFO[int, int])(nil)

// NewFIFO returns an empty FIFO cache holding at most capacity entries. It
// panics if capacity < 1.
func NewFIFO[K comparable, V any](capacity int) *FIFO[K, V] {
	checkCapacity(capacity)
	return &FIFO[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *FIFO[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *FIFO[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key, leaving the eviction order as is.
// Get runs in O(1).
func (c *FIFO[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	return n.value, true
}

// Put stores value for key. An existing key keeps its place in the queue; a
// new key first evicts the oldest entry if the cache is full. Put runs in
// O(1).
func (c *FIFO[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		oldest := c.queue.back()
		c.queue.remove(oldest)
		delete(c.items, oldest.key)
	}
	n := &node[K, V]{key: key, value: value}
	c.queue.pushFront(n)
	c.items[key] = n
}

// Remove deletes key and reports whether it was present. Remove runs in O(1).
func (c *FIFO[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.queue.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *FIFO[K, V]) Clear() {
	clear(c.items)
	c.queue = list[K, V]{}
}

// String prints the entries from newest to oldest, the oldest being the next
// victim, like map[3:c 2:b 1:a]. String runs in O(n).
func (c *FIFO[K, V]) String() string { return container.String2(entries(&c.queue)) }
