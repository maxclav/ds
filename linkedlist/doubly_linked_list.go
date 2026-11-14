package linkedlist

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ LinkedList[int] = (*DoublyLinkedList[int])(nil)

// doublyNode is one link of a DoublyLinkedList.
type doublyNode[T any] struct {
	value      T
	prev, next *doublyNode[T]
}

// DoublyLinkedList is a LinkedList whose nodes point both forward and
// backward, so it adds and removes at both ends in O(1) and walks in both
// directions. The standard library's container/list is also a doubly linked
// list, but it hands out its elements; this one keeps its nodes private.
//
// The zero value is an empty list ready to use.
type DoublyLinkedList[T any] struct {
	head, tail *doublyNode[T]
	size       int
}

// NewDoublyLinkedList returns an empty list.
func NewDoublyLinkedList[T any]() *DoublyLinkedList[T] {
	return &DoublyLinkedList[T]{}
}

// PushFront adds value at the front of the list. PushFront runs in O(1).
func (l *DoublyLinkedList[T]) PushFront(value T) {
	n := &doublyNode[T]{value: value, next: l.head}
	if l.head == nil {
		l.tail = n
	} else {
		l.head.prev = n
	}
	l.head = n
	l.size++
}

// PushBack adds value at the back of the list. PushBack runs in O(1).
func (l *DoublyLinkedList[T]) PushBack(value T) {
	n := &doublyNode[T]{value: value, prev: l.tail}
	if l.tail == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.size++
}

// PopFront removes and returns the value at the front of the list, or
// (zero, false) when the list is empty. PopFront runs in O(1).
func (l *DoublyLinkedList[T]) PopFront() (value T, ok bool) {
	n := l.head
	if n == nil {
		return value, false
	}
	l.head = n.next
	if l.head == nil {
		l.tail = nil
	} else {
		l.head.prev = nil
	}
	l.size--
	return n.value, true
}

// PopBack removes and returns the value at the back of the list, or
// (zero, false) when the list is empty. PopBack runs in O(1).
func (l *DoublyLinkedList[T]) PopBack() (value T, ok bool) {
	n := l.tail
	if n == nil {
		return value, false
	}
	l.tail = n.prev
	if l.tail == nil {
		l.head = nil
	} else {
		l.tail.next = nil
	}
	l.size--
	return n.value, true
}

// Front returns the value at the front of the list, or (zero, false) when the
// list is empty. Front runs in O(1).
func (l *DoublyLinkedList[T]) Front() (value T, ok bool) {
	if l.head == nil {
		return value, false
	}
	return l.head.value, true
}

// Back returns the value at the back of the list, or (zero, false) when the
// list is empty. Back runs in O(1).
func (l *DoublyLinkedList[T]) Back() (value T, ok bool) {
	if l.tail == nil {
		return value, false
	}
	return l.tail.value, true
}

// Reverse reverses the order of the values in place, without allocating.
// Reverse runs in O(n).
func (l *DoublyLinkedList[T]) Reverse() {
	// Swap the two pointers of every node, then swap head and tail. After
	// the swap, the old next pointer is in prev, so that is how to advance.
	for n := l.head; n != nil; n = n.prev {
		n.prev, n.next = n.next, n.prev
	}
	l.head, l.tail = l.tail, l.head
}

// Len returns the number of values in the list. Len runs in O(1).
func (l *DoublyLinkedList[T]) Len() int {
	return l.size
}

// Clear removes every value from the list. Clear runs in O(1): the nodes
// become unreachable and the garbage collector frees them.
func (l *DoublyLinkedList[T]) Clear() {
	l.head, l.tail, l.size = nil, nil, 0
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (l *DoublyLinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.value) {
				return
			}
		}
	}
}

// Backward returns an iterator over the values from back to front. Each step
// runs in O(1), so a full walk runs in O(n).
func (l *DoublyLinkedList[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.tail; n != nil; n = n.prev {
			if !yield(n.value) {
				return
			}
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (l *DoublyLinkedList[T]) String() string {
	return container.String(l.All())
}
