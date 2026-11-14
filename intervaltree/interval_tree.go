package intervaltree

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

// Interval is the half-open interval [Start, End) with its Value. Like the
// slice expression s[Start:End], it includes Start and excludes End, so
// [1, 3) and [3, 5) touch but do not overlap.
type Interval[K, V any] struct {
	Start, End K
	Value      V
}

// IntervalTree stores half-open intervals [start, end), each with a value,
// and finds every interval that overlaps a range or contains a point. It is
// the augmented binary search tree of CLRS section 14.3: nodes are ordered by
// start, then end, and each node also stores the largest end in its subtree,
// which lets a search skip every subtree that ends too early. The tree is
// balanced with AVL rotations (the heights of the two subtrees of every node
// differ by at most one), so its height stays O(log n); each rotation
// recomputes the max end of the two nodes it moves.
//
// The standard library has no interval tree.
//
// The zero value is not usable: create an IntervalTree with NewIntervalTree
// or NewIntervalTreeFunc.
type IntervalTree[K, V any] struct {
	root    *node[K, V]
	size    int
	compare func(a, b K) int
}

type node[K, V any] struct {
	Interval[K, V]
	maxEnd      K // largest End in the subtree rooted here
	left, right *node[K, V]
	height      int // nodes on the longest path down to a leaf: 1 for a leaf
}

var _ container.Collection[Interval[int, string]] = (*IntervalTree[int, string])(nil)

// NewIntervalTree returns an empty IntervalTree ordered by cmp.Compare.
func NewIntervalTree[K cmp.Ordered, V any]() *IntervalTree[K, V] {
	return NewIntervalTreeFunc[K, V](cmp.Compare[K])
}

// NewIntervalTreeFunc returns an empty IntervalTree ordered by compare, which
// returns a negative number, zero or a positive number like cmp.Compare.
func NewIntervalTreeFunc[K, V any](compare func(a, b K) int) *IntervalTree[K, V] {
	if compare == nil {
		panic("intervaltree: nil compare function")
	}
	return &IntervalTree[K, V]{compare: compare}
}

// Len returns the number of intervals. Len runs in O(1).
func (t *IntervalTree[K, V]) Len() int { return t.size }

// Clear removes every interval. Clear runs in O(1).
func (t *IntervalTree[K, V]) Clear() {
	t.root = nil
	t.size = 0
}

// String formats the intervals ordered by start, then end, like a slice of
// Interval: [{1 3 a} {2 5 b}]. String runs in O(n).
func (t *IntervalTree[K, V]) String() string { return container.String(t.All()) }

// Insert stores the interval [start, end) with value, replacing the value if
// that exact interval is already present. It panics unless start < end.
// Insert runs in O(log n).
func (t *IntervalTree[K, V]) Insert(start, end K, value V) {
	if t.compare(start, end) >= 0 {
		panic("intervaltree: start must be less than end")
	}
	t.root = t.insert(t.root, Interval[K, V]{Start: start, End: end, Value: value})
}

func (t *IntervalTree[K, V]) insert(n *node[K, V], iv Interval[K, V]) *node[K, V] {
	if n == nil {
		t.size++
		return &node[K, V]{Interval: iv, maxEnd: iv.End, height: 1}
	}
	switch c := t.compareKey(iv.Start, iv.End, n); {
	case c < 0:
		n.left = t.insert(n.left, iv)
	case c > 0:
		n.right = t.insert(n.right, iv)
	default:
		n.Value = iv.Value
		return n
	}
	return t.rebalance(n)
}

// Delete removes the interval [start, end) and reports whether it was
// present. A node with two children is replaced by its successor. Delete
// runs in O(log n).
func (t *IntervalTree[K, V]) Delete(start, end K) bool {
	var ok bool
	t.root, ok = t.delete(t.root, start, end)
	if ok {
		t.size--
	}
	return ok
}

func (t *IntervalTree[K, V]) delete(n *node[K, V], start, end K) (*node[K, V], bool) {
	if n == nil {
		return nil, false
	}
	var ok bool
	switch c := t.compareKey(start, end, n); {
	case c < 0:
		n.left, ok = t.delete(n.left, start, end)
	case c > 0:
		n.right, ok = t.delete(n.right, start, end)
	default:
		if n.left == nil {
			return n.right, true
		}
		if n.right == nil {
			return n.left, true
		}
		var succ *node[K, V]
		n.right, succ = t.deleteMin(n.right)
		succ.left, succ.right = n.left, n.right
		n, ok = succ, true
	}
	if !ok {
		return n, false
	}
	return t.rebalance(n), true
}

// deleteMin unlinks the smallest node of the subtree rooted at n, rebalancing
// on the way back up, and returns the remaining subtree and that node.
func (t *IntervalTree[K, V]) deleteMin(n *node[K, V]) (rest, minimum *node[K, V]) {
	if n.left == nil {
		return n.right, n
	}
	n.left, minimum = t.deleteMin(n.left)
	return t.rebalance(n), minimum
}

