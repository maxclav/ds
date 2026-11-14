package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Deque[int] = (*CircularBuffer[int])(nil)

// CircularBuffer is a Deque with a fixed capacity, stored in a ring buffer: a
// slice of Cap slots where the values run from index head onward and wrap
// around to index 0. Both ends move by updating an index instead of shifting
// values, and nothing is allocated after NewCircularBuffer, so every
// operation but Clear runs in O(1).
//
// It is the circular queue of LeetCode 622 and the circular deque of LeetCode
// 641, with one difference: those reject a push when full, while
// CircularBuffer overwrites. When full, PushBack and Enqueue overwrite the
// front value and PushFront overwrites the back value, so the buffer keeps
// the last Cap values pushed, like Python's deque(maxlen=n). Check IsFull
// first to reject pushes instead. The standard library's container/ring is a
// circular linked list, not a buffer.
//
// Build it with NewCircularBuffer: the zero value has no capacity, and
// pushing into it panics.
type CircularBuffer[T any] struct {
	values []T // the ring; len(values) is the capacity
	head   int // index of the front value
	size   int // number of values, from head onward
}

// NewCircularBuffer returns an empty buffer holding at most capacity values.
// It panics if capacity < 1. It runs in O(capacity).
func NewCircularBuffer[T any](capacity int) *CircularBuffer[T] {
	if capacity < 1 {
		panic("queue: CircularBuffer capacity must be at least 1")
	}
	return &CircularBuffer[T]{values: make([]T, capacity)}
}

// index returns the slot of the i-th value from the front, wrapping around
// the end of the ring. It panics on the zero value, which has no slot.
func (b *CircularBuffer[T]) index(i int) int {
	if len(b.values) == 0 {
		panic("queue: CircularBuffer must be created with NewCircularBuffer")
	}
	return (b.head + i) % len(b.values)
}

// PushBack adds value at the back. When the buffer is full, the value takes
// the slot of the front value, which is lost. PushBack runs in O(1).
func (b *CircularBuffer[T]) PushBack(value T) {
	b.values[b.index(b.size)] = value // when full, index(size) is head
	if b.IsFull() {
		b.head = b.index(1) // the old front was overwritten: the next one leads
	} else {
		b.size++
	}
}

// PushFront adds value at the front. When the buffer is full, the value takes
// the slot of the back value, which is lost. PushFront runs in O(1).
func (b *CircularBuffer[T]) PushFront(value T) {
	b.head = b.index(len(b.values) - 1) // one slot back, wrapping around
	b.values[b.head] = value            // when full, this slot held the back value
	if !b.IsFull() {
		b.size++
	}
}

// Enqueue adds value at the back, like PushBack: when the buffer is full it
// overwrites the front value. Enqueue runs in O(1).
func (b *CircularBuffer[T]) Enqueue(value T) {
	b.PushBack(value)
}

// PopFront removes and returns the value at the front, or (zero, false) when
// the buffer is empty. PopFront runs in O(1).
func (b *CircularBuffer[T]) PopFront() (value T, ok bool) {
	if b.size == 0 {
		return value, false
	}
	value = b.values[b.head]
	var zero T
	b.values[b.head] = zero // drop the reference so the GC can collect it
	b.head = b.index(1)
	b.size--
	return value, true
}

// PopBack removes and returns the value at the back, or (zero, false) when
// the buffer is empty. PopBack runs in O(1).
func (b *CircularBuffer[T]) PopBack() (value T, ok bool) {
	if b.size == 0 {
		return value, false
	}
	i := b.index(b.size - 1)
	value = b.values[i]
	var zero T
	b.values[i] = zero // drop the reference so the GC can collect it
	b.size--
	return value, true
}

// Dequeue removes and returns the value at the front, like PopFront.
// Dequeue runs in O(1).
func (b *CircularBuffer[T]) Dequeue() (value T, ok bool) {
	return b.PopFront()
}

// Front returns the value at the front without removing it, or (zero, false)
// when the buffer is empty. Front runs in O(1).
func (b *CircularBuffer[T]) Front() (value T, ok bool) {
	if b.size == 0 {
		return value, false
	}
	return b.values[b.head], true
}

// Back returns the value at the back without removing it, or (zero, false)
// when the buffer is empty. Back runs in O(1).
func (b *CircularBuffer[T]) Back() (value T, ok bool) {
	if b.size == 0 {
		return value, false
	}
	return b.values[b.index(b.size-1)], true
}

// Peek returns the value at the front without removing it, like Front.
// Peek runs in O(1).
func (b *CircularBuffer[T]) Peek() (value T, ok bool) {
	return b.Front()
}

// Len returns the number of values in the buffer. Len runs in O(1).
func (b *CircularBuffer[T]) Len() int {
	return b.size
}

// Cap returns the most values the buffer holds, as given to
// NewCircularBuffer. Cap runs in O(1).
func (b *CircularBuffer[T]) Cap() int {
	return len(b.values)
}

// IsFull reports whether the buffer holds Cap values, so that the next push
// overwrites a value. IsFull runs in O(1).
func (b *CircularBuffer[T]) IsFull() bool {
	return b.size == len(b.values)
}

// Clear removes every value and keeps the capacity. Clear runs in O(Cap): it
// zeroes every slot so the GC can collect the values.
func (b *CircularBuffer[T]) Clear() {
	clear(b.values)
	b.head, b.size = 0, 0
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (b *CircularBuffer[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range b.size {
			// Stop cleanly when the loop body pops or clears.
			if i >= b.size || !yield(b.values[b.index(i)]) {
				return
			}
		}
	}
}

// Backward returns an iterator over the values from back to front. Each step
// runs in O(1), so a full walk runs in O(n).
func (b *CircularBuffer[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		// min keeps i in range when the loop body pops or clears.
		for i := b.size - 1; i >= 0; i = min(i, b.size) - 1 {
			if !yield(b.values[b.index(i)]) {
				return
			}
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (b *CircularBuffer[T]) String() string {
	return container.String(b.All())
}
