package cache

import (
	"maps"
	"slices"

	"github.com/maxclav/ds/container"
)

// LFU is a least frequently used cache (LeetCode 460): when full, it evicts
// the entry used the fewest times, and among those the least recently used.
// Entries live in frequency buckets: bucket f lists the entries used f times,
// most recent first. A use moves an entry to the front of the next bucket and
// the cache tracks the smallest frequency, so every operation runs in O(1).
// Use NewLFU: the zero value has no capacity.
type LFU[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	buckets  buckets[K, V]
	// minFreq is the smallest use count. Remove can leave it too small, but
	// only while the cache has room: the next new key, the only way to fill
	// the cache again, resets it to 1. So it is exact whenever Put evicts.
	minFreq int
}

var _ Cache[int, int] = (*LFU[int, int])(nil)

// NewLFU returns an empty LFU cache holding at most capacity entries. It
// panics if capacity < 1.
func NewLFU[K comparable, V any](capacity int) *LFU[K, V] {
	checkCapacity(capacity)
	return &LFU[K, V]{
		capacity: capacity,
		items:    make(map[K]*node[K, V]),
		buckets:  make(buckets[K, V]),
	}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *LFU[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *LFU[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and counts one more use of it. Get
// runs in O(1).
func (c *LFU[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.touch(n)
	return n.value, true
}

// Put stores value for key and counts one more use of it. A new key first
// evicts the least frequently used entry, the least recently used among
// ties, if the cache is full. Put runs in O(1).
func (c *LFU[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.touch(n)
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		victim := c.buckets[c.minFreq].back()
		c.buckets.unlink(victim)
		delete(c.items, victim.key)
	}
	n := &node[K, V]{key: key, value: value, freq: 1}
	c.buckets.link(n)
	c.items[key] = n
	c.minFreq = 1
}

// Remove deletes key, without counting a use, and reports whether it was
// present. Remove runs in O(1).
func (c *LFU[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	c.buckets.unlink(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *LFU[K, V]) Clear() {
	clear(c.items)
	clear(c.buckets)
	c.minFreq = 0
}

// String prints the entries from most to least frequently used, ties from
// most to least recently used, so the last one is the next victim, like
// map[1:a 3:c 2:b]. String runs in O(n + f log f) for f distinct frequencies.
func (c *LFU[K, V]) String() string {
	return container.String2(entries(c.buckets.byFreq()...))
}

// touch counts one more use of n: it moves n to the front of the next bucket.
func (c *LFU[K, V]) touch(n *node[K, V]) {
	if c.buckets.unlink(n) && n.freq == c.minFreq {
		c.minFreq++
	}
	n.freq++
	c.buckets.link(n)
}

// buckets groups entries by use count, the way LFU and MFU need: buckets[f]
// lists the entries used f times, most recent first. It never keeps an empty
// list.
type buckets[K comparable, V any] map[int]*list[K, V]

// link pushes n to the front of the bucket for n.freq.
func (b buckets[K, V]) link(n *node[K, V]) {
	l, ok := b[n.freq]
	if !ok {
		l = new(list[K, V])
		b[n.freq] = l
	}
	l.pushFront(n)
}

// unlink removes n from its bucket and reports whether that emptied the
// bucket, which it then drops.
func (b buckets[K, V]) unlink(n *node[K, V]) bool {
	l := n.list
	l.remove(n)
	if l.len > 0 {
		return false
	}
	delete(b, n.freq)
	return true
}

// byFreq returns the buckets from the highest use count to the lowest.
func (b buckets[K, V]) byFreq() []*list[K, V] {
	freqs := slices.Sorted(maps.Keys(b))
	slices.Reverse(freqs)
	lists := make([]*list[K, V], len(freqs))
	for i, f := range freqs {
		lists[i] = b[f]
	}
	return lists
}
