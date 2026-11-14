package heap

import (
	"cmp"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Heap[int] = (*BinomialHeap[int])(nil)

// BinomialHeap is a min-heap made of a list of heap-ordered binomial trees,
// at most one of each degree, kept in increasing degree. A binomial tree B_k
// has 2^k nodes: a root whose children are B_(k-1), ..., B_1, B_0. The trees
// of an n-value heap mirror the binary digits of n, so there are at most
// log2(n)+1 of them, and merging two heaps works like adding two binary
// numbers: two trees of the same degree link into one of the next degree,
// which carries. Build it with NewBinomialHeap or NewBinomialHeapFunc: the
// zero value is not usable.
type BinomialHeap[T any] struct {
	head    *binomialNode[T] // root list, in increasing degree
	size    int
	compare func(a, b T) int
}

// binomialNode is a node of a binomial tree.
type binomialNode[T any] struct {
	value   T
	degree  int              // number of children
	child   *binomialNode[T] // child of the highest degree; the others follow by sibling
	sibling *binomialNode[T] // next root in the root list, or next child of the parent
}

// NewBinomialHeap returns a min-heap of values ordered by cmp.Compare. It runs
// in O(n).
func NewBinomialHeap[T cmp.Ordered](values ...T) *BinomialHeap[T] {
	return NewBinomialHeapFunc(cmp.Compare[T], values...)
}

// NewBinomialHeapFunc returns a heap of values ordered by compare (negative
// when a < b, zero when equal, positive when a > b, like cmp.Compare). A
// reversed compare gives a max-heap. It runs in O(n): n pushes in amortized
// O(1) each.
func NewBinomialHeapFunc[T any](compare func(a, b T) int, values ...T) *BinomialHeap[T] {
	mustCompare(compare)
	h := &BinomialHeap[T]{compare: compare}
	for _, v := range values {
		h.Push(v)
	}
	return h
}

// Len returns the number of values. It runs in O(1).
func (h *BinomialHeap[T]) Len() int { return h.size }

// Clear removes every value. It runs in O(1).
func (h *BinomialHeap[T]) Clear() { h.head, h.size = nil, 0 }

// Push adds value. Like incrementing a binary counter, it links the new
// single-node tree with the trees of degree 0, 1, ... while one exists: O(1)
// amortized, O(log n) in the worst case.
func (h *BinomialHeap[T]) Push(value T) {
	x := &binomialNode[T]{value: value}
	for h.head != nil && h.head.degree == x.degree {
		y := h.head
		h.head = y.sibling
		x = h.link(x, y)
	}
	x.sibling = h.head
	h.head = x
	h.size++
}

// Pop removes and returns the smallest value, or (zero, false) when the heap
// is empty. It takes the root holding the minimum out of the root list and
// merges its children back in: O(log n).
func (h *BinomialHeap[T]) Pop() (value T, ok bool) {
	if h.head == nil {
		return value, false
	}
	var minPrev *binomialNode[T]
	minRoot := h.head
	for prev, x := h.head, h.head.sibling; x != nil; prev, x = x, x.sibling {
		if h.compare(x.value, minRoot.value) < 0 {
			minPrev, minRoot = prev, x
		}
	}
	if minPrev == nil {
		h.head = minRoot.sibling
	} else {
		minPrev.sibling = minRoot.sibling
	}
	// The children come in decreasing degree: reverse them into a root list.
	var children *binomialNode[T]
	for c := minRoot.child; c != nil; {
		next := c.sibling
		c.sibling = children
		children = c
		c = next
	}
	h.union(children)
	h.size--
	return minRoot.value, true
}

// Peek returns the smallest value without removing it, or (zero, false) when
// the heap is empty. It scans the roots in O(log n).
func (h *BinomialHeap[T]) Peek() (value T, ok bool) {
	if h.head == nil {
		return value, false
	}
	value = h.head.value
	for x := h.head.sibling; x != nil; x = x.sibling {
		if h.compare(x.value, value) < 0 {
			value = x.value
		}
	}
	return value, true
}

// Merge moves every value of other into h, in O(log n), and leaves other
// empty. Both heaps must order values the same way. It panics if other is h.
func (h *BinomialHeap[T]) Merge(other *BinomialHeap[T]) {
	if other == h {
		panic("heap: merge a heap with itself")
	}
	h.union(other.head)
	h.size += other.size
	other.head, other.size = nil, 0
}

// String lists the values smallest first, like fmt prints a slice. It sorts a
// copy, in O(n log n), and leaves the heap unchanged.
func (h *BinomialHeap[T]) String() string {
	values := make([]T, 0, h.size)
	var stack []*binomialNode[T]
	if h.head != nil {
		stack = append(stack, h.head)
	}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for ; x != nil; x = x.sibling {
			values = append(values, x.value)
			if x.child != nil {
				stack = append(stack, x.child)
			}
		}
	}
	slices.SortFunc(values, h.compare)
	return container.String(slices.Values(values))
}

// link joins two binomial trees of the same degree k into one of degree k+1
// and returns its root: the larger root becomes the first child of the
// smaller one.
func (h *BinomialHeap[T]) link(a, b *binomialNode[T]) *binomialNode[T] {
	if h.compare(b.value, a.value) < 0 {
		a, b = b, a
	}
	b.sibling = a.child
	a.child = b
	a.degree++
	return a
}

// union merges the root list other, in increasing degree, into h's root list,
// then links trees of equal degree until no two roots share one, like the
// carries of a binary addition.
func (h *BinomialHeap[T]) union(other *binomialNode[T]) {
	head := mergeRootLists(h.head, other)
	h.head = head
	if head == nil {
		return
	}
	var prev *binomialNode[T]
	x := head
	for next := x.sibling; next != nil; next = x.sibling {
		// Move on when the degrees differ, or when three roots share a degree:
		// then the last two link and the first stays.
		if x.degree != next.degree || (next.sibling != nil && next.sibling.degree == x.degree) {
			prev, x = x, next
			continue
		}
		rest := next.sibling
		x = h.link(x, next)
		x.sibling = rest
		if prev == nil {
			h.head = x
		} else {
			prev.sibling = x
		}
	}
}

// mergeRootLists merges two root lists sorted by degree into one, like the
// merge step of merge sort.
func mergeRootLists[T any](a, b *binomialNode[T]) *binomialNode[T] {
	var head *binomialNode[T]
	tail := &head
	for a != nil && b != nil {
		if a.degree <= b.degree {
			*tail, a = a, a.sibling
		} else {
			*tail, b = b, b.sibling
		}
		tail = &(*tail).sibling
	}
	if a != nil {
		*tail = a
	} else {
		*tail = b
	}
	return head
}
