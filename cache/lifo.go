package cache

import "github.com/maxclav/ds/container"

// LIFO is a last in, first out cache: when full, it evicts the entry that
// was inserted last, like popping a stack. Neither Get nor updating a key
// changes the eviction order. A map indexes a stack of entries, newest at
// the front, so every operation runs in O(1). Use NewLIFO: the zero value
// has no capacity.
type LIFO[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	stack    list[K, V] // newest, the next victim, at the front
}

var _ Cache[int, int] = (*LIFO[int, int])(nil)

// NewLIFO returns an empty LIFO cache holding at most capacity entries. It
// panics if capacity < 1.
func NewLIFO[K comparable, V any](capacity int) *LIFO[K, V] {
	checkCapacity(capacity)
	return &LIFO[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *LIFO[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *LIFO[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key, leaving the eviction order as is.
// Get runs in O(1).
func (c *LIFO[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	return n.value, true
}

// Put stores value for key. An existing key keeps its place in the stack; a
// new key first evicts the newest entry if the cache is full. Put runs in
// O(1).
func (c *LIFO[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		newest := c.stack.front()
		c.stack.remove(newest)
		delete(c.items, newest.key)
	}
	n := &node[K, V]{key: key, value: value}
	c.stack.pushFront(n)
	c.items[key] = n
}

// Remove deletes key and reports whether it was present. Remove runs in O(1).
func (c *LIFO[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.stack.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *LIFO[K, V]) Clear() {
	clear(c.items)
	c.stack = list[K, V]{}
}

// String prints the entries from newest to oldest, the newest being the next
// victim, like map[3:c 2:b 1:a]. String runs in O(n).
func (c *LIFO[K, V]) String() string { return container.String2(entries(&c.stack)) }
