package searchtree

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

// RedBlackTree is Sedgewick's left-leaning red-black tree (LLRB), a binary
// encoding of a 2-3 tree: a red link glues a node to its parent to form a
// 3-node. It keeps these invariants:
//
//   - the root is black;
//   - red links lean left, and no node has two red links touching it;
//   - every path from the root to a nil link crosses the same number of
//     black links (perfect black balance).
//
// Together they bound the height by 2 log2(n). Insert and Delete fix the
// invariants on the way back up with rotations and color flips. Each node
// also stores the size of its subtree for Rank and Select.
//
// The zero value is not usable: create a RedBlackTree with NewRedBlackTree
// or NewRedBlackTreeFunc.
type RedBlackTree[K, V any] struct {
	root    *rbNode[K, V]
	compare func(a, b K) int
}

type rbNode[K, V any] struct {
	key         K
	value       V
	left, right *rbNode[K, V]
	red         bool // color of the link from the parent
	size        int  // nodes in the subtree rooted here
}

var _ SearchTree[int, string] = (*RedBlackTree[int, string])(nil)

// NewRedBlackTree returns an empty RedBlackTree ordered by cmp.Compare.
func NewRedBlackTree[K cmp.Ordered, V any]() *RedBlackTree[K, V] {
	return NewRedBlackTreeFunc[K, V](cmp.Compare[K])
}

