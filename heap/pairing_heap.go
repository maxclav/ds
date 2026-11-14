package heap

import (
	"cmp"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Heap[int] = (*PairingHeap[int])(nil)

// PairingHeap is a min-heap stored as one heap-ordered tree with any number of
// children per node. Push, Merge and DecreaseKey meld two trees in O(1): the
// larger root becomes the leftmost child of the smaller one. Pop removes the
// root and melds its children back into one tree in two passes: left to
// right in pairs, then the pairs from right to left. That costs amortized
// O(log n), and the pairing keeps the tree from degenerating. It is simpler
// than a FibonacciHeap and usually faster in practice. Build it with
// NewPairingHeap or NewPairingHeapFunc: the zero value is not usable.
type PairingHeap[T any] struct {
	root    *PairingHeapNode[T]
	size    int
	compare func(a, b T) int
	id      *heapID // tells which nodes are in this heap
}

// PairingHeapNode is a handle to a value of a PairingHeap, returned by
// PushHandle and passed to DecreaseKey.
type PairingHeapNode[T any] struct {
	value T
	child *PairingHeapNode[T] // leftmost child
	next  *PairingHeapNode[T] // right sibling
	prev  *PairingHeapNode[T] // left sibling, or the parent of a leftmost child
	id    *heapID             // nil once the node has left its heap
}

// Value returns the node's value. It still works after the node has left the
// heap. It runs in O(1).
func (n *PairingHeapNode[T]) Value() T { return n.value }

// NewPairingHeap returns a min-heap of values ordered by cmp.Compare. It runs
// in O(n).
func NewPairingHeap[T cmp.Ordered](values ...T) *PairingHeap[T] {
	return NewPairingHeapFunc(cmp.Compare[T], values...)
}

// NewPairingHeapFunc returns a heap of values ordered by compare (negative
// when a < b, zero when equal, positive when a > b, like cmp.Compare). A
// reversed compare gives a max-heap. It runs in O(n).
func NewPairingHeapFunc[T any](compare func(a, b T) int, values ...T) *PairingHeap[T] {
	mustCompare(compare)
	h := &PairingHeap[T]{compare: compare, id: new(heapID)}
	for _, v := range values {
		h.Push(v)
	}
	return h
}

// Len returns the number of values. It runs in O(1).
func (h *PairingHeap[T]) Len() int { return h.size }

// Clear removes every value. Handles to them are no longer in the heap. It
// runs in O(1).
func (h *PairingHeap[T]) Clear() { h.root, h.size, h.id = nil, 0, new(heapID) }

// Push adds value. It runs in O(1).
func (h *PairingHeap[T]) Push(value T) { h.PushHandle(value) }

// PushHandle adds value and returns its node, for DecreaseKey. It runs in
// O(1).
func (h *PairingHeap[T]) PushHandle(value T) *PairingHeapNode[T] {
	x := &PairingHeapNode[T]{value: value, id: h.id}
	h.root = h.meld(h.root, x)
	h.size++
	return x
}

// Pop removes and returns the smallest value, or (zero, false) when the heap
// is empty. It runs in amortized O(log n).
func (h *PairingHeap[T]) Pop() (value T, ok bool) {
	r := h.root
	if r == nil {
		return value, false
	}
	h.root = h.mergePairs(r.child)
	h.size--
	r.child, r.id = nil, nil
	return r.value, true
}

// Peek returns the smallest value without removing it, or (zero, false) when
// the heap is empty. It runs in O(1).
func (h *PairingHeap[T]) Peek() (value T, ok bool) {
	if h.root == nil {
		return value, false
	}
	return h.root.value, true
}

// Merge moves every value of other into h, in O(1), and leaves other empty.
// Handles from other now belong to h. Both heaps must order values the same
// way. It panics if other is h.
func (h *PairingHeap[T]) Merge(other *PairingHeap[T]) {
	if other == h {
		panic("heap: merge a heap with itself")
	}
	if other.root == nil {
		return
	}
	h.root = h.meld(h.root, other.root)
	h.size += other.size
	h.id = joinHeapIDs(h.id, other.id)
	other.root, other.size, other.id = nil, 0, new(heapID)
}

// DecreaseKey lowers the value of node, which must be in h, to value: the
// node's subtree is cut from its parent and melded with the root. It runs in
// amortized O(log n), a proven upper bound; the exact cost is an open problem
// and it is much cheaper in practice. It panics if value is greater than the
// node's value, or if node is not in h: popped, cleared, or in a heap that
// was not merged into h.
func (h *PairingHeap[T]) DecreaseKey(node *PairingHeapNode[T], value T) {
	if !h.owns(node) {
		panic("heap: node is not in this heap")
	}
	if h.compare(value, node.value) > 0 {
		panic("heap: new value is greater than the current one")
	}
	node.value = value
	if node == h.root {
		return
	}
	if node.prev.child == node {
		node.prev.child = node.next
	} else {
		node.prev.next = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	}
	node.prev, node.next = nil, nil
	h.root = h.meld(h.root, node)
}

// String lists the values smallest first, like fmt prints a slice. It sorts a
// copy, in O(n log n), and leaves the heap unchanged.
func (h *PairingHeap[T]) String() string {
	values := make([]T, 0, h.size)
	var stack []*PairingHeapNode[T] // first node of each sibling list to visit
	if h.root != nil {
		stack = append(stack, h.root)
	}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for ; x != nil; x = x.next {
			values = append(values, x.value)
			if x.child != nil {
				stack = append(stack, x.child)
			}
		}
	}
	slices.SortFunc(values, h.compare)
	return container.String(slices.Values(values))
}

// owns reports whether node is in h.
func (h *PairingHeap[T]) owns(node *PairingHeapNode[T]) bool {
	return node != nil && node.id != nil && node.id.root() == h.id
}

// meld joins the trees rooted at a and b, which have no siblings, and returns
// the root: the larger root becomes the leftmost child of the smaller one.
func (h *PairingHeap[T]) meld(a, b *PairingHeapNode[T]) *PairingHeapNode[T] {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if h.compare(b.value, a.value) < 0 {
		a, b = b, a
	}
	b.prev, b.next = a, a.child
	if a.child != nil {
		a.child.prev = b
	}
	a.child = b
	return a
}

// mergePairs melds the sibling list starting at first into one tree and
// returns its root, in two passes.
func (h *PairingHeap[T]) mergePairs(first *PairingHeapNode[T]) *PairingHeapNode[T] {
	// Pass 1, left to right: meld the trees in pairs and stack the results,
	// linked by next, so that the last pair ends on top.
	var pairs *PairingHeapNode[T]
	for first != nil {
		a, b := first, first.next
		first = nil
		if b != nil {
			first = b.next
			b.prev, b.next = nil, nil
		}
		a.prev, a.next = nil, nil
		m := h.meld(a, b)
		m.next = pairs
		pairs = m
	}
	// Pass 2, right to left: meld each pair into the tree built so far.
	var root *PairingHeapNode[T]
	for pairs != nil {
		m := pairs
		pairs = m.next
		m.next = nil
		root = h.meld(root, m)
	}
	return root
}
