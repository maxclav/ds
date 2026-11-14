package cache

import "github.com/maxclav/ds/container"

// LRU is a least recently used cache (LeetCode 146): when full, it evicts
// the entry that was used longest ago. A map indexes a doubly linked list of
// entries kept from most to least recently used; a use moves its entry to the
// front, so every operation runs in O(1). Use NewLRU: the zero value has no
// capacity.
type LRU[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	order    list[K, V] // most recently used at the front, next victim at the back
}

var _ Cache[int, int] = (*LRU[int, int])(nil)

// NewLRU returns an empty LRU cache holding at most capacity entries. It
// panics if capacity < 1.
func NewLRU[K comparable, V any](capacity int) *LRU[K, V] {
	checkCapacity(capacity)
	return &LRU[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *LRU[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *LRU[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and marks it as the most recently
// used. Get runs in O(1).
func (c *LRU[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.order.moveToFront(n)
	return n.value, true
}

// Put stores value for key and marks it as the most recently used. A new key
// first evicts the least recently used entry if the cache is full. Put runs
// in O(1).
func (c *LRU[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.order.moveToFront(n)
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		lru := c.order.back()
		c.order.remove(lru)
		delete(c.items, lru.key)
	}
	n := &node[K, V]{key: key, value: value}
	c.order.pushFront(n)
	c.items[key] = n
}

// Remove deletes key and reports whether it was present. Remove runs in O(1).
func (c *LRU[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.order.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *LRU[K, V]) Clear() {
	clear(c.items)
	c.order = list[K, V]{}
}

// String prints the entries from most to least recently used, the last one
// being the next victim, like map[3:c 1:a 2:b]. String runs in O(n).
func (c *LRU[K, V]) String() string { return container.String2(entries(&c.order)) }
