package searchtree

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

// SplayTree is a self-adjusting binary search tree (Sleator and Tarjan,
// 1985). Every access splays the node it reaches to the root with zig,
// zig-zig and zig-zag rotations, so recently used keys stay near the top.
// No balance information is stored, yet any sequence of m operations takes
// O(m log n) time: each operation is amortized O(log n), even though a
// single one can take O(n).
//
// Reads restructure the tree too: Search, Min, Max, Floor, Ceiling, Rank and
// Select all splay. Only Len, All, Backward and String leave the shape
// unchanged. The splay is the recursive formulation from Sedgewick's
// SplayBST, extended to keep subtree sizes for Rank and Select.
//
// The zero value is not usable: create a SplayTree with NewSplayTree or
// NewSplayTreeFunc.
type SplayTree[K, V any] struct {
	root    *splayNode[K, V]
	compare func(a, b K) int
}

type splayNode[K, V any] struct {
	key         K
	value       V
	left, right *splayNode[K, V]
	size        int // nodes in the subtree rooted here
}

var _ SearchTree[int, string] = (*SplayTree[int, string])(nil)

// NewSplayTree returns an empty SplayTree ordered by cmp.Compare.
func NewSplayTree[K cmp.Ordered, V any]() *SplayTree[K, V] {
	return NewSplayTreeFunc[K, V](cmp.Compare[K])
}

