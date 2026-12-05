package maps

import (
	"hash/maphash"
	"iter"
	"math/bits"
	"slices"

	"github.com/maxclav/ds/container"
)

const (
	hamtBits  = 5             // hash bits consumed per level
	hamtWidth = 1 << hamtBits // branches per node
	hamtMask  = hamtWidth - 1
)

// HAMT is Bagwell's hash array mapped trie, a persistent hash map. The
// 64-bit hash of a key is read 5 bits at a time from the low end, and each
// 5-bit chunk picks one of the 32 branches of a node, from the root down,
// so the trie is at most 13 levels deep. A node stores only its occupied
// branches: bit i of a uint32 bitmap says whether branch i is present, and
// its slot sits at index popcount(bitmap & (1<<i - 1)) of a dense slice
// (math/bits.OnesCount32). A slot holds either a child node or a leaf. A
// leaf holds one entry, or, when several keys share the whole 64-bit hash
// and no extra level could tell them apart, a list of them: a collision
// node. The trie stays compact: a node that is left with a single leaf
// hands it back to its parent.
//
// Nodes are never modified once built. Put and Remove copy the nodes on
// the path from the root to the leaf they change (path copying) and share
// every other node with the previous version, so Clone is O(1): the clone
// and the original share their nodes, and neither ever sees the other's
// later changes. Use a HAMT rather than a HashMap when you need cheap
// snapshots: an undo history, or a clone handed to a reader (even on
// another goroutine) while the writer moves on. A HashMap is faster when
// you do not.
//
// The standard library has no equivalent; Clojure's PersistentHashMap and
// Scala's immutable HashMap are HAMTs.
//
// The zero value is not usable: create a HAMT with NewHAMT or NewHAMTFunc.
type HAMT[K, V any] struct {
	root  *hamtNode[K, V] // nil when empty
	size  int
	hash  func(K) uint64 // seeded hash, chosen by the constructor
	equal func(a, b K) bool
}

// hamtNode is a bitmap-indexed node: slots holds the occupied branches in
// branch order, one per bit set in bitmap.
type hamtNode[K, V any] struct {
	bitmap uint32
	slots  []hamtSlot[K, V]
}

// hamtSlot is a child node (child != nil) or a leaf: one entry, or a
// collision node of several entries whose keys all have hash.
type hamtSlot[K, V any] struct {
	child   *hamtNode[K, V]
	hash    uint64
	entries []hamtEntry[K, V]
}

type hamtEntry[K, V any] struct {
	key   K
	value V
}

var _ Map[int, string] = (*HAMT[int, string])(nil)

// NewHAMT returns an empty HAMT that compares keys with == and hashes them
// with maphash.Comparable.
func NewHAMT[K comparable, V any]() *HAMT[K, V] {
	return &HAMT[K, V]{hash: comparableHash[K](), equal: equalOf[K]}
}

// NewHAMTFunc returns an empty HAMT whose keys are hashed and compared by
// hasher. It panics if hasher is nil.
func NewHAMTFunc[K, V any](hasher maphash.Hasher[K]) *HAMT[K, V] {
	mustHasher(hasher)
	return &HAMT[K, V]{hash: hasherHash(hasher), equal: hasher.Equal}
}

// Clone returns a copy of m that shares all of m's nodes. Later changes to
// either map copy the nodes they touch, so neither sees the other's
// changes. Clone runs in O(1).
func (m *HAMT[K, V]) Clone() *HAMT[K, V] {
	c := *m
	return &c
}

// Len returns the number of entries. Len runs in O(1).
func (m *HAMT[K, V]) Len() int { return m.size }

// Clear removes every entry. Clones keep theirs. Clear runs in O(1).
func (m *HAMT[K, V]) Clear() {
	m.root = nil
	m.size = 0
}

// String formats the entries like a map, in unspecified order:
// map[a:1 b:2]. String runs in O(n).
func (m *HAMT[K, V]) String() string { return container.String2(m.All()) }

