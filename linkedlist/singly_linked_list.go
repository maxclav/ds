package linkedlist

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ LinkedList[int] = (*SinglyLinkedList[int])(nil)

// node is one link of a SinglyLinkedList or a CircularLinkedList.
type node[T any] struct {
	value T
	next  *node[T]
}

// SinglyLinkedList is a LinkedList whose nodes only point forward. It keeps
// pointers to its first node (head) and last node (tail) plus its length, so
// it adds at both ends and removes from the front in O(1).
//
// The zero value is an empty list ready to use.
type SinglyLinkedList[T any] struct {
	head, tail *node[T]
	size       int
}

// NewSinglyLinkedList returns an empty list.
func NewSinglyLinkedList[T any]() *SinglyLinkedList[T] {
	return &SinglyLinkedList[T]{}
}

// PushFront adds value at the front of the list. PushFront runs in O(1).
func (l *SinglyLinkedList[T]) PushFront(value T) {
	n := &node[T]{value: value, next: l.head}
	l.head = n
	if l.tail == nil {
		l.tail = n
	}
	l.size++
}

// PushBack adds value at the back of the list. PushBack runs in O(1).
func (l *SinglyLinkedList[T]) PushBack(value T) {
	n := &node[T]{value: value}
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
func (l *SinglyLinkedList[T]) PopFront() (value T, ok bool) {
	n := l.head
	if n == nil {
		return value, false
	}
	l.head = n.next
	if l.head == nil {
		l.tail = nil
	}
	l.size--
	return n.value, true
}

// Front returns the value at the front of the list, or (zero, false) when the
// list is empty. Front runs in O(1).
func (l *SinglyLinkedList[T]) Front() (value T, ok bool) {
	if l.head == nil {
		return value, false
	}
	return l.head.value, true
}

// Back returns the value at the back of the list, or (zero, false) when the
// list is empty. Back runs in O(1).
func (l *SinglyLinkedList[T]) Back() (value T, ok bool) {
	if l.tail == nil {
		return value, false
	}
	return l.tail.value, true
}

// Reverse reverses the order of the values in place, without allocating.
// Reverse runs in O(n).
func (l *SinglyLinkedList[T]) Reverse() {
	// Walk the list once, turning each next pointer around to point at the
	// node before it. The old head becomes the tail.
	var prev *node[T]
	cur := l.head
	l.tail = l.head
	for cur != nil {
		next := cur.next
		cur.next = prev
		prev, cur = cur, next
	}
	l.head = prev
}

// Len returns the number of values in the list. Len runs in O(1).
func (l *SinglyLinkedList[T]) Len() int {
	return l.size
}

// Clear removes every value from the list. Clear runs in O(1): the nodes
// become unreachable and the garbage collector frees them.
func (l *SinglyLinkedList[T]) Clear() {
	l.head, l.tail, l.size = nil, nil, 0
}

// All returns an iterator over the values from front to back. Each step runs
// in O(1), so a full walk runs in O(n).
func (l *SinglyLinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.value) {
				return
			}
		}
	}
}

// String formats the values from front to back like a slice: [1 2 3].
// String runs in O(n).
func (l *SinglyLinkedList[T]) String() string {
	return container.String(l.All())
}
