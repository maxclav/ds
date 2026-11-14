package heap

import (
	"cmp"
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Heap[int] = (*BinaryHeap[int])(nil)

// BinaryHeap is a min-heap stored in a slice as a complete binary tree: the
// children of index i are at 2i+1 and 2i+2, and no value is smaller than its
// parent, so the smallest value sits at index 0. The standard library's
// container/heap runs the same algorithm over any heap.Interface; this one is
// generic and owns its slice. Build it with NewBinaryHeap or
// NewBinaryHeapFunc: the zero value has no compare function and is not usable.
type BinaryHeap[T any] struct {
	values  []T
	compare func(a, b T) int
}

// NewBinaryHeap returns a min-heap of values ordered by cmp.Compare. It runs
// in O(n): the values are heapified bottom-up.
func NewBinaryHeap[T cmp.Ordered](values ...T) *BinaryHeap[T] {
	return NewBinaryHeapFunc(cmp.Compare[T], values...)
}

// NewBinaryHeapFunc returns a heap of values ordered by compare, which returns
// a negative number when a < b, zero when a == b and a positive number when
// a > b, like cmp.Compare. A reversed compare gives a max-heap. It runs in
// O(n): sifting down every parent from the last one up to the root costs O(n)
// in total, less than n pushes in O(n log n).
func NewBinaryHeapFunc[T any](compare func(a, b T) int, values ...T) *BinaryHeap[T] {
	mustCompare(compare)
	h := &BinaryHeap[T]{values: slices.Clone(values), compare: compare}
	for i := len(h.values)/2 - 1; i >= 0; i-- {
		h.down(i)
	}
	return h
}

// Len returns the number of values. It runs in O(1).
func (h *BinaryHeap[T]) Len() int { return len(h.values) }

// Clear removes every value. It runs in O(1).
func (h *BinaryHeap[T]) Clear() { h.values = nil }

// Push adds value. It runs in O(log n) (amortized, as the slice grows).
func (h *BinaryHeap[T]) Push(value T) {
	h.values = append(h.values, value)
	h.up(len(h.values) - 1)
}

// Pop removes and returns the smallest value, or (zero, false) when the heap
// is empty. It runs in O(log n).
func (h *BinaryHeap[T]) Pop() (value T, ok bool) {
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
func (h *BinaryHeap[T]) Peek() (value T, ok bool) {
	if len(h.values) == 0 {
		return value, false
	}
	return h.values[0], true
}

// All yields the values smallest first and leaves the heap unchanged. It pops
// from a copy taken when the iteration starts: O(n) to start, then O(log n)
// per value, so stopping early is cheaper than a full O(n log n) sort.
func (h *BinaryHeap[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		c := BinaryHeap[T]{values: slices.Clone(h.values), compare: h.compare}
		for {
			v, ok := c.Pop()
			if !ok || !yield(v) {
				return
			}
		}
	}
}

// String lists the values smallest first, like fmt prints a slice. It works
// on a copy, in O(n log n), and leaves the heap unchanged.
func (h *BinaryHeap[T]) String() string { return container.String(h.All()) }

// up moves the value at i toward the root while it is smaller than its parent.
func (h *BinaryHeap[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.compare(h.values[i], h.values[parent]) >= 0 {
			return
		}
		h.values[i], h.values[parent] = h.values[parent], h.values[i]
		i = parent
	}
}

// down moves the value at i toward the leaves while a child is smaller.
func (h *BinaryHeap[T]) down(i int) {
	n := len(h.values)
	for {
		smallest := i
		if left := 2*i + 1; left < n && h.compare(h.values[left], h.values[smallest]) < 0 {
			smallest = left
		}
		if right := 2*i + 2; right < n && h.compare(h.values[right], h.values[smallest]) < 0 {
			smallest = right
		}
		if smallest == i {
			return
		}
		h.values[i], h.values[smallest] = h.values[smallest], h.values[i]
		i = smallest
	}
}
