package searchtree

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

// BST is a plain, unbalanced binary search tree: every key in a node's left
// subtree is smaller than the node's key and every key in its right subtree
// is larger. Each node also stores the size of its subtree, which is what
// Rank and Select use.
//
// Operations run in O(h), where h is the height of the tree: O(log n) on
// average for keys inserted in random order, but O(n) when they arrive
// sorted. AVLTree, RedBlackTree, SplayTree and Treap bound the height.
//
// The zero value is not usable: create a BST with NewBST or NewBSTFunc.
type BST[K, V any] struct {
	root    *bstNode[K, V]
	compare func(a, b K) int
}

type bstNode[K, V any] struct {
	key         K
	value       V
	left, right *bstNode[K, V]
	size        int // nodes in the subtree rooted here
}

var _ SearchTree[int, string] = (*BST[int, string])(nil)

// NewBST returns an empty BST ordered by cmp.Compare.
func NewBST[K cmp.Ordered, V any]() *BST[K, V] {
	return NewBSTFunc[K, V](cmp.Compare[K])
}

// NewBSTFunc returns an empty BST ordered by compare, which returns a
// negative number, zero or a positive number like cmp.Compare.
func NewBSTFunc[K, V any](compare func(a, b K) int) *BST[K, V] {
	mustCompare(compare)
	return &BST[K, V]{compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *BST[K, V]) Len() int { return t.root.count() }

// Clear removes every entry. Clear runs in O(1).
func (t *BST[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *BST[K, V]) String() string { return container.String2(t.All()) }

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in O(h).
func (t *BST[K, V]) Insert(key K, value V) {
	t.root = t.insert(t.root, key, value)
}

func (t *BST[K, V]) insert(n *bstNode[K, V], key K, value V) *bstNode[K, V] {
	if n == nil {
		return &bstNode[K, V]{key: key, value: value, size: 1}
	}
	switch c := t.compare(key, n.key); {
	case c < 0:
		n.left = t.insert(n.left, key, value)
	case c > 0:
		n.right = t.insert(n.right, key, value)
	default:
		n.value = value
	}
	n.size = 1 + n.left.count() + n.right.count()
	return n
}

// Delete removes key and reports whether it was present. It uses Hibbard
// deletion: a node with two children is replaced by its successor, the
// smallest node of its right subtree. Delete runs in O(h).
func (t *BST[K, V]) Delete(key K) bool {
	var ok bool
	t.root, ok = t.delete(t.root, key)
	return ok
}

func (t *BST[K, V]) delete(n *bstNode[K, V], key K) (*bstNode[K, V], bool) {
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
		var succ *bstNode[K, V]
		n.right, succ = n.right.deleteMin()
		succ.left, succ.right = n.left, n.right
		n, ok = succ, true
	}
	n.size = 1 + n.left.count() + n.right.count()
	return n, ok
}

// deleteMin unlinks the smallest node of the subtree rooted at n and returns
// the remaining subtree and that node.
func (n *bstNode[K, V]) deleteMin() (rest, minimum *bstNode[K, V]) {
	if n.left == nil {
		return n.right, n
	}
	n.left, minimum = n.left.deleteMin()
	n.size--
	return n, minimum
}

// Search returns the value stored under key. Search runs in O(h).
func (t *BST[K, V]) Search(key K) (value V, ok bool) {
	return searchNode(t.root, t.compare, key)
}

// Min returns the entry with the smallest key. Min runs in O(h).
func (t *BST[K, V]) Min() (key K, value V, ok bool) { return minNode(t.root) }

// Max returns the entry with the largest key. Max runs in O(h).
func (t *BST[K, V]) Max() (key K, value V, ok bool) { return maxNode(t.root) }

// Floor returns the entry with the largest key less than or equal to key.
// Floor runs in O(h).
func (t *BST[K, V]) Floor(key K) (k K, value V, ok bool) {
	return floorNode(t.root, t.compare, key)
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. Ceiling runs in O(h).
func (t *BST[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	return ceilingNode(t.root, t.compare, key)
}

// Rank returns the number of keys less than key. Rank runs in O(h).
func (t *BST[K, V]) Rank(key K) int { return rankNode(t.root, t.compare, key) }

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in O(h).
func (t *BST[K, V]) Select(i int) (key K, value V, ok bool) {
	return selectNode(t.root, i)
}

// All yields the entries in key order. Walking all of them takes O(n).
func (t *BST[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { inOrder(t.root, yield) }
}

// Backward yields the entries in reverse key order. Walking all of them
// takes O(n).
func (t *BST[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { reverseOrder(t.root, yield) }
}

func (n *bstNode[K, V]) entry() (K, V) { return n.key, n.value }

func (n *bstNode[K, V]) children() (left, right *bstNode[K, V]) { return n.left, n.right }

func (n *bstNode[K, V]) count() int {
	if n == nil {
		return 0
	}
	return n.size
}

// The read-only operations are the same for every binary search tree that
// stores subtree sizes, so BST, AVLTree, RedBlackTree, Treap and (for the
// parts that do not splay) SplayTree share the functions below. The trees only
// differ in how Insert and Delete keep the height small.

// binaryNode is what the shared functions need from a node. N is the node
// pointer type itself, for example *bstNode[K, V].
type binaryNode[K, V, N any] interface {
	comparable
	// entry returns the key and value stored in the node.
	entry() (K, V)
	// children returns the left and right subtrees (nil when absent).
	children() (left, right N)
	// count returns the number of nodes in the subtree, 0 for a nil node.
	count() int
}

func mustCompare[K any](compare func(a, b K) int) {
	if compare == nil {
		panic("searchtree: nil compare function")
	}
}

// searchNode walks down from n to the node holding key.
func searchNode[K, V any, N binaryNode[K, V, N]](n N, compare func(a, b K) int, key K) (value V, ok bool) {
	var none N
	for n != none {
		k, v := n.entry()
		left, right := n.children()
		switch c := compare(key, k); {
		case c < 0:
			n = left
		case c > 0:
			n = right
		default:
			return v, true
		}
	}
	return value, false
}

// minNode follows left links down from n.
func minNode[K, V any, N binaryNode[K, V, N]](n N) (key K, value V, ok bool) {
	var none N
	if n == none {
		return key, value, false
	}
	for {
		left, _ := n.children()
		if left == none {
			break
		}
		n = left
	}
	key, value = n.entry()
	return key, value, true
}

// maxNode follows right links down from n.
func maxNode[K, V any, N binaryNode[K, V, N]](n N) (key K, value V, ok bool) {
	var none N
	if n == none {
		return key, value, false
	}
	for {
		_, right := n.children()
		if right == none {
			break
		}
		n = right
	}
	key, value = n.entry()
	return key, value, true
}

// floorNode walks down from n remembering the last node whose key was not
// greater than key: every later candidate on the path is closer to key.
func floorNode[K, V any, N binaryNode[K, V, N]](n N, compare func(a, b K) int, key K) (k K, value V, ok bool) {
	var none N
	for n != none {
		nk, nv := n.entry()
		left, right := n.children()
		c := compare(key, nk)
		if c == 0 {
			return nk, nv, true
		}
		if c < 0 {
			n = left
			continue
		}
		k, value, ok = nk, nv, true
		n = right
	}
	return k, value, ok
}

// ceilingNode is the mirror image of floorNode.
func ceilingNode[K, V any, N binaryNode[K, V, N]](n N, compare func(a, b K) int, key K) (k K, value V, ok bool) {
	var none N
	for n != none {
		nk, nv := n.entry()
		left, right := n.children()
		c := compare(key, nk)
		if c == 0 {
			return nk, nv, true
		}
		if c > 0 {
			n = right
			continue
		}
		k, value, ok = nk, nv, true
		n = left
	}
	return k, value, ok
}

// rankNode counts the keys less than key: each time the walk goes right, the
// node and its whole left subtree are smaller.
func rankNode[K, V any, N binaryNode[K, V, N]](n N, compare func(a, b K) int, key K) int {
	var none N
	rank := 0
	for n != none {
		nk, _ := n.entry()
		left, right := n.children()
		switch c := compare(key, nk); {
		case c < 0:
			n = left
		case c > 0:
			rank += 1 + left.count()
			n = right
		default:
			return rank + left.count()
		}
	}
	return rank
}

// selectNode finds the i-th smallest key by comparing i with the size of the
// left subtree at each step.
func selectNode[K, V any, N binaryNode[K, V, N]](n N, i int) (key K, value V, ok bool) {
	if i < 0 || i >= n.count() {
		return key, value, false
	}
	for {
		left, right := n.children()
		switch size := left.count(); {
		case i < size:
			n = left
		case i > size:
			i -= size + 1
			n = right
		default:
			key, value = n.entry()
			return key, value, true
		}
	}
}

// inOrder yields the subtree rooted at n in key order and reports whether
// the caller wants more.
func inOrder[K, V any, N binaryNode[K, V, N]](n N, yield func(K, V) bool) bool {
	var none N
	if n == none {
		return true
	}
	left, right := n.children()
	k, v := n.entry()
	return inOrder(left, yield) && yield(k, v) && inOrder(right, yield)
}

// reverseOrder yields the subtree rooted at n in reverse key order.
func reverseOrder[K, V any, N binaryNode[K, V, N]](n N, yield func(K, V) bool) bool {
	var none N
	if n == none {
		return true
	}
	left, right := n.children()
	k, v := n.entry()
	return reverseOrder(right, yield) && yield(k, v) && reverseOrder(left, yield)
}
