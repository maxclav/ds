package cache

import (
	"math"

	"github.com/maxclav/ds/container"
)

// SLRU is a segmented LRU cache (Karedla, Love and Wherry, 1994). A new
// entry enters a probationary segment; a hit moves it to the front of a
// protected segment, so only entries used at least twice are protected. When
// the protected segment outgrows its size, its least recently used entry is
// demoted to the front of probation for a second chance. When the cache is
// full, the least recently used probationary entry is evicted. Both segments
// are LRU lists, so every operation runs in O(1). Use NewSLRU or
// NewSLRUSize: the zero value has no capacity.
type SLRU[K comparable, V any] struct {
	capacity     int
	protectedCap int // maximum size of the protected segment
	items        map[K]*node[K, V]
	probation    list[K, V] // entries used once since they arrived, most recent first
	protected    list[K, V] // entries used at least twice, most recent first
}

var _ Cache[int, int] = (*SLRU[int, int])(nil)

// NewSLRU returns an empty SLRU cache holding at most capacity entries:
// about 20% of it for probation and 80% for the protected segment, at least
// 1 each. It panics if capacity < 2.
func NewSLRU[K comparable, V any](capacity int) *SLRU[K, V] {
	if capacity < 2 {
		panic("cache: SLRU capacity must be at least 2")
	}
	probationary := max(1, capacity/5)
	return NewSLRUSize[K, V](probationary, capacity-probationary)
}

// NewSLRUSize returns an empty SLRU cache holding at most probationary +
// protected entries, of which at most protected sit in the protected segment.
// Probation uses whatever room the protected segment leaves, at least
// probationary entries. It panics if either size is < 1 or if their sum
// overflows int.
func NewSLRUSize[K comparable, V any](probationary, protected int) *SLRU[K, V] {
	if probationary < 1 || protected < 1 {
		panic("cache: SLRU segment sizes must be at least 1")
	}
	if probationary > math.MaxInt-protected {
		panic("cache: SLRU capacity overflows int")
	}
	capacity := probationary + protected
	return &SLRU[K, V]{
		capacity:     capacity,
		protectedCap: protected,
		items:        make(map[K]*node[K, V]),
	}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *SLRU[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *SLRU[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and moves it to the front of the
// protected segment. Get runs in O(1).
func (c *SLRU[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.hit(n)
	return n.value, true
}

// Put stores value for key. An existing key counts as a hit and moves to the
// protected segment. A new key enters probation, first evicting the least
// recently used probationary entry if the cache is full. Put runs in O(1).
func (c *SLRU[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.hit(n)
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		// The protected segment is smaller than the cache, so a full cache
		// always has a probationary entry to evict.
		victim := c.probation.back()
		c.probation.remove(victim)
		delete(c.items, victim.key)
	}
	n := &node[K, V]{key: key, value: value}
	c.probation.pushFront(n)
	c.items[key] = n
}

// Remove deletes key and reports whether it was present. Remove runs in O(1).
func (c *SLRU[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	n.list.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *SLRU[K, V]) Clear() {
	clear(c.items)
	c.probation = list[K, V]{}
	c.protected = list[K, V]{}
}

// String prints the protected segment then the probationary one, each from
// most to least recently used, so the last entry is the next victim, like
// map[2:b 1:a 3:c]. String runs in O(n).
func (c *SLRU[K, V]) String() string {
	return container.String2(entries(&c.protected, &c.probation))
}

// hit moves n to the front of the protected segment and, if that overflows
// it, demotes the least recently used protected entry to probation.
func (c *SLRU[K, V]) hit(n *node[K, V]) {
	c.protected.moveToFront(n)
	if c.protected.len > c.protectedCap {
		c.probation.moveToFront(c.protected.back())
	}
}
