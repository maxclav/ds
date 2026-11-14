package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/linkedlist"
)

var _ Deque[int] = (*LinkedListDeque[int])(nil)

// LinkedListDeque is a Deque backed by a linkedlist.DoublyLinkedList: every
// node points to both neighbours, so it adds and removes at both ends in O(1)
// without ever copying values, at the cost of one allocation per push. The
// standard library's container/list is the equivalent.
//
// The zero value is an empty deque ready to use.
type LinkedListDeque[T any] struct {
	list linkedlist.DoublyLinkedList[T]
}

// NewLinkedListDeque returns an empty deque.
func NewLinkedListDeque[T any]() *LinkedListDeque[T] {
	return &LinkedListDeque[T]{}
}

// PushFront adds value at the front. PushFront runs in O(1).
func (d *LinkedListDeque[T]) PushFront(value T) {
	d.list.PushFront(value)
}

// PushBack adds value at the back. PushBack runs in O(1).
func (d *LinkedListDeque[T]) PushBack(value T) {
	d.list.PushBack(value)
}

// Enqueue adds value at the back, like PushBack. Enqueue runs in O(1).
func (d *LinkedListDeque[T]) Enqueue(value T) {
	d.list.PushBack(value)
}

// PopFront removes and returns the value at the front, or (zero, false) when
// the deque is empty. PopFront runs in O(1).
func (d *LinkedListDeque[T]) PopFront() (value T, ok bool) {
	return d.list.PopFront()
}

// PopBack removes and returns the value at the back, or (zero, false) when
// the deque is empty. PopBack runs in O(1).
func (d *LinkedListDeque[T]) PopBack() (value T, ok bool) {
	return d.list.PopBack()
}

// Dequeue removes and returns the value at the front, like PopFront.
// Dequeue runs in O(1).
func (d *LinkedListDeque[T]) Dequeue() (value T, ok bool) {
	return d.list.PopFront()
}

// Front returns the value at the front without removing it, or (zero, false)
// when the deque is empty. Front runs in O(1).
func (d *LinkedListDeque[T]) Front() (value T, ok bool) {
	return d.list.Front()
}

// Back returns the value at the back without removing it, or (zero, false)
// when the deque is empty. Back runs in O(1).
func (d *LinkedListDeque[T]) Back() (value T, ok bool) {
	return d.list.Back()
}

// Peek returns the value at the front without removing it, like Front.
// Peek runs in O(1).
func (d *LinkedListDeque[T]) Peek() (value T, ok bool) {
	return d.list.Front()
}

// Len returns the number of values in the deque. Len runs in O(1).
func (d *LinkedListDeque[T]) Len() int {
	return d.list.Len()
}

// Clear removes every value. Clear runs in O(1): the nodes become
// unreachable and the garbage collector frees them.
func (d *LinkedListDeque[T]) Clear() {
	d.list.Clear()
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (d *LinkedListDeque[T]) All() iter.Seq[T] {
	return d.list.All()
}

// Backward returns an iterator over the values from back to front. Each step
// runs in O(1), so a full walk runs in O(n).
func (d *LinkedListDeque[T]) Backward() iter.Seq[T] {
	return d.list.Backward()
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (d *LinkedListDeque[T]) String() string {
	return container.String(d.All())
}