// Put sets the value for key. If an equal key is already present, only its
// value changes: the key stored first is kept. Put runs in O(log n)
// expected time (at most 13 levels), copying one node of up to 32 slots
// per level; keys that share their whole hash cost O(k) more for k such
// keys.
func (m *HAMT[K, V]) Put(key K, value V) {
	m.put(m.hash(key), key, value)
}

// Get returns the value for key, or the zero value and false if key is
// absent. Get runs in O(log n) expected time, and never more than 13
// levels.
func (m *HAMT[K, V]) Get(key K) (value V, ok bool) {
	if m.size == 0 {
		return value, false
	}
	return m.get(m.hash(key), key)
}

// Contains reports whether key is present. Contains runs in O(log n)
// expected time.
func (m *HAMT[K, V]) Contains(key K) bool {
	_, ok := m.Get(key)
	return ok
}

// Remove deletes key and reports whether it was present. Remove runs in
// O(log n) expected time, copying the path it changes.
func (m *HAMT[K, V]) Remove(key K) bool {
	if m.size == 0 {
		return false
	}
	return m.remove(m.hash(key), key)
}

// All yields every entry in unspecified order. It walks the map as it was
// when the loop started: changes made during the loop are not seen. A full
// walk runs in O(n).
func (m *HAMT[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		m.root.all(yield)
	}
}

func (n *hamtNode[K, V]) all(yield func(K, V) bool) bool {
	if n == nil {
		return true
	}
	for _, s := range n.slots {
		if s.child != nil {
			if !s.child.all(yield) {
				return false
			}
			continue
		}
		for _, e := range s.entries {
			if !yield(e.key, e.value) {
				return false
			}
		}
	}
	return true
}

// locate returns the bitmap bit of the branch that hash takes at shift, and
// the index its slot has, or would have, in n.slots.
func (n *hamtNode[K, V]) locate(hash uint64, shift uint) (bit uint32, pos int) {
	bit = 1 << ((hash >> shift) & hamtMask)
	return bit, bits.OnesCount32(n.bitmap & (bit - 1))
}

// find returns the index of key's entry in leaf s, or -1.
func (m *HAMT[K, V]) find(s *hamtSlot[K, V], hash uint64, key K) int {
	if s.hash != hash {
		return -1
	}
	for i, e := range s.entries {
		if m.equal(e.key, key) {
			return i
		}
	}
	return -1
}

func (m *HAMT[K, V]) get(hash uint64, key K) (value V, ok bool) {
	n := m.root
	for shift := uint(0); n != nil; shift += hamtBits {
		bit, pos := n.locate(hash, shift)
		if n.bitmap&bit == 0 {
			break
		}
		s := &n.slots[pos]
		if s.child == nil {
			if i := m.find(s, hash, key); i >= 0 {
				return s.entries[i].value, true
			}
			break
		}
		n = s.child
	}
	return value, false
}

func (m *HAMT[K, V]) put(hash uint64, key K, value V) {
	root := m.root
	if root == nil {
		root = &hamtNode[K, V]{}
	}
	root, added := m.insert(root, 0, hash, key, value)
	m.root = root
	if added {
		m.size++
	}
}

// insert returns a copy of n, the node at shift, with key set to value, and
// reports whether key is new.
func (m *HAMT[K, V]) insert(n *hamtNode[K, V], shift uint, hash uint64, key K, value V) (*hamtNode[K, V], bool) {
	bit, pos := n.locate(hash, shift)
	if n.bitmap&bit == 0 { // free branch: the new leaf goes there
		slots := slices.Concat(n.slots[:pos], []hamtSlot[K, V]{newLeaf(hash, key, value)}, n.slots[pos:])
		return &hamtNode[K, V]{bitmap: n.bitmap | bit, slots: slots}, true
	}
	s := n.slots[pos] // a copy: changing it leaves n alone
	if s.child != nil {
		child, added := m.insert(s.child, shift+hamtBits, hash, key, value)
		s.child = child
		return n.withSlot(pos, s), added
	}
	if i := m.find(&s, hash, key); i >= 0 { // same key: new value
		s.entries = slices.Clone(s.entries)
		s.entries[i].value = value
		return n.withSlot(pos, s), false
	}
	if s.hash == hash { // another key with the same 64-bit hash: a collision node
		s.entries = slices.Concat(s.entries, []hamtEntry[K, V]{{key, value}})
		return n.withSlot(pos, s), true
	}
	// Two leaves with different hashes want the same branch: push both
	// down into a new sub-trie.
	return n.withSlot(pos, hamtSlot[K, V]{child: split(s, newLeaf(hash, key, value), shift+hamtBits)}), true
}

