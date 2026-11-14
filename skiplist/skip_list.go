package skiplist

import (
	"cmp"
	"iter"
	"math/bits"
	"math/rand/v2"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// maxLevel caps the number of levels. With p = 1/4, 32 levels are enough
// for 4^32 = 2^64 keys.
const maxLevel = 32

// SkipList is William Pugh's skip list (1990) used as an ordered map, with
// the span widths of the indexable skip list behind Redis sorted sets.
//
// Every key sits in a sorted linked list: level 0. Each node is also on
// level 1 with probability 1/4, on level 2 with probability 1/16, and so on
// up to 32 levels, so every level is an express lane over the one below,
// skipping about 4 nodes per link. A search starts at the top level of a
// head sentinel, moves right while the next key is smaller and drops one
// level when it would overshoot. Put, Get and Remove take expected
// O(log n) steps, and nothing ever needs rebalancing.
//
// Each link also stores its span: how many level-0 steps it covers. Adding
// up the spans along a search path gives the rank of a key, so Rank and
// Select run in expected O(log n) too. Like in Redis, level 0 also links
// every node back to its predecessor, for an O(1) Max and for Backward.
//
// The levels come from a math/rand/v2 PCG with a fixed seed, like LevelDB's
// skip list: runs are reproducible, and the expected bounds hold for any
// sequence of keys that is not chosen by looking at the levels.
//
// The standard library has no sorted map; Java's ConcurrentSkipListMap and
// Redis sorted sets are skip lists.
//
// The zero value is not usable: create a SkipList with NewSkipList or
// NewSkipListFunc.
type SkipList[K, V any] struct {
	head    *node[K, V] // sentinel with maxLevel links and no key, rank 0
	tail    *node[K, V] // last node of level 0, nil when the list is empty
	height  int         // levels in use: head.levels[i].next is nil for i >= height
	length  int
	compare func(a, b K) int
	rng     rand.PCG
}

var _ maps.Map[int, int] = (*SkipList[int, int])(nil)

// node holds one entry. Its rank is its position in level 0, from 1.
type node[K, V any] struct {
	key    K
	value  V
	prev   *node[K, V]  // predecessor on level 0, nil for the first node
	levels []link[K, V] // one link per level the node is on
}

// link points to the next node on one level. span is the number of level-0
// steps it covers: the rank of next minus the rank of the node, or, when
// next is nil, the number of nodes after it.
type link[K, V any] struct {
	next *node[K, V]
	span int
}

// NewSkipList returns an empty SkipList ordered by cmp.Compare.
func NewSkipList[K cmp.Ordered, V any]() *SkipList[K, V] {
	return NewSkipListFunc[K, V](cmp.Compare[K])
}

// NewSkipListFunc returns an empty SkipList ordered by compare, which
// returns a negative number, zero or a positive number like cmp.Compare.
// Keys that compare equal are the same key.
func NewSkipListFunc[K, V any](compare func(a, b K) int) *SkipList[K, V] {
	if compare == nil {
		panic("skiplist: nil compare function")
	}
	l := &SkipList[K, V]{
		head:    &node[K, V]{levels: make([]link[K, V], maxLevel)},
		height:  1,
		compare: compare,
	}
	l.rng.Seed(1, 2)
	return l
}

// Len returns the number of entries. Len runs in O(1).
func (l *SkipList[K, V]) Len() int { return l.length }

// Clear removes every entry. Clear runs in O(1).
func (l *SkipList[K, V]) Clear() {
	clear(l.head.levels)
	l.tail = nil
	l.height = 1
	l.length = 0
}

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (l *SkipList[K, V]) String() string { return container.String2(l.All()) }

// randomLevel returns how many levels a new node is on: 1, plus 1 for each
// pair of trailing zero bits of a random word, which is a coin with
// probability 1/4. It never exceeds maxLevel.
func (l *SkipList[K, V]) randomLevel() int {
	return min(bits.TrailingZeros64(l.rng.Uint64())/2+1, maxLevel)
}

// search walks from the top level of the head down to level 0, moving right
// while the next key is less than key. It returns the last node whose key
// is less than key (the head if there is none) and its rank, which is the
// number of keys less than key. If update is not nil, update[i] receives
// the last node visited on level i; if rank is not nil, rank[i] receives
// that node's rank.
func (l *SkipList[K, V]) search(key K, update *[maxLevel]*node[K, V], rank *[maxLevel]int) (*node[K, V], int) {
	x, r := l.head, 0
	for i := l.height - 1; i >= 0; i-- {
		for next := x.levels[i].next; next != nil && l.compare(next.key, key) < 0; next = x.levels[i].next {
			r += x.levels[i].span
			x = next
		}
		if update != nil {
			update[i] = x
		}
		if rank != nil {
			rank[i] = r
		}
	}
	return x, r
}

// find returns the node holding key, or nil.
func (l *SkipList[K, V]) find(key K) *node[K, V] {
	x, _ := l.search(key, nil, nil)
	if n := x.levels[0].next; n != nil && l.compare(n.key, key) == 0 {
		return n
	}
	return nil
}

// entry returns the key and value of x, or ok false if x is nil or the
// head.
func (l *SkipList[K, V]) entry(x *node[K, V]) (key K, value V, ok bool) {
	if x == nil || x == l.head {
		return key, value, false
	}
	return x.key, x.value, true
}

// Put sets the value for key. If an equal key is already present, only its
// value changes: the key stored first is kept. Put runs in expected
// O(log n).
func (l *SkipList[K, V]) Put(key K, value V) {
	var update [maxLevel]*node[K, V]
	var rank [maxLevel]int
	x, _ := l.search(key, &update, &rank)
	if n := x.levels[0].next; n != nil && l.compare(n.key, key) == 0 {
		n.value = value
		return
	}

	h := l.randomLevel()
	for i := l.height; i < h; i++ {
		// A level coming into use starts at the head, whose link there
		// spans the whole list (rank[i] is already 0).
		update[i] = l.head
		l.head.levels[i].span = l.length
	}
	l.height = max(l.height, h)

	// n goes right after update[0], so its rank is rank[0]+1, and it splits
	// the link of update[i] on each of its levels in two.
	n := &node[K, V]{key: key, value: value, levels: make([]link[K, V], h)}
	for i := range h {
		before := &update[i].levels[i]
		gap := rank[0] - rank[i] // level-0 steps from update[i] to update[0]
		n.levels[i] = link[K, V]{next: before.next, span: before.span - gap}
		*before = link[K, V]{next: n, span: gap + 1}
	}
	for i := h; i < l.height; i++ {
		update[i].levels[i].span++ // the links above n now cover one more node
	}

	if update[0] != l.head {
		n.prev = update[0]
	}
	if next := n.levels[0].next; next != nil {
		next.prev = n
	} else {
		l.tail = n
	}
	l.length++
}

// Get returns the value for key, or the zero value and false if key is
// absent. Get runs in expected O(log n).
func (l *SkipList[K, V]) Get(key K) (value V, ok bool) {
	if n := l.find(key); n != nil {
		return n.value, true
	}
	return value, false
}

// Contains reports whether key is present. Contains runs in expected
// O(log n).
func (l *SkipList[K, V]) Contains(key K) bool { return l.find(key) != nil }

// Remove deletes key and reports whether it was present. Remove runs in
// expected O(log n).
func (l *SkipList[K, V]) Remove(key K) bool {
	var update [maxLevel]*node[K, V]
	x, _ := l.search(key, &update, nil)
	n := x.levels[0].next
	if n == nil || l.compare(n.key, key) != 0 {
		return false
	}
	for i := range l.height {
		before := &update[i].levels[i]
		if before.next == n {
			// Bypass n: the link now covers both of the links it joins,
			// minus the step that landed on n.
			before.next = n.levels[i].next
			before.span += n.levels[i].span - 1
		} else {
			before.span-- // the link passes over n
		}
	}
	if next := n.levels[0].next; next != nil {
		next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	for l.height > 1 && l.head.levels[l.height-1].next == nil {
		l.height--
	}
	l.length--
	return true
}

// All yields every entry in increasing key order. Removing the key just
// yielded is safe; any other change during the loop has unspecified
// results. A full walk runs in O(n).
func (l *SkipList[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for x := l.head.levels[0].next; x != nil; {
			next := x.levels[0].next
			if !yield(x.key, x.value) {
				return
			}
			x = next
		}
	}
}

// Backward yields every entry in decreasing key order, following the
// backward pointers of level 0, with the same rules as All. A full walk
// runs in O(n).
func (l *SkipList[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for x := l.tail; x != nil; {
			prev := x.prev
			if !yield(x.key, x.value) {
				return
			}
			x = prev
		}
	}
}

// Min returns the smallest key and its value, or ok false if the list is
// empty. Min runs in O(1).
func (l *SkipList[K, V]) Min() (key K, value V, ok bool) {
	return l.entry(l.head.levels[0].next)
}

// Max returns the largest key and its value, or ok false if the list is
// empty. Max runs in O(1).
func (l *SkipList[K, V]) Max() (key K, value V, ok bool) { return l.entry(l.tail) }

// Floor returns the largest key less than or equal to key, with its value,
// or ok false if there is none. Floor runs in expected O(log n).
func (l *SkipList[K, V]) Floor(key K) (k K, value V, ok bool) {
	x, _ := l.search(key, nil, nil)
	if n := x.levels[0].next; n != nil && l.compare(n.key, key) == 0 {
		x = n
	}
	return l.entry(x)
}

// Ceiling returns the smallest key greater than or equal to key, with its
// value, or ok false if there is none. Ceiling runs in expected O(log n).
func (l *SkipList[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	x, _ := l.search(key, nil, nil)
	return l.entry(x.levels[0].next)
}

// Rank returns the number of keys strictly less than key, whether or not
// key is present. It adds up the spans of the links a search follows.
// Rank runs in expected O(log n).
func (l *SkipList[K, V]) Rank(key K) int {
	_, r := l.search(key, nil, nil)
	return r
}

// Select returns the key of rank i (the i-th smallest, from 0) with its
// value, or ok false if i is outside [0, Len()). It follows every link whose
// span does not overshoot position i+1. Select runs in expected O(log n).
func (l *SkipList[K, V]) Select(i int) (key K, value V, ok bool) {
	if i < 0 || i >= l.length {
		return key, value, false
	}
	x, r := l.head, 0
	for lv := l.height - 1; lv >= 0; lv-- {
		for x.levels[lv].next != nil && r+x.levels[lv].span <= i+1 {
			r += x.levels[lv].span
			x = x.levels[lv].next
		}
	}
	return x.key, x.value, true
}
