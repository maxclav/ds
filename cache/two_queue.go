package cache

import "github.com/maxclav/ds/container"

// TwoQueue is the full 2Q cache of Johnson and Shasha (VLDB 1994). It keeps
// one-time entries from flushing the hot ones with three lists:
//
//   - A1in, a FIFO queue (about 25% of the capacity) where new keys enter. A
//     hit there is taken as a correlated reference and does not move it.
//   - A1out, a FIFO of ghost keys (about 50% of the capacity) evicted from
//     A1in, kept without their values.
//   - Am, an LRU list of the hot entries: a key that comes back while it is
//     still in A1out was used again after a while, so Put admits it to Am.
//
// When the cache is full, it evicts the oldest entry of A1in, remembering its
// key in A1out, if A1in is over its share; otherwise the least recently used
// entry of Am, which it forgets. Only A1in and Am hold values and count
// toward the capacity. Every operation runs in O(1). Use NewTwoQueue: the
// zero value has no capacity.
type TwoQueue[K comparable, V any] struct {
	capacity int
	kin      int               // A1in share of the capacity
	kout     int               // maximum number of ghost keys in A1out
	items    map[K]*node[K, V] // resident entries and ghost keys
	a1in     list[K, V]        // newest first
	a1out    list[K, V]        // ghost keys, newest first
	am       list[K, V]        // most recently used first
}

var _ Cache[int, int] = (*TwoQueue[int, int])(nil)

// NewTwoQueue returns an empty 2Q cache holding at most capacity entries,
// with A1in sized at capacity/4 and A1out at capacity/2 (at least 1 each). It
// panics if capacity < 1.
func NewTwoQueue[K comparable, V any](capacity int) *TwoQueue[K, V] {
	checkCapacity(capacity)
	return &TwoQueue[K, V]{
		capacity: capacity,
		kin:      max(1, capacity/4),
		kout:     max(1, capacity/2),
		items:    make(map[K]*node[K, V]),
	}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *TwoQueue[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries, ghost keys excluded. Len runs in O(1).
func (c *TwoQueue[K, V]) Len() int { return c.a1in.len + c.am.len }

// Get returns the value stored for key. A hit in Am moves the entry to the
// front of Am; a hit in A1in changes nothing. A ghost key has no value, so
// Get reports it missing. Get runs in O(1).
func (c *TwoQueue[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok || n.list == &c.a1out {
		return value, false
	}
	if n.list == &c.am {
		c.am.moveToFront(n)
	}
	return n.value, true
}

// Put stores value for key. An existing entry is updated and treated as a hit
// (see Get). A ghost key in A1out is admitted to the front of Am, any other
// new key to the front of A1in, after making room if the cache is full. Put
// runs in O(1).
func (c *TwoQueue[K, V]) Put(key K, value V) {
	n, ok := c.items[key]
	switch {
	case !ok:
		c.reclaim()
		n = &node[K, V]{key: key, value: value}
		c.a1in.pushFront(n)
		c.items[key] = n
	case n.list == &c.a1out:
		c.a1out.remove(n) // before reclaim, which may trim A1out
		c.reclaim()
		n.value = value
		c.am.pushFront(n)
	case n.list == &c.am:
		n.value = value
		c.am.moveToFront(n)
	default: // in A1in: a correlated reference
		n.value = value
	}
}

// Remove deletes key, forgetting it as a ghost key too, and reports whether
// it held a value. Remove runs in O(1).
func (c *TwoQueue[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	resident := n.list != &c.a1out
	n.list.remove(n)
	delete(c.items, key)
	return resident
}

// Clear removes every entry and ghost key. Clear runs in O(n).
func (c *TwoQueue[K, V]) Clear() {
	clear(c.items)
	c.a1in = list[K, V]{}
	c.a1out = list[K, V]{}
	c.am = list[K, V]{}
}

// String prints Am from most to least recently used, then A1in from newest
// to oldest, like map[2:b 3:c 1:a]. Ghost keys are left out. String runs in
// O(n).
func (c *TwoQueue[K, V]) String() string {
	return container.String2(entries(&c.am, &c.a1in))
}

// reclaim frees a slot if the cache is full (reclaimfor in the paper).
func (c *TwoQueue[K, V]) reclaim() {
	if c.Len() < c.capacity {
		return
	}
	checkCapacity(c.capacity) // the zero value has no capacity
	// Am is empty only when A1in holds the whole cache, which stays within
	// kin when the capacity is 1.
	if c.a1in.len > c.kin || c.am.len == 0 {
		y := c.a1in.back()
		var zero V
		y.value = zero
		c.a1out.moveToFront(y)
		if c.a1out.len > c.kout {
			z := c.a1out.back()
			c.a1out.remove(z)
			delete(c.items, z.key)
		}
		return
	}
	y := c.am.back()
	c.am.remove(y)
	delete(c.items, y.key)
}
