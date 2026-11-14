package cache

import "github.com/maxclav/ds/container"

// ARC is the adaptive replacement cache of Megiddo and Modha (FAST 2003). It
// balances recency and frequency with four LRU lists:
//
//   - T1 holds entries seen once recently, T2 entries seen at least twice.
//   - B1 and B2 are ghost lists: keys recently evicted from T1 and T2,
//     without their values.
//
// A target size p for T1 adapts to the workload: a ghost hit in B1 means T1
// was too small and grows p, one in B2 shrinks it. When the cache is full,
// it evicts from T1 if T1 is larger than p and from T2 otherwise, keeping the
// key in the matching ghost list. T1 plus T2 never exceed the capacity c and
// all four lists never exceed 2c. Every operation runs in O(1). Use NewARC:
// the zero value has no capacity.
type ARC[K comparable, V any] struct {
	capacity int
	p        int               // target size of T1, between 0 and capacity
	items    map[K]*node[K, V] // resident entries and ghost keys
	t1, t2   list[K, V]        // resident, most recently used first
	b1, b2   list[K, V]        // ghost keys, most recently evicted first
}

var _ Cache[int, int] = (*ARC[int, int])(nil)

// NewARC returns an empty ARC cache holding at most capacity entries. It
// panics if capacity < 1.
func NewARC[K comparable, V any](capacity int) *ARC[K, V] {
	checkCapacity(capacity)
	return &ARC[K, V]{capacity: capacity, items: make(map[K]*node[K, V])}
}

// Cap returns the maximum number of entries. Cap runs in O(1).
func (c *ARC[K, V]) Cap() int { return c.capacity }

// Len returns the number of entries, ghost keys excluded. Len runs in O(1).
func (c *ARC[K, V]) Len() int { return c.t1.len + c.t2.len }

// Get returns the value stored for key and moves it to the front of T2. A
// ghost key has no value, so Get reports it missing and adapts nothing: the
// Put that follows a miss does. Get runs in O(1).
func (c *ARC[K, V]) Get(key K) (value V, ok bool) {
	n, ok := c.items[key]
	if !ok || n.list == &c.b1 || n.list == &c.b2 {
		return value, false
	}
	c.t2.moveToFront(n)
	return n.value, true
}

// Put stores value for key, following the cases of the paper. A resident key
// moves to the front of T2. A ghost key adapts p, makes room and enters T2.
// A new key makes room and enters T1. Put runs in O(1).
func (c *ARC[K, V]) Put(key K, value V) {
	n, ok := c.items[key]
	if !ok {
		c.admit(key, value)
		return
	}
	switch n.list {
	case &c.b1: // Case II: T1 was too small
		c.p = min(c.capacity, c.p+max(1, c.b2.len/c.b1.len))
		c.replace(false)
	case &c.b2: // Case III: T2 was too small
		c.p = max(0, c.p-max(1, c.b1.len/c.b2.len))
		c.replace(true)
	}
	// Case I, a hit, and the end of cases II and III.
	n.value = value
	c.t2.moveToFront(n)
}

// Remove deletes key, forgetting it as a ghost key too, and reports whether
// it held a value. Remove runs in O(1).
func (c *ARC[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	resident := n.list == &c.t1 || n.list == &c.t2
	c.drop(n)
	return resident
}

// Clear removes every entry and ghost key and resets p. Clear runs in O(n).
func (c *ARC[K, V]) Clear() {
	clear(c.items)
	c.p = 0
	c.t1, c.t2 = list[K, V]{}, list[K, V]{}
	c.b1, c.b2 = list[K, V]{}, list[K, V]{}
}

// String prints T2 then T1, each from most to least recently used, like
// map[2:b 3:c 1:a]. Ghost keys are left out. String runs in O(n).
func (c *ARC[K, V]) String() string {
	return container.String2(entries(&c.t2, &c.t1))
}

// admit inserts a key found in no list (Case IV of the paper).
func (c *ARC[K, V]) admit(key K, value V) {
	checkCapacity(c.capacity) // the zero value has no capacity
	l1 := c.t1.len + c.b1.len
	switch {
	case l1 == c.capacity && c.t1.len < c.capacity: // Case IV.A, B1 is not empty
		c.drop(c.b1.back())
		c.replace(false)
	case l1 == c.capacity: // Case IV.A, T1 fills the cache and B1 is empty
		c.drop(c.t1.back())
	default: // Case IV.B
		if l1+c.t2.len+c.b2.len == 2*c.capacity {
			c.drop(c.b2.back())
		}
		c.replace(false)
	}
	n := &node[K, V]{key: key, value: value}
	c.t1.pushFront(n)
	c.items[key] = n
}

// replace evicts the least recently used entry of T1 or T2 into B1 or B2,
// the paper's REPLACE, where inB2 says whether the requested key is in B2.
// It does nothing while the cache has room, which only Remove can leave.
func (c *ARC[K, V]) replace(inB2 bool) {
	if c.Len() < c.capacity {
		return
	}
	var victim *node[K, V]
	ghosts := &c.b2
	if c.t1.len > 0 && (c.t1.len > c.p || (inB2 && c.t1.len == c.p)) {
		victim, ghosts = c.t1.back(), &c.b1
	} else {
		victim = c.t2.back()
	}
	var zero V
	victim.value = zero
	ghosts.moveToFront(victim)
}

// drop deletes n, resident or ghost, from its list and from the index.
func (c *ARC[K, V]) drop(n *node[K, V]) {
	n.list.remove(n)
	delete(c.items, n.key)
}
