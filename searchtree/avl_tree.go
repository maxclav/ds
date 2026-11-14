package searchtree

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

// AVLTree is a self-balancing binary search tree (Adelson-Velsky and Landis,
// 1962): the heights of the two subtrees of every node differ by at most one,
// which keeps the height below 1.44 log2(n+2). Each node stores its height
// and the size of its subtree. After an insertion or deletion, the nodes on
// the path back to the root are rebalanced with one of the four rotation
// cases: left-left, left-right, right-right and right-left.
//
// The zero value is not usable: create an AVLTree with NewAVLTree or
// NewAVLTreeFunc.
type AVLTree[K, V any] struct {
	root    *avlNode[K, V]
	compare func(a, b K) int
}

type avlNode[K, V any] struct {
	key         K
	value       V
	left, right *avlNode[K, V]
	height      int // nodes on the longest path down to a leaf: 1 for a leaf
	size        int // nodes in the subtree rooted here
}

var _ SearchTree[int, string] = (*AVLTree[int, string])(nil)

// NewAVLTree returns an empty AVLTree ordered by cmp.Compare.
func NewAVLTree[K cmp.Ordered, V any]() *AVLTree[K, V] {
	return NewAVLTreeFunc[K, V](cmp.Compare[K])
}

// NewAVLTreeFunc returns an empty AVLTree ordered by compare, which returns a
// negative number, zero or a positive number like cmp.Compare.
func NewAVLTreeFunc[K, V any](compare func(a, b K) int) *AVLTree[K, V] {
	mustCompare(compare)
	return &AVLTree[K, V]{compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *AVLTree[K, V]) Len() int { return t.root.count() }

// Clear removes every entry. Clear runs in O(1).
func (t *AVLTree[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *AVLTree[K, V]) String() string { return container.String2(t.All()) }

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in O(log n).
func (t *AVLTree[K, V]) Insert(key K, value V) {
	t.root = t.insert(t.root, key, value)
}

func (t *AVLTree[K, V]) insert(n *avlNode[K, V], key K, value V) *avlNode[K, V] {
	if n == nil {
		return &avlNode[K, V]{key: key, value: value, height: 1, size: 1}
	}
	switch c := t.compare(key, n.key); {
	case c < 0:
		n.left = t.insert(n.left, key, value)
	case c > 0:
		n.right = t.insert(n.right, key, value)
	default:
		n.value = value
		return n
	}
	return n.rebalance()
}

// Delete removes key and reports whether it was present. A node with two
// children is replaced by its successor. Delete runs in O(log n).
func (t *AVLTree[K, V]) Delete(key K) bool {
	var ok bool
	t.root, ok = t.delete(t.root, key)
	return ok
}

func (t *AVLTree[K, V]) delete(n *avlNode[K, V], key K) (*avlNode[K, V], bool) {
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
		if n.left == nil {
			return n.right, true
		}
		if n.right == nil {
			return n.left, true
		}
		var succ *avlNode[K, V]
		n.right, succ = n.right.deleteMin()
		succ.left, succ.right = n.left, n.right
		n, ok = succ, true
	}
	if !ok {
		return n, false
	}
	return n.rebalance(), true
}

// deleteMin unlinks the smallest node of the subtree rooted at n, rebalancing
// on the way back up, and returns the remaining subtree and that node.
func (n *avlNode[K, V]) deleteMin() (rest, minimum *avlNode[K, V]) {
	if n.left == nil {
		return n.right, n
	}
	n.left, minimum = n.left.deleteMin()
	return n.rebalance(), minimum
}

// rebalance recomputes the height and size of n from its children and, when
// the children's heights differ by two, rotates to restore the AVL property.
// It returns the new root of the subtree.
func (n *avlNode[K, V]) rebalance() *avlNode[K, V] {
	switch balance := n.left.h() - n.right.h(); {
	case balance > 1:
		if n.left.left.h() < n.left.right.h() {
			n.left = n.left.rotateLeft() // left-right case
		}
		return n.rotateRight() // left-left case
	case balance < -1:
		if n.right.right.h() < n.right.left.h() {
			n.right = n.right.rotateRight() // right-left case
		}
		return n.rotateLeft() // right-right case
	}
	n.update()
	return n
}

// rotateRight lifts the left child of n above it:
//
//	    n            x
//	   / \          / \
//	  x   c   =>   a   n
//	 / \              / \
//	a   b            b   c
func (n *avlNode[K, V]) rotateRight() *avlNode[K, V] {
	x := n.left
	n.left, x.right = x.right, n
	n.update()
	x.update()
	return x
}

// rotateLeft is the mirror image of rotateRight.
func (n *avlNode[K, V]) rotateLeft() *avlNode[K, V] {
	x := n.right
	n.right, x.left = x.left, n
	n.update()
	x.update()
	return x
}

func (n *avlNode[K, V]) update() {
	n.height = 1 + max(n.left.h(), n.right.h())
	n.size = 1 + n.left.count() + n.right.count()
}

func (n *avlNode[K, V]) h() int {
	if n == nil {
		return 0
	}
	return n.height
}

// Search returns the value stored under key. Search runs in O(log n).
func (t *AVLTree[K, V]) Search(key K) (value V, ok bool) {
	return searchNode(t.root, t.compare, key)
}

// Min returns the entry with the smallest key. Min runs in O(log n).
func (t *AVLTree[K, V]) Min() (key K, value V, ok bool) { return minNode(t.root) }

// Max returns the entry with the largest key. Max runs in O(log n).
func (t *AVLTree[K, V]) Max() (key K, value V, ok bool) { return maxNode(t.root) }

// Floor returns the entry with the largest key less than or equal to key.
// Floor runs in O(log n).
func (t *AVLTree[K, V]) Floor(key K) (k K, value V, ok bool) {
	return floorNode(t.root, t.compare, key)
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. Ceiling runs in O(log n).
func (t *AVLTree[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	return ceilingNode(t.root, t.compare, key)
}

// Rank returns the number of keys less than key. Rank runs in O(log n).
func (t *AVLTree[K, V]) Rank(key K) int { return rankNode(t.root, t.compare, key) }

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in O(log n).
func (t *AVLTree[K, V]) Select(i int) (key K, value V, ok bool) {
	return selectNode(t.root, i)
}

// All yields the entries in key order. Walking all of them takes O(n).
func (t *AVLTree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { inOrder(t.root, yield) }
}

// Backward yields the entries in reverse key order. Walking all of them
// takes O(n).
func (t *AVLTree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { reverseOrder(t.root, yield) }
}

func (n *avlNode[K, V]) entry() (K, V) { return n.key, n.value }

func (n *avlNode[K, V]) children() (left, right *avlNode[K, V]) { return n.left, n.right }

func (n *avlNode[K, V]) count() int {
	if n == nil {
		return 0
	}
	return n.size
}