// NewSplayTreeFunc returns an empty SplayTree ordered by compare, which
// returns a negative number, zero or a positive number like cmp.Compare.
func NewSplayTreeFunc[K, V any](compare func(a, b K) int) *SplayTree[K, V] {
	mustCompare(compare)
	return &SplayTree[K, V]{compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *SplayTree[K, V]) Len() int { return t.root.count() }

// Clear removes every entry. Clear runs in O(1).
func (t *SplayTree[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b]. It does
// not splay. String runs in O(n).
func (t *SplayTree[K, V]) String() string { return container.String2(t.All()) }

// splay moves the node holding key to the root of the subtree h. When key is
// absent, the last node on the search path (the predecessor or successor of
// key) becomes the root instead.
func (t *SplayTree[K, V]) splay(h *splayNode[K, V], key K) *splayNode[K, V] {
	if h == nil {
		return nil
	}
	switch c := t.compare(key, h.key); {
	case c < 0:
		if h.left == nil {
			return h
		}
		switch c2 := t.compare(key, h.left.key); {
		case c2 < 0: // zig-zig: rotate the grandparent first
			h.left.left = t.splay(h.left.left, key)
			h = h.rotateRight()
		case c2 > 0: // zig-zag
			h.left.right = t.splay(h.left.right, key)
			if h.left.right != nil {
				h.left = h.left.rotateLeft()
			}
		}
		if h.left == nil {
			return h
		}
		return h.rotateRight()
	case c > 0:
		if h.right == nil {
			return h
		}
		switch c2 := t.compare(key, h.right.key); {
		case c2 > 0: // zig-zig
			h.right.right = t.splay(h.right.right, key)
			h = h.rotateLeft()
		case c2 < 0: // zig-zag
			h.right.left = t.splay(h.right.left, key)
			if h.right.left != nil {
				h.right = h.right.rotateRight()
			}
		}
		if h.right == nil {
			return h
		}
		return h.rotateLeft()
	}
	return h
}

func (h *splayNode[K, V]) rotateRight() *splayNode[K, V] {
	x := h.left
	h.left, x.right = x.right, h
	h.update()
	x.update()
	return x
}

func (h *splayNode[K, V]) rotateLeft() *splayNode[K, V] {
	x := h.right
	h.right, x.left = x.left, h
	h.update()
	x.update()
	return x
}

func (h *splayNode[K, V]) update() { h.size = 1 + h.left.count() + h.right.count() }

// Insert adds key with value, replacing the value if key is already present.
// The splayed neighbor of key is split around the new node, which becomes the
// root. Insert runs in amortized O(log n).
func (t *SplayTree[K, V]) Insert(key K, value V) {
	if t.root == nil {
		t.root = &splayNode[K, V]{key: key, value: value, size: 1}
		return
	}
	t.root = t.splay(t.root, key)
	n := &splayNode[K, V]{key: key, value: value}
	switch c := t.compare(key, t.root.key); {
	case c < 0:
		n.left, n.right = t.root.left, t.root
		t.root.left = nil
	case c > 0:
		n.left, n.right = t.root, t.root.right
		t.root.right = nil
	default:
		t.root.value = value
		return
	}
	t.root.update()
	n.update()
	t.root = n
}

// Delete removes key and reports whether it was present. It splays key to
// the root (its neighbor when key is absent), then joins the two subtrees by
// splaying the largest key of the left one. Delete runs in amortized
// O(log n).
func (t *SplayTree[K, V]) Delete(key K) bool {
	if t.root == nil {
		return false
	}
	t.root = t.splay(t.root, key)
	if t.compare(key, t.root.key) != 0 {
		return false
	}
	if t.root.left == nil {
		t.root = t.root.right
		return true
	}
	right := t.root.right
	// key is larger than every key on the left, so this brings the left
	// subtree's maximum, which has no right child, to its root.
	t.root = t.splay(t.root.left, key)
	t.root.right = right
	t.root.update()
	return true
}

// Search returns the value stored under key and splays it (or its neighbor
// when it is absent) to the root. Search runs in amortized O(log n).
func (t *SplayTree[K, V]) Search(key K) (value V, ok bool) {
	if t.root == nil {
		return value, false
	}
	t.root = t.splay(t.root, key)
	if t.compare(key, t.root.key) != 0 {
		return value, false
	}
	return t.root.value, true
}

// Min returns the entry with the smallest key and splays it to the root.
// Min runs in amortized O(log n).
func (t *SplayTree[K, V]) Min() (key K, value V, ok bool) {
	key, _, ok = minNode(t.root)
	return t.splayEntry(key, ok)
}

// Max returns the entry with the largest key and splays it to the root.
// Max runs in amortized O(log n).
func (t *SplayTree[K, V]) Max() (key K, value V, ok bool) {
	key, _, ok = maxNode(t.root)
	return t.splayEntry(key, ok)
}

// Floor returns the entry with the largest key less than or equal to key and
// splays it to the root. Floor runs in amortized O(log n).
func (t *SplayTree[K, V]) Floor(key K) (k K, value V, ok bool) {
	if t.root == nil {
		return k, value, false
	}
	t.root = t.splay(t.root, key)
	if t.compare(t.root.key, key) <= 0 {
		return t.root.key, t.root.value, true
	}
	// The root is the successor of key, so the floor is the largest key
	// of its left subtree.
	k, _, ok = maxNode(t.root.left)
	return t.splayEntry(k, ok)
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key and splays it to the root. Ceiling runs in amortized O(log n).
func (t *SplayTree[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	if t.root == nil {
		return k, value, false
	}
	t.root = t.splay(t.root, key)
	if t.compare(t.root.key, key) >= 0 {
		return t.root.key, t.root.value, true
	}
	k, _, ok = minNode(t.root.right)
	return t.splayEntry(k, ok)
}

// Rank returns the number of keys less than key. It splays key's position to
// the root and reads the size of the left subtree. Rank runs in amortized
// O(log n).
func (t *SplayTree[K, V]) Rank(key K) int {
	if t.root == nil {
		return 0
	}
	t.root = t.splay(t.root, key)
	rank := t.root.left.count()
	if t.compare(t.root.key, key) < 0 {
		rank++ // the root is the predecessor of key
	}
	return rank
}

// Select returns the entry with the i-th smallest key, counting from 0, and
// splays it to the root. Select runs in amortized O(log n).
func (t *SplayTree[K, V]) Select(i int) (key K, value V, ok bool) {
	key, _, ok = selectNode(t.root, i)
	return t.splayEntry(key, ok)
}

// splayEntry splays key, which is in the tree when ok is true, and returns
// the root's entry.
func (t *SplayTree[K, V]) splayEntry(key K, ok bool) (K, V, bool) {
	if !ok {
		var value V
		return key, value, false
	}
	t.root = t.splay(t.root, key)
	return t.root.key, t.root.value, true
}

// All yields the entries in key order without splaying. Walking all of them
// takes O(n).
func (t *SplayTree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { inOrder(t.root, yield) }
}

// Backward yields the entries in reverse key order without splaying. Walking
// all of them takes O(n).
func (t *SplayTree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { reverseOrder(t.root, yield) }
}

func (h *splayNode[K, V]) entry() (K, V) { return h.key, h.value }

func (h *splayNode[K, V]) children() (left, right *splayNode[K, V]) { return h.left, h.right }

func (h *splayNode[K, V]) count() int {
	if h == nil {
		return 0
	}
	return h.size
}
