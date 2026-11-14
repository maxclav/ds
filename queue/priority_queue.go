package queue

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/heap"
)

var _ Queue[int] = (*PriorityQueue[int])(nil)

// PriorityQueue is a Queue whose Dequeue returns the smallest value by its
// compare function instead of the oldest one. It wraps a heap.BinaryHeap, so
// Enqueue and Dequeue run in O(log n) and Peek in O(1). Values that compare
// equal come out in no particular order: a binary heap is not stable. Order
// values with a reversed compare to get the largest first. The standard
// library's container/heap is the equivalent, over any heap.Interface.
//
// Build it with NewPriorityQueue or NewPriorityQueueFunc: the zero value has
// no heap and is not usable.
type PriorityQueue[T any] struct {
	heap *heap.BinaryHeap[T]
}

// NewPriorityQueue returns a priority queue of values ordered by cmp.Compare,
// smallest first. It runs in O(n): the values are heapified bottom-up.
func NewPriorityQueue[T cmp.Ordered](values ...T) *PriorityQueue[T] {
	return NewPriorityQueueFunc(cmp.Compare[T], values...)
}

// NewPriorityQueueFunc returns a priority queue of values ordered by compare,
// smallest first. compare returns a negative number when a < b, zero when
// a == b and a positive number when a > b, like cmp.Compare. It panics if
// compare is nil. It runs in O(n): the values are heapified bottom-up.
func NewPriorityQueueFunc[T any](compare func(a, b T) int, values ...T) *PriorityQueue[T] {
	if compare == nil {
		panic("queue: nil compare function")
	}
	return &PriorityQueue[T]{heap: heap.NewBinaryHeapFunc(compare, values...)}
}

// Enqueue adds value. Enqueue runs in O(log n) (amortized, as the heap's slice
// grows).
func (pq *PriorityQueue[T]) Enqueue(value T) {
	if pq.heap == nil {
		panic("queue: PriorityQueue must be created with NewPriorityQueue or NewPriorityQueueFunc")
	}
	pq.heap.Push(value)
}

// Dequeue removes and returns the smallest value, or (zero, false) when the
// queue is empty. Dequeue runs in O(log n).
func (pq *PriorityQueue[T]) Dequeue() (value T, ok bool) {
	return pq.heap.Pop()
}

// Peek returns the smallest value without removing it, or (zero, false) when
// the queue is empty. Peek runs in O(1).
func (pq *PriorityQueue[T]) Peek() (value T, ok bool) {
	return pq.heap.Peek()
}

// Len returns the number of values in the queue. Len runs in O(1).
func (pq *PriorityQueue[T]) Len() int {
	return pq.heap.Len()
}

// Clear removes every value. Clear runs in O(1): the heap drops its slice and
// the garbage collector frees it.
func (pq *PriorityQueue[T]) Clear() {
	pq.heap.Clear()
}

// All returns an iterator over the values in priority order, smallest first,
// and leaves the queue unchanged. It works on a copy of the heap: O(n) to
// take the copy, then O(log n) per value, so a full walk runs in O(n log n)
// and stopping early is cheaper.
func (pq *PriorityQueue[T]) All() iter.Seq[T] {
	return pq.heap.All()
}

// String formats the values in priority order like a slice: [1 2 3]. It works
// on a copy, in O(n log n), and leaves the queue unchanged.
func (pq *PriorityQueue[T]) String() string {
	return container.String(pq.All())
}
