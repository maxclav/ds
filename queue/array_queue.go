package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Queue[int] = (*ArrayQueue[int])(nil)

// ArrayQueue is a Queue backed by a slice and the index of its front value:
// Enqueue appends at the end and Dequeue moves the index one step forward.
// The standard library has no queue type: a plain slice with a head index is
// the idiomatic Go queue, and ArrayQueue wraps exactly that.
//
// Dequeue leaves an empty slot before the front value. Once those slots are
// at least half of the slice, Dequeue copies the values back to the start of
// it, so the slice is never more than twice as long as the queue and append
// reuses the backing array instead of reallocating it. Dequeue never shrinks
// the backing array, so memory stays at the peak size until Clear releases
// it.
//
// The zero value is an empty queue ready to use.
type ArrayQueue[T any] struct {
	values []T // the queue is values[head:], front first
	head   int // index of the front value; the slots before it are empty
}

// NewArrayQueue returns an empty queue.
func NewArrayQueue[T any]() *ArrayQueue[T] {
	return &ArrayQueue[T]{}
}

// Enqueue adds value at the back of the queue. Enqueue runs in amortized O(1):
// append grows the backing array geometrically when it is full.
func (q *ArrayQueue[T]) Enqueue(value T) {
	q.values = append(q.values, value)
}

// Dequeue removes and returns the value at the front of the queue, or
// (zero, false) when the queue is empty. Dequeue runs in amortized O(1): a
// compaction copies at most as many values as the Dequeue calls since the
// last one.
func (q *ArrayQueue[T]) Dequeue() (value T, ok bool) {
	if q.head == len(q.values) {
		return value, false
	}
	value = q.values[q.head]
	var zero T
	q.values[q.head] = zero // drop the reference so the GC can collect it
	q.head++
	// ponytail: the backing array never shrinks, so a queue that once held a
	// million values keeps that memory; allocate a smaller slice here when
	// cap(q.values) is far above the length if a queue must give memory back.
	if 2*q.head >= len(q.values) {
		// Move the live values to the front, then zero the slots they left
		// behind, which would otherwise keep references the GC cannot free.
		n := copy(q.values, q.values[q.head:])
		clear(q.values[n:])
		q.values = q.values[:n]
		q.head = 0
	}
	return value, true
}

// Peek returns the value at the front of the queue without removing it, or
// (zero, false) when the queue is empty. Peek runs in O(1).
func (q *ArrayQueue[T]) Peek() (value T, ok bool) {
	if q.head == len(q.values) {
		return value, false
	}
	return q.values[q.head], true
}

// Len returns the number of values in the queue. Len runs in O(1).
func (q *ArrayQueue[T]) Len() int {
	return len(q.values) - q.head
}

// Clear removes every value and releases the backing array. Clear runs in
// O(1).
func (q *ArrayQueue[T]) Clear() {
	q.values = nil
	q.head = 0
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (q *ArrayQueue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range q.Len() {
			// Stop cleanly when the loop body dequeues or clears.
			if i >= q.Len() || !yield(q.values[q.head+i]) {
				return
			}
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (q *ArrayQueue[T]) String() string {
	return container.String(q.All())
}