// Get returns the value stored with the exact interval [start, end). Get
// runs in O(log n).
func (t *IntervalTree[K, V]) Get(start, end K) (V, bool) {
	n := t.root
	for n != nil {
		switch c := t.compareKey(start, end, n); {
		case c < 0:
			n = n.left
		case c > 0:
			n = n.right
		default:
			return n.Value, true
		}
	}
	var zero V
	return zero, false
}

// Overlapping yields, ordered by start then end, every stored interval that
// overlaps [start, end): those with Start < end and End > start. Intervals
// that only touch the query do not overlap it, and an empty query
// (start >= end) yields nothing.
//
// The search skips every subtree whose max end is at or before start, and
// the right subtree of every node that starts at or after end. Walking all k
// results runs in O(min(n, (k+1) log n)) (CLRS exercise 14.3-4): O(log n)
// when nothing overlaps, since only the nodes on one search path and the
// ancestors of the results are visited.
func (t *IntervalTree[K, V]) Overlapping(start, end K) iter.Seq[Interval[K, V]] {
	return func(yield func(Interval[K, V]) bool) {
		if t.compare(start, end) >= 0 {
			return
		}
		t.search(t.root, start, func(s K) bool { return t.compare(s, end) < 0 }, yield)
	}
}

// Stab yields, ordered by start then end, every stored interval that
// contains point: those with Start <= point < End. Like Overlapping, walking
// all k results runs in O(min(n, (k+1) log n)).
func (t *IntervalTree[K, V]) Stab(point K) iter.Seq[Interval[K, V]] {
	return func(yield func(Interval[K, V]) bool) {
		t.search(t.root, point, func(s K) bool { return t.compare(s, point) <= 0 }, yield)
	}
}

// search yields, in order, the intervals below n that end after lo and whose
// start passes startOK. startOK must hold for a prefix of the key order (all
// starts below some bound), so once a node fails it, its right subtree fails
// too. search returns false when yield asked to stop.
func (t *IntervalTree[K, V]) search(n *node[K, V], lo K, startOK func(K) bool, yield func(Interval[K, V]) bool) bool {
	if n == nil || t.compare(n.maxEnd, lo) <= 0 {
		return true // every interval below n ends at or before lo
	}
	if !t.search(n.left, lo, startOK, yield) {
		return false
	}
	if !startOK(n.Start) {
		return true // n and its right subtree start too late
	}
	if t.compare(n.End, lo) > 0 && !yield(n.Interval) {
		return false
	}
	return t.search(n.right, lo, startOK, yield)
}

// All yields every interval ordered by start, then end. Walking all of them
// takes O(n).
func (t *IntervalTree[K, V]) All() iter.Seq[Interval[K, V]] {
	return func(yield func(Interval[K, V]) bool) { inOrder(t.root, yield) }
}

func inOrder[K, V any](n *node[K, V], yield func(Interval[K, V]) bool) bool {
	return n == nil || inOrder(n.left, yield) && yield(n.Interval) && inOrder(n.right, yield)
}

// compareKey orders the interval [start, end) against the interval of n:
// by start first, then by end.
func (t *IntervalTree[K, V]) compareKey(start, end K, n *node[K, V]) int {
	if c := t.compare(start, n.Start); c != 0 {
		return c
	}
	return t.compare(end, n.End)
}

// rebalance recomputes the height and max end of n from its children and,
// when the children's heights differ by two, rotates to restore the AVL
// property. It returns the new root of the subtree.
func (t *IntervalTree[K, V]) rebalance(n *node[K, V]) *node[K, V] {
	switch balance := n.left.h() - n.right.h(); {
	case balance > 1:
		if n.left.left.h() < n.left.right.h() {
			n.left = t.rotateLeft(n.left) // left-right case
		}
		return t.rotateRight(n) // left-left case
	case balance < -1:
		if n.right.right.h() < n.right.left.h() {
			n.right = t.rotateRight(n.right) // right-left case
		}
		return t.rotateLeft(n) // right-right case
	}
	t.update(n)
	return n
}

// rotateRight lifts the left child of n above it:
//
//	    n            x
//	   / \          / \
//	  x   c   =>   a   n
//	 / \              / \
//	a   b            b   c
//
// Only n and x change subtrees, so only their height and max end are
// recomputed, n first since it is now below x.
func (t *IntervalTree[K, V]) rotateRight(n *node[K, V]) *node[K, V] {
	x := n.left
	n.left, x.right = x.right, n
	t.update(n)
	t.update(x)
	return x
}

// rotateLeft is the mirror image of rotateRight.
func (t *IntervalTree[K, V]) rotateLeft(n *node[K, V]) *node[K, V] {
	x := n.right
	n.right, x.left = x.left, n
	t.update(n)
	t.update(x)
	return x
}

// update recomputes the height and max end of n from its children.
func (t *IntervalTree[K, V]) update(n *node[K, V]) {
	n.height = 1 + max(n.left.h(), n.right.h())
	n.maxEnd = n.End
	if n.left != nil && t.compare(n.left.maxEnd, n.maxEnd) > 0 {
		n.maxEnd = n.left.maxEnd
	}
	if n.right != nil && t.compare(n.right.maxEnd, n.maxEnd) > 0 {
		n.maxEnd = n.right.maxEnd
	}
}

func (n *node[K, V]) h() int {
	if n == nil {
		return 0
	}
	return n.height
}
