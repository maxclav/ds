package queue

import (
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Queue[int] = (*ArrayQueue[int])(nil)

// ArrayQueue is a Queue backed by a slice whose first element is the front of
// the queue: Enqueue appends at the end and Dequeue reslices past the front.
// The standard library has no queue type: a plain slice used with append and
// s[1:] is the idiomatic Go queue, and ArrayQueue wraps exactly that.
//
// Dequeue never moves values: the slot it frees at the start of the backing
// array is zeroed and left behind, and append drops those slots when it
// outgrows the array and copies the live values to a new one.
//
// The zero value is an empty queue ready to use.
type ArrayQueue[T any] struct {
	values []T // front at index 0, back at the end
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
// (zero, false) when the queue is empty. Dequeue runs in O(1).
func (q *ArrayQueue[T]) Dequeue() (value T, ok bool) {
	if len(q.values) == 0 {
		return value, false
	}
	value = q.values[0]
	var zero T
	q.values[0] = zero // drop the reference so the GC can collect it
	q.values = q.values[1:]
	return value, true
}

// Peek returns the value at the front of the queue without removing it, or
// (zero, false) when the queue is empty. Peek runs in O(1).
func (q *ArrayQueue[T]) Peek() (value T, ok bool) {
	if len(q.values) == 0 {
		return value, false
	}
	return q.values[0], true
}

// Len returns the number of values in the queue. Len runs in O(1).
func (q *ArrayQueue[T]) Len() int {
	return len(q.values)
}

// Clear removes every value and releases the backing array. Clear runs in
// O(1).
func (q *ArrayQueue[T]) Clear() {
	q.values = nil
}

// All returns an iterator over the values from front to back, as they are
// when the walk starts. Each step runs in O(1), so a full walk runs in O(n).
func (q *ArrayQueue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		// Read q.values when the walk starts, not when All is called: a
		// Dequeue in between zeroes a slot the older slice still covers.
		slices.Values(q.values)(yield)
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (q *ArrayQueue[T]) String() string {
	return container.String(q.All())
}
