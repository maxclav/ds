package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/linkedlist"
)

var _ Queue[int] = (*LinkedListQueue[int])(nil)

// LinkedListQueue is a Queue backed by a linkedlist.SinglyLinkedList whose
// front is the front of the queue. Enqueue adds a node after the tail and
// Dequeue removes the head, both in O(1) without ever copying values, at the
// cost of one allocation per Enqueue. The standard library's container/list
// could play the same role.
//
// The zero value is an empty queue ready to use.
type LinkedListQueue[T any] struct {
	list linkedlist.SinglyLinkedList[T] // front of the list is the front of the queue
}

// NewLinkedListQueue returns an empty queue.
func NewLinkedListQueue[T any]() *LinkedListQueue[T] {
	return &LinkedListQueue[T]{}
}

// Enqueue adds value at the back of the queue. Enqueue runs in O(1).
func (q *LinkedListQueue[T]) Enqueue(value T) {
	q.list.PushBack(value)
}

// Dequeue removes and returns the value at the front of the queue, or
// (zero, false) when the queue is empty. Dequeue runs in O(1).
func (q *LinkedListQueue[T]) Dequeue() (value T, ok bool) {
	return q.list.PopFront()
}

// Peek returns the value at the front of the queue without removing it, or
// (zero, false) when the queue is empty. Peek runs in O(1).
func (q *LinkedListQueue[T]) Peek() (value T, ok bool) {
	return q.list.Front()
}

// Len returns the number of values in the queue. Len runs in O(1).
func (q *LinkedListQueue[T]) Len() int {
	return q.list.Len()
}

// Clear removes every value. Clear runs in O(1): the nodes become
// unreachable and the garbage collector frees them.
func (q *LinkedListQueue[T]) Clear() {
	q.list.Clear()
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (q *LinkedListQueue[T]) All() iter.Seq[T] {
	return q.list.All()
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (q *LinkedListQueue[T]) String() string {
	return container.String(q.All())
}
