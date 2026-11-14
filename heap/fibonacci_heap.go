package heap

import (
	"cmp"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Heap[int] = (*FibonacciHeap[int])(nil)

// FibonacciHeap is a min-heap made of a lazy root list of heap-ordered trees.
// Push and Merge only add trees to the list; Pop does the deferred work by
// linking roots of equal degree until every degree is unique. DecreaseKey
// cuts a node out of its tree, and a node that loses a second child is cut
// from its own parent too (a cascading cut). That keeps at least F(k+2) nodes
// in the subtree of a node of degree k, F being the Fibonacci numbers, so
// degrees stay O(log n). The result is amortized O(1) Push, Merge and
// DecreaseKey with amortized O(log n) Pop, the bounds that make Dijkstra's and
// Prim's algorithms run in O(E + V log V). Build it with NewFibonacciHeap or
// NewFibonacciHeapFunc: the zero value is not usable.
type FibonacciHeap[T any] struct {
	min     *FibonacciHeapNode[T] // root holding the smallest value, nil when empty
	size    int
	compare func(a, b T) int
	id      *heapID                 // tells which nodes are in this heap
	degrees []*FibonacciHeapNode[T] // scratch space for consolidate
}

// FibonacciHeapNode is a handle to a value of a FibonacciHeap, returned by
// PushHandle and passed to DecreaseKey.
type FibonacciHeapNode[T any] struct {
	value         T
	parent, child *FibonacciHeapNode[T]
	left, right   *FibonacciHeapNode[T] // siblings, in a circular list
	degree        int                   // number of children
	marked        bool                  // lost a child since it became a child itself
	id            *heapID               // nil once the node has left its heap
}

// Value returns the node's value. It still works after the node has left the
// heap. It runs in O(1).
func (n *FibonacciHeapNode[T]) Value() T { return n.value }

// NewFibonacciHeap returns a min-heap of values ordered by cmp.Compare. It
// runs in O(n).
func NewFibonacciHeap[T cmp.Ordered](values ...T) *FibonacciHeap[T] {
	return NewFibonacciHeapFunc(cmp.Compare[T], values...)
}

// NewFibonacciHeapFunc returns a heap of values ordered by compare (negative
// when a < b, zero when equal, positive when a > b, like cmp.Compare). A
// reversed compare gives a max-heap. It runs in O(n).
func NewFibonacciHeapFunc[T any](compare func(a, b T) int, values ...T) *FibonacciHeap[T] {
	mustCompare(compare)
	h := &FibonacciHeap[T]{compare: compare, id: new(heapID)}
	for _, v := range values {
		h.Push(v)
	}
	return h
}

// Len returns the number of values. It runs in O(1).
func (h *FibonacciHeap[T]) Len() int { return h.size }

// Clear removes every value. Handles to them are no longer in the heap. It
// runs in O(1).
func (h *FibonacciHeap[T]) Clear() {
	h.min, h.size, h.id, h.degrees = nil, 0, new(heapID), nil
}

// Push adds value. It runs in O(1).
func (h *FibonacciHeap[T]) Push(value T) { h.PushHandle(value) }

// PushHandle adds value and returns its node, for DecreaseKey. It runs in
// O(1): the node becomes a new root.
func (h *FibonacciHeap[T]) PushHandle(value T) *FibonacciHeapNode[T] {
	x := &FibonacciHeapNode[T]{value: value, id: h.id}
	h.addRoot(x)
	h.size++
	return x
}

// Pop removes and returns the smallest value, or (zero, false) when the heap
// is empty. It moves the children of the minimum to the root list, then
// consolidates the roots: amortized O(log n).
func (h *FibonacciHeap[T]) Pop() (value T, ok bool) {
	z := h.min
	if z == nil {
		return value, false
	}
	if c := z.child; c != nil {
		for x := c; ; {
			x.parent, x.marked = nil, false
			if x = x.right; x == c {
				break
			}
		}
		splice(z, c)
	}
	if z.right == z {
		h.min = nil
	} else {
		z.left.right, z.right.left = z.right, z.left
		h.min = z.right
		h.consolidate()
	}
	h.size--
	z.parent, z.child, z.left, z.right, z.degree, z.id = nil, nil, nil, nil, 0, nil
	return z.value, true
}

// Peek returns the smallest value without removing it, or (zero, false) when
// the heap is empty. It runs in O(1).
func (h *FibonacciHeap[T]) Peek() (value T, ok bool) {
	if h.min == nil {
		return value, false
	}
	return h.min.value, true
}

// Merge moves every value of other into h, in O(1), and leaves other empty.
// Handles from other now belong to h. Both heaps must order values the same
// way. It panics if other is h.
func (h *FibonacciHeap[T]) Merge(other *FibonacciHeap[T]) {
	if other == h {
		panic("heap: merge a heap with itself")
	}
	if other.min == nil {
		return
	}
	if h.min == nil {
		h.min = other.min
	} else {
		splice(h.min, other.min)
		if h.compare(other.min.value, h.min.value) < 0 {
			h.min = other.min
		}
	}
	h.size += other.size
	h.id = joinHeapIDs(h.id, other.id)
	other.min, other.size, other.id, other.degrees = nil, 0, new(heapID), nil
}

// DecreaseKey lowers the value of node, which must be in h, to value. If the
// node now breaks heap order it is cut to the root list, followed by every
// marked ancestor (cascading cuts). It runs in amortized O(1), plus a nearly
// constant check of the node's heap after merges. It panics if value is
// greater than the node's value, or if node is not in h: popped, cleared, or
// in a heap that was not merged into h.
func (h *FibonacciHeap[T]) DecreaseKey(node *FibonacciHeapNode[T], value T) {
	if !h.owns(node) {
		panic("heap: node is not in this heap")
	}
	if h.compare(value, node.value) > 0 {
		panic("heap: new value is greater than the current one")
	}
	node.value = value
	if parent := node.parent; parent != nil && h.compare(node.value, parent.value) < 0 {
		h.cut(node, parent)
		h.cascadingCut(parent)
	}
	if h.compare(node.value, h.min.value) < 0 {
		h.min = node
	}
}

// String lists the values smallest first, like fmt prints a slice. It sorts a
// copy, in O(n log n), and leaves the heap unchanged.
func (h *FibonacciHeap[T]) String() string {
	values := make([]T, 0, h.size)
	var stack []*FibonacciHeapNode[T] // first node of each sibling list to visit
	if h.min != nil {
		stack = append(stack, h.min)
	}
	for len(stack) > 0 {
		first := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for x := first; ; {
			values = append(values, x.value)
			if x.child != nil {
				stack = append(stack, x.child)
			}
			if x = x.right; x == first {
				break
			}
		}
	}
	slices.SortFunc(values, h.compare)
	return container.String(slices.Values(values))
}

// owns reports whether node is in h.
func (h *FibonacciHeap[T]) owns(node *FibonacciHeapNode[T]) bool {
	return node != nil && node.id != nil && node.id.root() == h.id
}

// addRoot puts the tree rooted at x in the root list and updates the minimum.
func (h *FibonacciHeap[T]) addRoot(x *FibonacciHeapNode[T]) {
	x.parent, x.marked = nil, false
	x.left, x.right = x, x
	if h.min == nil {
		h.min = x
		return
	}
	splice(h.min, x)
	if h.compare(x.value, h.min.value) < 0 {
		h.min = x
	}
}

// consolidate links roots of equal degree, the larger root becoming a child
// of the smaller, until every root has a distinct degree. Then it rebuilds
// the root list and finds the new minimum.
func (h *FibonacciHeap[T]) consolidate() {
	byDegree := h.degrees[:0]
	next := h.min
	next.left.right = nil // open the circular root list
	for next != nil {
		x := next
		next = x.right
		x.left, x.right = x, x
		for x.degree < len(byDegree) && byDegree[x.degree] != nil {
			y := byDegree[x.degree]
			byDegree[x.degree] = nil
			if h.compare(y.value, x.value) < 0 {
				x, y = y, x
			}
			link(y, x)
		}
		for len(byDegree) <= x.degree {
			byDegree = append(byDegree, nil)
		}
		byDegree[x.degree] = x
	}
	h.min = nil
	for _, x := range byDegree {
		if x != nil {
			h.addRoot(x)
		}
	}
	clear(byDegree)
	h.degrees = byDegree[:0]
}

// cut moves x, with its subtree, from the children of parent to the root list.
func (h *FibonacciHeap[T]) cut(x, parent *FibonacciHeapNode[T]) {
	if x.right == x {
		parent.child = nil
	} else {
		x.left.right, x.right.left = x.right, x.left
		if parent.child == x {
			parent.child = x.right
		}
	}
	parent.degree--
	h.addRoot(x)
}

// cascadingCut walks up from y, which just lost a child: an unmarked node gets
// marked and stops the walk, a marked one is cut too and the walk goes on.
// Roots are never marked.
func (h *FibonacciHeap[T]) cascadingCut(y *FibonacciHeapNode[T]) {
	for parent := y.parent; parent != nil; y, parent = parent, parent.parent {
		if !y.marked {
			y.marked = true
			return
		}
		h.cut(y, parent)
	}
}

// link makes the root y, alone in its sibling list, a child of the root x.
func link[T any](y, x *FibonacciHeapNode[T]) {
	y.parent, y.marked = x, false
	if x.child == nil {
		x.child = y
	} else {
		splice(x.child, y)
	}
	x.degree++
}

// splice joins the circular sibling lists holding a and b into one.
func splice[T any](a, b *FibonacciHeapNode[T]) {
	aRight, bLeft := a.right, b.left
	a.right, b.left = b, a
	bLeft.right, aRight.left = aRight, bLeft
}

// heapID tells which heap a FibonacciHeapNode or PairingHeapNode is in. Each
// heap holds a root heapID that its nodes point to. Merge joins the other
// heap's ID under this one in O(1) instead of updating every node, and Clear
// starts a new ID, so a node is in heap h exactly when its ID's root is
// h.id. The IDs form a disjoint-set forest, with union by rank and path
// halving, so finding the root costs O(α(n)) amortized: constant in practice.
type heapID struct {
	parent *heapID // nil for a root
	rank   int
}

// root returns the root ID, halving the path on the way.
func (id *heapID) root() *heapID {
	for id.parent != nil {
		if id.parent.parent != nil {
			id.parent = id.parent.parent
		}
		id = id.parent
	}
	return id
}

// joinHeapIDs unites the root IDs a and b and returns the new root.
func joinHeapIDs(a, b *heapID) *heapID {
	if a.rank < b.rank {
		a, b = b, a
	}
	b.parent = a
	if a.rank == b.rank {
		a.rank++
	}
	return a
}
