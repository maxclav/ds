package stack

import (
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/linkedlist"
)

var _ Stack[int] = (*LinkedListStack[int])(nil)

// LinkedListStack is a Stack backed by a linkedlist.SinglyLinkedList whose
// front is the top of the stack. Push and Pop only touch the front node, so
// they run in O(1) without ever copying values, at the cost of one allocation
// per Push. The standard library's container/list could play the same role.
//
// The zero value is an empty stack ready to use.
type LinkedListStack[T any] struct {
	list linkedlist.SinglyLinkedList[T] // front is the top
}

// NewLinkedListStack returns an empty stack.
func NewLinkedListStack[T any]() *LinkedListStack[T] {
	return &LinkedListStack[T]{}
}

// Push adds value on top of the stack. Push runs in O(1).
func (s *LinkedListStack[T]) Push(value T) {
	s.list.PushFront(value)
}

// Pop removes and returns the value on top of the stack, or (zero, false) when
// the stack is empty. Pop runs in O(1).
func (s *LinkedListStack[T]) Pop() (value T, ok bool) {
	return s.list.PopFront()
}

// Peek returns the value on top of the stack without removing it, or
// (zero, false) when the stack is empty. Peek runs in O(1).
func (s *LinkedListStack[T]) Peek() (value T, ok bool) {
	return s.list.Front()
}

// Len returns the number of values in the stack. Len runs in O(1).
func (s *LinkedListStack[T]) Len() int {
	return s.list.Len()
}

// Clear removes every value. Clear runs in O(1): the nodes become
// unreachable and the garbage collector frees them.
func (s *LinkedListStack[T]) Clear() {
	s.list.Clear()
}

// All returns an iterator over the values from the top of the stack down to
// the bottom. Each step runs in O(1), so a full walk runs in O(n).
func (s *LinkedListStack[T]) All() iter.Seq[T] {
	return s.list.All()
}

// String formats the values from the top down like a slice: [3 2 1].
// String runs in O(n).
func (s *LinkedListStack[T]) String() string {
	return container.String(s.All())
}
