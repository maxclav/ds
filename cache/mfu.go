package cache

import "github.com/maxclav/ds/container"

// MFU is a most frequently used cache: when full, it evicts the entry used
// the most times, and among those the most recently used. It suits workloads
// where an entry used a lot is done with. Entries live in the same frequency
// buckets as LFU, and the cache tracks the largest frequency. Deleting the
// last entry used that often walks down to the next frequency in use, one
// step per earlier use at most, so Put and Remove run in amortized O(1). Use
// NewMFU: the zero value has no capacity.
type MFU[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	buckets  buckets[K, V]
	maxFreq  int // largest use count, 0 when the cache is empty
}

var _ Cache[int, int] = (*MFU[int, int])(nil)

// NewMFU returns an empty MFU cache holding at most capacity entries. It
// panics if capacity < 1.
func NewMFU[K comparable, V any](capacity int) *MFU[K, V] {
	checkCapacity(capacity)
	return &MFU[K, V]{
		capacity: capacity,
		items:    make(map[K]*node[K, V]),
		buckets:  make(buckets[K, V]),
	}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *MFU[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *MFU[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and counts one more use of it. Get
// runs in O(1).
func (c *MFU[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.touch(n)
	return n.value, true
}

// Put stores value for key and counts one more use of it. A new key first
// evicts the most frequently used entry, the most recently used among ties,
// if the cache is full. Put runs in amortized O(1) (see MFU).
func (c *MFU[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.touch(n)
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		c.drop(c.buckets[c.maxFreq].front())
	}
	n := &node[K, V]{key: key, value: value, freq: 1}
	c.buckets.link(n)
	c.items[key] = n
	c.maxFreq = max(c.maxFreq, 1)
}

// Remove deletes key, without counting a use, and reports whether it was
// present. Remove runs in amortized O(1) (see MFU).
func (c *MFU[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.drop(n)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *MFU[K, V]) Clear() {
	clear(c.items)
	clear(c.buckets)
	c.maxFreq = 0
}

// String prints the entries from most to least frequently used, ties from
// most to least recently used, so the first one is the next victim, like
// map[1:a 3:c 2:b]. String runs in O(n + f log f) for f distinct frequencies.
func (c *MFU[K, V]) String() string {
	return container.String2(entries(c.buckets.byFreq()...))
}

// touch counts one more use of n: it moves n to the front of the next bucket.
func (c *MFU[K, V]) touch(n *node[K, V]) {
	c.buckets.unlink(n)
	n.freq++
	c.buckets.link(n)
	c.maxFreq = max(c.maxFreq, n.freq)
}

// drop deletes n, then lowers maxFreq past the buckets that are now empty.
// That walk is amortized O(1): maxFreq rises by at most 1 per Get or Put and
// each step of the walk lowers it by 1.
func (c *MFU[K, V]) drop(n *node[K, V]) {
	c.buckets.unlink(n)
	delete(c.items, n.key)
	for c.maxFreq > 0 && c.buckets[c.maxFreq] == nil {
		c.maxFreq--
	}
}