func newLeaf[K, V any](hash uint64, key K, value V) hamtSlot[K, V] {
	return hamtSlot[K, V]{hash: hash, entries: []hamtEntry[K, V]{{key, value}}}
}

// split returns the node at shift holding leaves a and b, whose hashes
// differ. While their 5-bit chunks agree, it adds a node with a single
// child; the hashes differ somewhere, so it stops by the last level.
func split[K, V any](a, b hamtSlot[K, V], shift uint) *hamtNode[K, V] {
	ia, ib := (a.hash>>shift)&hamtMask, (b.hash>>shift)&hamtMask
	if ia == ib {
		return &hamtNode[K, V]{bitmap: 1 << ia, slots: []hamtSlot[K, V]{{child: split(a, b, shift+hamtBits)}}}
	}
	if ia > ib {
		a, b = b, a
	}
	return &hamtNode[K, V]{bitmap: 1<<ia | 1<<ib, slots: []hamtSlot[K, V]{a, b}}
}

// withSlot returns a copy of n with slot pos replaced by s.
func (n *hamtNode[K, V]) withSlot(pos int, s hamtSlot[K, V]) *hamtNode[K, V] {
	slots := slices.Clone(n.slots)
	slots[pos] = s
	return &hamtNode[K, V]{bitmap: n.bitmap, slots: slots}
}

// without returns a copy of n without branch bit, whose slot is at pos, or
// nil if nothing is left.
func (n *hamtNode[K, V]) without(bit uint32, pos int) *hamtNode[K, V] {
	if len(n.slots) == 1 {
		return nil
	}
	return &hamtNode[K, V]{bitmap: n.bitmap &^ bit, slots: slices.Concat(n.slots[:pos], n.slots[pos+1:])}
}

func (m *HAMT[K, V]) remove(hash uint64, key K) bool {
	if m.root == nil {
		return false
	}
	root, removed := m.delete(m.root, 0, hash, key)
	if removed {
		m.root = root
		m.size--
	}
	return removed
}

// delete returns a copy of n, the node at shift, without key, or nil if
// that leaves n empty, and reports whether key was present. When key is
// absent it returns n itself.
func (m *HAMT[K, V]) delete(n *hamtNode[K, V], shift uint, hash uint64, key K) (*hamtNode[K, V], bool) {
	bit, pos := n.locate(hash, shift)
	if n.bitmap&bit == 0 {
		return n, false
	}
	s := n.slots[pos]
	if s.child != nil {
		child, removed := m.delete(s.child, shift+hamtBits, hash, key)
		switch {
		case !removed:
			return n, false
		case child == nil:
			return n.without(bit, pos), true
		case len(child.slots) == 1 && child.slots[0].child == nil:
			// The child is down to a single leaf: pull it up into n, so
			// every node below the root holds at least two entries.
			return n.withSlot(pos, child.slots[0]), true
		}
		s.child = child
		return n.withSlot(pos, s), true
	}
	i := m.find(&s, hash, key)
	switch {
	case i < 0:
		return n, false
	case len(s.entries) == 1:
		return n.without(bit, pos), true
	}
	s.entries = slices.Concat(s.entries[:i], s.entries[i+1:])
	return n.withSlot(pos, s), true
}