// NewRedBlackTreeFunc returns an empty RedBlackTree ordered by compare, which
// returns a negative number, zero or a positive number like cmp.Compare.
func NewRedBlackTreeFunc[K, V any](compare func(a, b K) int) *RedBlackTree[K, V] {
	mustCompare(compare)
	return &RedBlackTree[K, V]{compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *RedBlackTree[K, V]) Len() int { return t.root.count() }

// Clear removes every entry. Clear runs in O(1).
func (t *RedBlackTree[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *RedBlackTree[K, V]) String() string { return container.String2(t.All()) }

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in O(log n).
func (t *RedBlackTree[K, V]) Insert(key K, value V) {
	t.root = t.insert(t.root, key, value)
	t.root.red = false
}

func (t *RedBlackTree[K, V]) insert(h *rbNode[K, V], key K, value V) *rbNode[K, V] {
	if h == nil {
		return &rbNode[K, V]{key: key, value: value, red: true, size: 1}
	}
	switch c := t.compare(key, h.key); {
	case c < 0:
		h.left = t.insert(h.left, key, value)
	case c > 0:
		h.right = t.insert(h.right, key, value)
	default:
		h.value = value
	}
	return h.fixUp()
}

// Delete removes key and reports whether it was present. On the way down it
// pushes a red link along the search path (moveRedLeft, moveRedRight) so the
// node finally removed is never a lone 2-node; fixUp then restores the
// invariants on the way back up. Delete runs in O(log n).
func (t *RedBlackTree[K, V]) Delete(key K) bool {
	if _, ok := t.Search(key); !ok {
		return false
	}
	if !t.root.left.isRed() && !t.root.right.isRed() {
		t.root.red = true
	}
	t.root = t.delete(t.root, key)
	if t.root != nil {
		t.root.red = false
	}
	return true
}

// delete removes key, which must be present, from the subtree rooted at h.
func (t *RedBlackTree[K, V]) delete(h *rbNode[K, V], key K) *rbNode[K, V] {
	if t.compare(key, h.key) < 0 {
		if !h.left.isRed() && !h.left.left.isRed() {
			h = h.moveRedLeft()
		}
		h.left = t.delete(h.left, key)
		return h.fixUp()
	}
	if h.left.isRed() {
		h = h.rotateRight()
	}
	if t.compare(key, h.key) == 0 && h.right == nil {
		return nil
	}
	if !h.right.isRed() && !h.right.left.isRed() {
		h = h.moveRedRight()
	}
	if t.compare(key, h.key) == 0 {
		// Replace h's entry with its successor's, then delete the successor.
		var succ *rbNode[K, V]
		h.right, succ = h.right.deleteMin()
		h.key, h.value = succ.key, succ.value
	} else {
		h.right = t.delete(h.right, key)
	}
	return h.fixUp()
}

// deleteMin unlinks the smallest node of the subtree rooted at h and returns
// the remaining subtree and that node.
func (h *rbNode[K, V]) deleteMin() (rest, minimum *rbNode[K, V]) {
	if h.left == nil {
		return nil, h // in an LLRB a node without a left child is a leaf
	}
	if !h.left.isRed() && !h.left.left.isRed() {
		h = h.moveRedLeft()
	}
	h.left, minimum = h.left.deleteMin()
	return h.fixUp(), minimum
}

// fixUp restores the left-leaning invariants at h after a change below it:
// it turns a right-leaning red link to the left, splits two reds in a row
// and pushes a 4-node's red up with a color flip.
func (h *rbNode[K, V]) fixUp() *rbNode[K, V] {
	if h.right.isRed() && !h.left.isRed() {
		h = h.rotateLeft()
	}
	if h.left.isRed() && h.left.left.isRed() {
		h = h.rotateRight()
	}
	if h.left.isRed() && h.right.isRed() {
		h.flipColors()
	}
	h.size = 1 + h.left.count() + h.right.count()
	return h
}

// moveRedLeft makes h.left or one of its children red, assuming h is red and
// both h.left and h.left.left are black.
func (h *rbNode[K, V]) moveRedLeft() *rbNode[K, V] {
	h.flipColors()
	if h.right.left.isRed() {
		h.right = h.right.rotateRight()
		h = h.rotateLeft()
		h.flipColors()
	}
	return h
}

// moveRedRight makes h.right or one of its children red, assuming h is red
// and both h.right and h.right.left are black.
func (h *rbNode[K, V]) moveRedRight() *rbNode[K, V] {
	h.flipColors()
	if h.left.left.isRed() {
		h = h.rotateRight()
		h.flipColors()
	}
	return h
}

// rotateLeft turns a right-leaning link from h into a left-leaning one; the
// lifted node takes h's color and h becomes red.
func (h *rbNode[K, V]) rotateLeft() *rbNode[K, V] {
	x := h.right
	h.right, x.left = x.left, h
	x.red, h.red = h.red, true
	x.size = h.size
	h.size = 1 + h.left.count() + h.right.count()
	return x
}

// rotateRight is the mirror image of rotateLeft.
func (h *rbNode[K, V]) rotateRight() *rbNode[K, V] {
	x := h.left
	h.left, x.right = x.right, h
	x.red, h.red = h.red, true
	x.size = h.size
	h.size = 1 + h.left.count() + h.right.count()
	return x
}

// flipColors inverts the colors of h and its two children: it splits a
// temporary 4-node on the way up, or builds one on the way down.
func (h *rbNode[K, V]) flipColors() {
	h.red = !h.red
	h.left.red = !h.left.red
	h.right.red = !h.right.red
}

func (h *rbNode[K, V]) isRed() bool { return h != nil && h.red }

// Search returns the value stored under key. Search runs in O(log n).
func (t *RedBlackTree[K, V]) Search(key K) (value V, ok bool) {
	return searchNode(t.root, t.compare, key)
}

// Min returns the entry with the smallest key. Min runs in O(log n).
func (t *RedBlackTree[K, V]) Min() (key K, value V, ok bool) { return minNode(t.root) }

// Max returns the entry with the largest key. Max runs in O(log n).
func (t *RedBlackTree[K, V]) Max() (key K, value V, ok bool) { return maxNode(t.root) }

// Floor returns the entry with the largest key less than or equal to key.
// Floor runs in O(log n).
func (t *RedBlackTree[K, V]) Floor(key K) (k K, value V, ok bool) {
	return floorNode(t.root, t.compare, key)
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. Ceiling runs in O(log n).
func (t *RedBlackTree[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	return ceilingNode(t.root, t.compare, key)
}

// Rank returns the number of keys less than key. Rank runs in O(log n).
func (t *RedBlackTree[K, V]) Rank(key K) int { return rankNode(t.root, t.compare, key) }

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in O(log n).
func (t *RedBlackTree[K, V]) Select(i int) (key K, value V, ok bool) {
	return selectNode(t.root, i)
}

// All yields the entries in key order. Walking all of them takes O(n).
func (t *RedBlackTree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { inOrder(t.root, yield) }
}

// Backward yields the entries in reverse key order. Walking all of them
// takes O(n).
func (t *RedBlackTree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { reverseOrder(t.root, yield) }
}

func (h *rbNode[K, V]) entry() (K, V) { return h.key, h.value }

func (h *rbNode[K, V]) children() (left, right *rbNode[K, V]) { return h.left, h.right }

func (h *rbNode[K, V]) count() int {
	if h == nil {
		return 0
	}
	return h.size
}
