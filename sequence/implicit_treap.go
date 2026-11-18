package sequence

import (
	"fmt"
	"iter"
	"math/rand/v2"

	"github.com/maxclav/ds/container"
)

var _ container.Collection[int] = (*ImplicitTreap[int])(nil)

// ImplicitTreap is a sequence indexed like a slice, stored as a treap
// (Seidel and Aragon, 1989) keyed by position. No node stores its index:
// each one stores the size of its subtree, and the index of a node is the
// number of nodes before it in order, so finding position i follows one
// root-to-leaf path, and inserting or deleting shifts every later index for
// free. Random priorities, drawn from math/rand/v2, are in max-heap order and
// keep the expected height O(log n).
//
// Every edit splits the treap by position and merges the pieces back, so
// Insert, Delete and Reverse run in expected O(log n). Reverse marks the root
// of the cut-out range with a lazy flag instead of moving nodes; a flagged
// node swaps its children and passes the flag on to them the next time a
// split or merge goes through it. Reads honor pending flags without
// clearing them, so At and All do not change the tree.
//
// The zero value is an empty sequence ready to use.
type ImplicitTreap[T any] struct {
	root *node[T]
}

type node[T any] struct {
	value       T
	left, right *node[T]
	priority    uint64 // no smaller than the priorities of the children
	size        int    // nodes in the subtree rooted here
	reversed    bool   // the subtree is reversed, but its children are not swapped yet
}

// NewImplicitTreap returns a sequence holding values in order. It runs in
// expected O(n log n).
func NewImplicitTreap[T any](values ...T) *ImplicitTreap[T] {
	t := &ImplicitTreap[T]{}
	t.Append(values...)
	return t
}

// Len returns the number of values. Len runs in O(1).
func (t *ImplicitTreap[T]) Len() int { return t.root.count() }

// Clear removes every value. Clear runs in O(1).
func (t *ImplicitTreap[T]) Clear() { t.root = nil }

// String formats the values in order like a slice: [1 2 3]. String runs in
// O(n).
func (t *ImplicitTreap[T]) String() string { return container.String(t.All()) }

// Append adds values at the end, in order. Append runs in expected O(log n)
// per value.
func (t *ImplicitTreap[T]) Append(values ...T) {
	for _, v := range values {
		t.root = merge(t.root, newNode(v))
	}
}

// Insert inserts value before position i, so that it ends up at index i;
// i == Len appends it. Insert runs in expected O(log n). It panics unless
// 0 <= i <= Len.
func (t *ImplicitTreap[T]) Insert(i int, value T) {
	if n := t.Len(); i < 0 || i > n {
		panic(fmt.Sprintf("sequence: insert position %d out of range [0, %d]", i, n))
	}
	left, right := split(t.root, i)
	t.root = merge(merge(left, newNode(value)), right)
}

// Delete removes the value at index i and returns it. Delete runs in
// expected O(log n). It panics unless 0 <= i < Len.
func (t *ImplicitTreap[T]) Delete(i int) T {
	t.checkIndex(i)
	left, rest := split(t.root, i)
	mid, right := split(rest, 1)
	t.root = merge(left, right)
	return mid.value
}

// At returns the value at index i. At runs in expected O(log n). It panics
// unless 0 <= i < Len.
func (t *ImplicitTreap[T]) At(i int) T {
	t.checkIndex(i)
	return t.find(i).value
}

// Set replaces the value at index i. Set runs in expected O(log n). It
// panics unless 0 <= i < Len.
func (t *ImplicitTreap[T]) Set(i int, value T) {
	t.checkIndex(i)
	t.find(i).value = value
}

// Reverse reverses the order of the values at indexes l to r-1, like
// slices.Reverse(s[l:r]). It cuts the range out, flags its root and merges
// it back, so it runs in expected O(log n) whatever the length of the range.
// It panics unless 0 <= l <= r <= Len.
func (t *ImplicitTreap[T]) Reverse(l, r int) {
	if n := t.Len(); l < 0 || l > r || r > n {
		panic(fmt.Sprintf("sequence: invalid range [%d, %d), need 0 <= l <= r <= %d", l, r, n))
	}
	left, rest := split(t.root, l)
	mid, right := split(rest, r-l)
	mid.flip()
	t.root = merge(merge(left, mid), right)
}

// All yields the values in order. Walking all of them takes O(n).
func (t *ImplicitTreap[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) { t.root.walk(false, yield) }
}

func (t *ImplicitTreap[T]) checkIndex(i int) {
	if n := t.Len(); i < 0 || i >= n {
		panic(fmt.Sprintf("sequence: index %d out of range [0, %d)", i, n))
	}
}

// find returns the node at index i, for 0 <= i < Len. flipped tracks whether
// the flags on the path so far reverse the current subtree, in which case its
// children trade places.
func (t *ImplicitTreap[T]) find(i int) *node[T] {
	n, flipped := t.root, false
	for {
		flipped = flipped != n.reversed
		left, right := n.left, n.right
		if flipped {
			left, right = right, left
		}
		switch k := left.count(); {
		case i < k:
			n = left
		case i > k:
			i -= k + 1
			n = right
		default:
			return n
		}
	}
}

// walk yields the values of the subtree n in order, reversed if flipped
// (the flags above n) and n's own flag disagree, and reports whether the
// consumer wants more.
func (n *node[T]) walk(flipped bool, yield func(T) bool) bool {
	if n == nil {
		return true
	}
	flipped = flipped != n.reversed
	first, second := n.left, n.right
	if flipped {
		first, second = second, first
	}
	return first.walk(flipped, yield) && yield(n.value) && second.walk(flipped, yield)
}

func newNode[T any](value T) *node[T] {
	return &node[T]{value: value, priority: rand.Uint64(), size: 1}
}

// split divides the subtree n into its first k values and the rest, for
// 0 <= k <= n.count(). Both parts keep the heap order.
func split[T any](n *node[T], k int) (left, right *node[T]) {
	if n == nil {
		return nil, nil
	}
	n.push()
	if k <= n.left.count() {
		left, n.left = split(n.left, k)
		n.update()
		return left, n
	}
	n.right, right = split(n.right, k-n.left.count()-1)
	n.update()
	return n, right
}

// merge joins two treaps, the values of a before those of b: the root with
// the higher priority stays on top.
func merge[T any](a, b *node[T]) *node[T] {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.priority > b.priority:
		a.push()
		a.right = merge(a.right, b)
		a.update()
		return a
	default:
		b.push()
		b.left = merge(a, b.left)
		b.update()
		return b
	}
}

// push applies a pending reversal at n: it swaps the children and flags them.
func (n *node[T]) push() {
	if n.reversed {
		n.left, n.right = n.right, n.left
		n.left.flip()
		n.right.flip()
		n.reversed = false
	}
}

// flip toggles the pending reversal of the subtree n, if any.
func (n *node[T]) flip() {
	if n != nil {
		n.reversed = !n.reversed
	}
}

func (n *node[T]) update() { n.size = 1 + n.left.count() + n.right.count() }

func (n *node[T]) count() int {
	if n == nil {
		return 0
	}
	return n.size
}
