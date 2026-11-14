package searchtree

import (
	"cmp"
	"iter"
	"math/rand/v2"

	"github.com/maxclav/ds/container"
)

// Treap is a randomized binary search tree (Seidel and Aragon, 1989): the
// keys are in binary search tree order and random priorities, drawn from
// math/rand/v2, are in max-heap order. The shape is the one a plain BST
// would get by inserting the keys in decreasing priority order, a random
// order, so the expected height is O(log n) whatever the input.
//
// This treap is split and merge based: Insert splits the tree around the
// new key and merges the pieces back with the new node in the middle, and
// Delete merges the two subtrees of the removed node. Each node also stores
// the size of its subtree for Rank and Select.
//
// The zero value is not usable: create a Treap with NewTreap or
// NewTreapFunc.
type Treap[K, V any] struct {
	root    *treapNode[K, V]
	compare func(a, b K) int
}

type treapNode[K, V any] struct {
	key         K
	value       V
	left, right *treapNode[K, V]
	priority    uint64 // no smaller than the priorities of the children
	size        int    // nodes in the subtree rooted here
}

var _ SearchTree[int, string] = (*Treap[int, string])(nil)

// NewTreap returns an empty Treap ordered by cmp.Compare.
func NewTreap[K cmp.Ordered, V any]() *Treap[K, V] {
	return NewTreapFunc[K, V](cmp.Compare[K])
}

// NewTreapFunc returns an empty Treap ordered by compare, which returns a
// negative number, zero or a positive number like cmp.Compare.
func NewTreapFunc[K, V any](compare func(a, b K) int) *Treap[K, V] {
	mustCompare(compare)
	return &Treap[K, V]{compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *Treap[K, V]) Len() int { return t.root.count() }

// Clear removes every entry. Clear runs in O(1).
func (t *Treap[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *Treap[K, V]) String() string { return container.String2(t.All()) }

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in expected O(log n).
func (t *Treap[K, V]) Insert(key K, value V) {
	for n := t.root; n != nil; {
		switch c := t.compare(key, n.key); {
		case c < 0:
			n = n.left
		case c > 0:
			n = n.right
		default:
			n.value = value
			return
		}
	}
	less, greater := t.split(t.root, key)
	n := &treapNode[K, V]{key: key, value: value, priority: rand.Uint64(), size: 1}
	t.root = merge(merge(less, n), greater)
}

// Delete removes key and reports whether it was present. The removed node is
// replaced by the merge of its two subtrees. Delete runs in expected
// O(log n).
func (t *Treap[K, V]) Delete(key K) bool {
	var ok bool
	t.root, ok = t.delete(t.root, key)
	return ok
}

func (t *Treap[K, V]) delete(n *treapNode[K, V], key K) (*treapNode[K, V], bool) {
	if n == nil {
		return nil, false
	}
	var ok bool
	switch c := t.compare(key, n.key); {
	case c < 0:
		n.left, ok = t.delete(n.left, key)
	case c > 0:
		n.right, ok = t.delete(n.right, key)
	default:
		return merge(n.left, n.right), true
	}
	if ok {
		n.size--
	}
	return n, ok
}

// split divides the subtree n into the keys less than key and the keys
// greater than or equal to key. Both parts keep the heap order.
func (t *Treap[K, V]) split(n *treapNode[K, V], key K) (less, rest *treapNode[K, V]) {
	if n == nil {
		return nil, nil
	}
	if t.compare(n.key, key) < 0 {
		n.right, rest = t.split(n.right, key)
		n.update()
		return n, rest
	}
	less, n.left = t.split(n.left, key)
	n.update()
	return less, n
}

// merge joins two treaps where every key of a is less than every key of b:
// the root with the higher priority stays on top.
func merge[K, V any](a, b *treapNode[K, V]) *treapNode[K, V] {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.priority > b.priority:
		a.right = merge(a.right, b)
		a.update()
		return a
	default:
		b.left = merge(a, b.left)
		b.update()
		return b
	}
}

func (n *treapNode[K, V]) update() { n.size = 1 + n.left.count() + n.right.count() }

// Search returns the value stored under key. Search runs in expected
// O(log n).
func (t *Treap[K, V]) Search(key K) (value V, ok bool) {
	return searchNode(t.root, t.compare, key)
}

// Min returns the entry with the smallest key. Min runs in expected
// O(log n).
func (t *Treap[K, V]) Min() (key K, value V, ok bool) { return minNode(t.root) }

// Max returns the entry with the largest key. Max runs in expected
// O(log n).
func (t *Treap[K, V]) Max() (key K, value V, ok bool) { return maxNode(t.root) }

// Floor returns the entry with the largest key less than or equal to key.
// Floor runs in expected O(log n).
func (t *Treap[K, V]) Floor(key K) (k K, value V, ok bool) {
	return floorNode(t.root, t.compare, key)
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. Ceiling runs in expected O(log n).
func (t *Treap[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	return ceilingNode(t.root, t.compare, key)
}

// Rank returns the number of keys less than key. Rank runs in expected
// O(log n).
func (t *Treap[K, V]) Rank(key K) int { return rankNode(t.root, t.compare, key) }

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in expected O(log n).
func (t *Treap[K, V]) Select(i int) (key K, value V, ok bool) {
	return selectNode(t.root, i)
}

// All yields the entries in key order. Walking all of them takes O(n).
func (t *Treap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { inOrder(t.root, yield) }
}

// Backward yields the entries in reverse key order. Walking all of them
// takes O(n).
func (t *Treap[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { reverseOrder(t.root, yield) }
}

func (n *treapNode[K, V]) entry() (K, V) { return n.key, n.value }

func (n *treapNode[K, V]) children() (left, right *treapNode[K, V]) { return n.left, n.right }

func (n *treapNode[K, V]) count() int {
	if n == nil {
		return 0
	}
	return n.size
}
