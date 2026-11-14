package cache

import "github.com/maxclav/ds/container"

// MRU is a most recently used cache: when full, it evicts the entry that was
// used last. It suits cyclic scans, where the entry just read is the one
// needed furthest in the future. A map indexes a doubly linked list of
// entries kept from most to least recently used, so every operation runs in
// O(1). Use NewMRU: the zero value has no capacity.
type MRU[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	order    list[K, V] // most recently used, the next victim, at the front
}

var _ Cache[int, int] = (*MRU[int, int])(nil)

// NewMRU returns an empty MRU cache holding at most capacity entries. It
// panics if capacity < 1.
func NewMRU[K comparable, V any](capacity int) *MRU[K, V] {
	checkCapacity(capacity)
	return &MRU[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *MRU[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *MRU[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and marks it as the most recently
// used. Get runs in O(1).
func (c *MRU[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.order.moveToFront(n)
	return n.value, true
}

// Put stores value for key and marks it as the most recently used. A new key
// first evicts the most recently used entry if the cache is full. Put runs in
// O(1).
func (c *MRU[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.order.moveToFront(n)
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		mru := c.order.front()
		c.order.remove(mru)
		delete(c.items, mru.key)
	}
	n := &node[K, V]{key: key, value: value}
	c.order.pushFront(n)
	c.items[key] = n
}

// Remove deletes key and reports whether it was present. Remove runs in O(1).
func (c *MRU[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.order.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *MRU[K, V]) Clear() {
	clear(c.items)
	c.order = list[K, V]{}
}

// String prints the entries from most to least recently used, the first one
// being the next victim, like map[3:c 1:a 2:b]. String runs in O(n).
func (c *MRU[K, V]) String() string { return container.String2(entries(&c.order)) }
