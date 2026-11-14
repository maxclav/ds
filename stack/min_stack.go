package stack

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Stack[int] = (*MinStack[int])(nil)

// MinStack is a Stack that also returns its smallest value in O(1) (LeetCode
// 155). Next to the stack of values it keeps an auxiliary stack of minimums of
// the same height: the entry at height i is the minimum of the values from the
// bottom up to height i. Push stacks the smaller of the new value and the
// current minimum, and Pop removes one entry from each stack, so the minimum
// of whatever is left is always on top of the auxiliary stack.
//
// When several values compare equal, Min returns the one pushed first.
//
// Create a MinStack with NewMinStack or NewMinStackFunc: the zero value has no
// order and panics on Push.
type MinStack[T any] struct {
	stack   ArrayStack[T] // the values
	mins    ArrayStack[T] // at height i, the minimum of stack up to height i
	compare func(a, b T) int
}

// NewMinStack returns an empty MinStack ordered by cmp.Compare.
func NewMinStack[T cmp.Ordered]() *MinStack[T] {
	return NewMinStackFunc(cmp.Compare[T])
}

// NewMinStackFunc returns an empty MinStack ordered by compare, which returns
// a negative number when a < b, zero when a == b and a positive number when
// a > b, like cmp.Compare. It panics if compare is nil.
func NewMinStackFunc[T any](compare func(a, b T) int) *MinStack[T] {
	if compare == nil {
		panic("stack: nil compare function")
	}
	return &MinStack[T]{compare: compare}
}

// Push adds value on top of the stack. Push runs in amortized O(1).
func (s *MinStack[T]) Push(value T) {
	if s.compare == nil {
		panic("stack: MinStack must be created with NewMinStack or NewMinStackFunc")
	}
	m, ok := s.mins.Peek()
	if !ok || s.compare(value, m) < 0 {
		m = value
	}
	s.stack.Push(value)
	s.mins.Push(m)
}

// Pop removes and returns the value on top of the stack, or (zero, false) when
// the stack is empty. Pop runs in O(1).
func (s *MinStack[T]) Pop() (value T, ok bool) {
	s.mins.Pop()
	return s.stack.Pop()
}

// Peek returns the value on top of the stack without removing it, or
// (zero, false) when the stack is empty. Peek runs in O(1).
func (s *MinStack[T]) Peek() (value T, ok bool) {
	return s.stack.Peek()
}

// Min returns the smallest value in the stack, or (zero, false) when the stack
// is empty. Min runs in O(1).
func (s *MinStack[T]) Min() (value T, ok bool) {
	return s.mins.Peek()
}

// Len returns the number of values in the stack. Len runs in O(1).
func (s *MinStack[T]) Len() int {
	return s.stack.Len()
}

// Clear removes every value and releases the backing arrays. Clear runs in
// O(1).
func (s *MinStack[T]) Clear() {
	s.stack.Clear()
	s.mins.Clear()
}

// All returns an iterator over the values from the top of the stack down to
// the bottom. Each step runs in O(1), so a full walk runs in O(n).
func (s *MinStack[T]) All() iter.Seq[T] {
	return s.stack.All()
}

// String formats the values from the top down like a slice: [3 2 1].
// String runs in O(n).
func (s *MinStack[T]) String() string {
	return container.String(s.All())
}
