package cache

import "github.com/maxclav/ds/container"

// Sieve is the SIEVE cache of Zhang et al. (NSDI 2024): a FIFO queue with
// one visited bit per entry and a hand. A hit only sets the visited bit, so
// it moves nothing. To evict, the hand walks from the tail (oldest) toward
// the head (newest), wrapping around, clears each visited bit it passes and
// evicts the first unvisited entry; it then stays there for the next
// eviction. New entries enter at the head, so entries the hand spared keep
// their place, unlike in a CLOCK cache. Use NewSieve: the zero value has no
// capacity.
type Sieve[K comparable, V any] struct {
	capacity int
	items    map[K]*node[K, V]
	queue    list[K, V]  // head (newest) at the front, tail (oldest) at the back
	hand     *node[K, V] // next node to examine; nil means start at the tail
}

var _ Cache[int, int] = (*Sieve[int, int])(nil)

// NewSieve returns an empty SIEVE cache holding at most capacity entries. It
// panics if capacity < 1.
func NewSieve[K comparable, V any](capacity int) *Sieve[K, V] {
	checkCapacity(capacity)
	return &Sieve[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *Sieve[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries. Len runs in O(1).
func (c *Sieve[K, V]) Len() int { return len(c.items) }

// Get returns the value stored for key and marks it visited. Get runs in
// O(1).
func (c *Sieve[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok {
		return value, false
	}
	n.visited = true
	return n.value, true
}

// Put stores value for key. An existing key is marked visited. A new key
// enters at the head, unvisited, after an eviction if the cache is full. Put
// runs in amortized O(1): the hand clears one visited bit per step, and only
// a hit sets one.
func (c *Sieve[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		n.visited = true
		return
	}
	if len(c.items) == c.capacity {
		checkCapacity(c.capacity) // the zero value has no capacity
		c.evict()
	}
	n := &node[K, V]{key: key, value: value}
	c.queue.pushFront(n)
	c.items[key] = n
}

// Remove deletes key, moving the hand on if it pointed there, and reports
// whether key was present. Remove runs in O(1).
func (c *Sieve[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	if c.hand == n {
		c.hand = c.queue.before(n)
	}
	c.queue.remove(n)
	delete(c.items, key)
	return true
}

// Clear removes every entry. Clear runs in O(n).
func (c *Sieve[K, V]) Clear() {
	clear(c.items)
	c.queue = list[K, V]{}
	c.hand = nil
}

// String prints the queue from head (newest) to tail (oldest), like
// map[3:c 2:b 1:a]. String runs in O(n).
func (c *Sieve[K, V]) String() string { return container.String2(entries(&c.queue)) }

// evict moves the hand to the first unvisited entry, clearing visited bits
// on the way, and evicts it.
func (c *Sieve[K, V]) evict() {
	n := c.hand
	if n == nil {
		n = c.queue.back()
	}
	for n.visited {
		n.visited = false
		if n = c.queue.before(n); n == nil {
			n = c.queue.back()
		}
	}
	c.hand = c.queue.before(n)
	c.queue.remove(n)
	delete(c.items, n.key)
}
