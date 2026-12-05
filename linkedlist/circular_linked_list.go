package linkedlist

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ LinkedList[int] = (*CircularLinkedList[int])(nil)

// CircularLinkedList is a LinkedList whose nodes form a ring: the last node
// points back to the first. It only keeps a pointer to the last node (tail),
// since tail.next is the first node (head). Both ends are one step away, so
// it adds at both ends and removes from the front in O(1), and Rotate moves
// the head without moving any value. The standard library's container/ring is
// also a circular list, but it has no head and hands out its elements; this
// one keeps its nodes private.
//
// The zero value is an empty list ready to use.
type CircularLinkedList[T any] struct {
	tail *node[T] // tail.next is the head; nil when the list is empty
	size int
}

// NewCircularLinkedList returns an empty list.
func NewCircularLinkedList[T any]() *CircularLinkedList[T] {
	return &CircularLinkedList[T]{}
}

// PushFront adds value at the front of the list. PushFront runs in O(1).
func (l *CircularLinkedList[T]) PushFront(value T) {
	n := &node[T]{value: value}
	if l.tail == nil {
		n.next = n // a ring of one node points to itself
		l.tail = n
	} else {
		n.next = l.tail.next
		l.tail.next = n
	}
	l.size++
}

// PushBack adds value at the back of the list. PushBack runs in O(1).
func (l *CircularLinkedList[T]) PushBack(value T) {
	// Insert the value as the new head, then move the tail one step forward
	// onto it: the ring is the same, but the new node is now last.
	l.PushFront(value)
	l.tail = l.tail.next
}

// PopFront removes and returns the value at the front of the list, or
// (zero, false) when the list is empty. PopFront runs in O(1).
func (l *CircularLinkedList[T]) PopFront() (value T, ok bool) {
	if l.tail == nil {
		return value, false
	}
	head := l.tail.next
	if head == l.tail {
		l.tail = nil
	} else {
		l.tail.next = head.next
	}
	l.size--
	return head.value, true
}

// Front returns the value at the front of the list, or (zero, false) when the
// list is empty. Front runs in O(1).
func (l *CircularLinkedList[T]) Front() (value T, ok bool) {
	if l.tail == nil {
		return value, false
	}
	return l.tail.next.value, true
}

// Back returns the value at the back of the list, or (zero, false) when the
// list is empty. Back runs in O(1).
func (l *CircularLinkedList[T]) Back() (value T, ok bool) {
	if l.tail == nil {
		return value, false
	}
	return l.tail.value, true
}

// Rotate moves the head n steps forward, so the front value goes to the back
// n times: rotating [1 2 3 4] by 1 gives [2 3 4 1]. n is taken modulo Len,
// and rotating an empty list does nothing. Rotate panics if n is negative.
// Rotate runs in O(n mod Len), so O(Len) at most.
func (l *CircularLinkedList[T]) Rotate(n int) {
	if n < 0 {
		panic("linkedlist: negative rotation")
	}
	if l.size == 0 {
		return
	}
	// Walk with a local variable and store the new tail once: writing l.tail
	// on every step makes each step a pointer store to memory, behind a check
	// for the garbage collector's write barrier.
	tail := l.tail
	for range n % l.size {
		tail = tail.next
	}
	l.tail = tail
}

// Len returns the number of values in the list. Len runs in O(1).
func (l *CircularLinkedList[T]) Len() int {
	return l.size
}

// Clear removes every value from the list. Clear runs in O(1): the ring
// becomes unreachable and the garbage collector frees it.
func (l *CircularLinkedList[T]) Clear() {
	l.tail, l.size = nil, 0
}

// All returns an iterator over the values from front to back, going once
// around the ring. Each step runs in O(1), so a full walk runs in O(n).
func (l *CircularLinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if l.tail == nil {
			return
		}
		n := l.tail.next
		for range l.size {
			if !yield(n.value) {
				return
			}
			n = n.next
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (l *CircularLinkedList[T]) String() string {
	return container.String(l.All())
}
