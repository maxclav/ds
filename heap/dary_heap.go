package heap

import (
	"cmp"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Heap[int] = (*DaryHeap[int])(nil)

// DaryHeap is a BinaryHeap with d children per node: the children of index i
// are at d*i+1 through d*i+d. A wider node makes the tree shallower, so Push
// gets cheaper, O(log_d n), while Pop compares up to d children per level,
// O(d log_d n). A 4-ary heap often beats a binary one in practice because the
// children of a node share cache lines. container/heap is the d = 2 case.
// Build it with NewDaryHeap or NewDaryHeapFunc: the zero value is not usable.
type DaryHeap[T any] struct {
	d       int
	values  []T
	compare func(a, b T) int
}

// NewDaryHeap returns a min-heap with d children per node holding values,
// ordered by cmp.Compare. It panics if d < 2. It runs in O(n): the values are
// heapified bottom-up.
func NewDaryHeap[T cmp.Ordered](d int, values ...T) *DaryHeap[T] {
	return NewDaryHeapFunc(d, cmp.Compare[T], values...)
}

// NewDaryHeapFunc returns a heap with d children per node holding values,
// ordered by compare (negative when a < b, zero when equal, positive when
// a > b, like cmp.Compare). A reversed compare gives a max-heap. It panics if
// d < 2. It runs in O(n): the values are heapified bottom-up.
func NewDaryHeapFunc[T any](d int, compare func(a, b T) int, values ...T) *DaryHeap[T] {
	mustCompare(compare)
	if d < 2 {
		panic("heap: d must be at least 2")
	}
	h := &DaryHeap[T]{d: d, values: slices.Clone(values), compare: compare}
	if n := len(h.values); n > 1 {
		for i := (n - 2) / d; i >= 0; i-- { // from the last parent up to the root
			h.down(i)
		}
	}
	return h
}

// Len returns the number of values. It runs in O(1).
func (h *DaryHeap[T]) Len() int { return len(h.values) }

// Clear removes every value. It runs in O(1).
func (h *DaryHeap[T]) Clear() { h.values = nil }

// Push adds value. It runs in O(log_d n) (amortized, as the slice grows).
func (h *DaryHeap[T]) Push(value T) {
	h.values = append(h.values, value)
	h.up(len(h.values) - 1)
}

// Pop removes and returns the smallest value, or (zero, false) when the heap
// is empty. It runs in O(d log_d n).
func (h *DaryHeap[T]) Pop() (value T, ok bool) {
	if len(h.values) == 0 {
		return value, false
	}
	value = h.values[0]
	last := len(h.values) - 1
	h.values[0] = h.values[last]
	var zero T
	h.values[last] = zero // let the GC collect what it referenced
	h.values = h.values[:last]
	if last > 0 {
		h.down(0)
	}
	return value, true
}

// Peek returns the smallest value without removing it, or (zero, false) when
// the heap is empty. It runs in O(1).
func (h *DaryHeap[T]) Peek() (value T, ok bool) {
	if len(h.values) == 0 {
		return value, false
	}
	return h.values[0], true
}

// String lists the values smallest first, like fmt prints a slice. It sorts a
// copy, in O(n log n), and leaves the heap unchanged.
func (h *DaryHeap[T]) String() string {
	values := slices.Clone(h.values)
	slices.SortFunc(values, h.compare)
	return container.String(slices.Values(values))
}

// up moves the value at i toward the root while it is smaller than its parent.
func (h *DaryHeap[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / h.d
		if h.compare(h.values[i], h.values[parent]) >= 0 {
			return
		}
		h.values[i], h.values[parent] = h.values[parent], h.values[i]
		i = parent
	}
}

// down moves the value at i toward the leaves while a child is smaller. The
// bounds are written so that d*i never overflows, even for a huge d.
func (h *DaryHeap[T]) down(i int) {
	n := len(h.values)
	for i <= (n-2)/h.d { // i has at least one child
		first, smallest := h.d*i+1, i
		for c := first; c < first+min(h.d, n-first); c++ {
			if h.compare(h.values[c], h.values[smallest]) < 0 {
				smallest = c
			}
		}
		if smallest == i {
			return
		}
		h.values[i], h.values[smallest] = h.values[smallest], h.values[i]
		i = smallest
	}
}
