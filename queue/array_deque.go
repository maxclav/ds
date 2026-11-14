package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Deque[int] = (*ArrayDeque[int])(nil)

// ArrayDeque is a Deque backed by a growable ring buffer: the values sit in a
// slice from index head onward and wrap around to index 0, so both ends move
// by updating an index instead of shifting values. The capacity is a power of
// two, so wrapping around is a bit mask instead of a division, and it doubles
// when the ring is full. That makes PushFront, PushBack and Enqueue amortized
// O(1), and every other operation O(1). The standard library has no deque:
// container/list can serve as one, at the cost of one allocation per value.
// Java's ArrayDeque and Rust's VecDeque use this same design.
//
// Pops never shrink the ring, so memory stays at the peak size until Clear
// releases it.
//
// The zero value is an empty deque ready to use.
type ArrayDeque[T any] struct {
	values []T // the ring; len(values) is 0 or a power of two
	head   int // index of the front value
	size   int // number of values, from head onward
}

// NewArrayDeque returns an empty deque.
func NewArrayDeque[T any]() *ArrayDeque[T] {
	return &ArrayDeque[T]{}
}

// index returns the slot of the i-th value from the front, wrapping around
// the end of the ring. len(d.values) is a power of two, so the mask
// len(d.values)-1 keeps the low bits: the remainder of the division.
func (d *ArrayDeque[T]) index(i int) int {
	return (d.head + i) & (len(d.values) - 1)
}

// grow doubles the capacity of the ring, starting at 8, and moves the values
// to the start of the new slice. It is only called when the ring is full, so
// the values run from head to the end of the slice, then from index 0 up to
// head. It runs in O(n).
func (d *ArrayDeque[T]) grow() {
	values := make([]T, max(8, 2*len(d.values)))
	n := copy(values, d.values[d.head:])
	copy(values[n:], d.values[:d.head])
	d.values = values
	d.head = 0
}

// PushBack adds value at the back. PushBack runs in amortized O(1): when the
// ring is full it doubles, which copies the n values once every n pushes.
func (d *ArrayDeque[T]) PushBack(value T) {
	if d.size == len(d.values) {
		d.grow()
	}
	d.values[d.index(d.size)] = value
	d.size++
}

// PushFront adds value at the front. PushFront runs in amortized O(1): when
// the ring is full it doubles, which copies the n values once every n pushes.
func (d *ArrayDeque[T]) PushFront(value T) {
	if d.size == len(d.values) {
		d.grow()
	}
	d.head = d.index(len(d.values) - 1) // one slot back, wrapping around
	d.values[d.head] = value
	d.size++
}

// Enqueue adds value at the back, like PushBack. Enqueue runs in amortized
// O(1).
func (d *ArrayDeque[T]) Enqueue(value T) {
	d.PushBack(value)
}

// PopFront removes and returns the value at the front, or (zero, false) when
// the deque is empty. PopFront runs in O(1).
func (d *ArrayDeque[T]) PopFront() (value T, ok bool) {
	if d.size == 0 {
		return value, false
	}
	value = d.values[d.head]
	var zero T
	d.values[d.head] = zero // drop the reference so the GC can collect it
	d.head = d.index(1)
	d.size--
	return value, true
}

// PopBack removes and returns the value at the back, or (zero, false) when
// the deque is empty. PopBack runs in O(1).
func (d *ArrayDeque[T]) PopBack() (value T, ok bool) {
	if d.size == 0 {
		return value, false
	}
	i := d.index(d.size - 1)
	value = d.values[i]
	var zero T
	d.values[i] = zero // drop the reference so the GC can collect it
	d.size--
	return value, true
}

// Dequeue removes and returns the value at the front, like PopFront.
// Dequeue runs in O(1).
func (d *ArrayDeque[T]) Dequeue() (value T, ok bool) {
	return d.PopFront()
}

// Front returns the value at the front without removing it, or (zero, false)
// when the deque is empty. Front runs in O(1).
func (d *ArrayDeque[T]) Front() (value T, ok bool) {
	if d.size == 0 {
		return value, false
	}
	return d.values[d.head], true
}

// Back returns the value at the back without removing it, or (zero, false)
// when the deque is empty. Back runs in O(1).
func (d *ArrayDeque[T]) Back() (value T, ok bool) {
	if d.size == 0 {
		return value, false
	}
	return d.values[d.index(d.size-1)], true
}

// Peek returns the value at the front without removing it, like Front.
// Peek runs in O(1).
func (d *ArrayDeque[T]) Peek() (value T, ok bool) {
	return d.Front()
}

// Len returns the number of values in the deque. Len runs in O(1).
func (d *ArrayDeque[T]) Len() int {
	return d.size
}

// Clear removes every value and releases the ring. Clear runs in O(1).
func (d *ArrayDeque[T]) Clear() {
	d.values = nil
	d.head, d.size = 0, 0
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (d *ArrayDeque[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range d.size {
			// Stop cleanly when the loop body pops or clears.
			if i >= d.size || !yield(d.values[d.index(i)]) {
				return
			}
		}
	}
}

// Backward returns an iterator over the values from back to front. Each step
// runs in O(1), so a full walk runs in O(n).
func (d *ArrayDeque[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		// min keeps i in range when the loop body pops or clears.
		for i := d.size - 1; i >= 0; i = min(i, d.size) - 1 {
			if !yield(d.values[d.index(i)]) {
				return
			}
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (d *ArrayDeque[T]) String() string {
	return container.String(d.All())
}
