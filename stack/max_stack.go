package stack

import (
	"cmp"
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Stack[int] = (*MaxStack[int])(nil)

// MaxStack is a Stack that also returns its largest value in O(1), the mirror
// image of MinStack (LeetCode 716 without popMax). Next to the stack of values
// it keeps an auxiliary stack of maximums of the same height: the entry at
// height i is the maximum of the values from the bottom up to height i. Push
// stacks the larger of the new value and the current maximum, and Pop removes
// one entry from each stack, so the maximum of whatever is left is always on
// top of the auxiliary stack.
//
// When several values compare equal, Max returns the one pushed first.
//
// Create a MaxStack with NewMaxStack or NewMaxStackFunc: the zero value has no
// order and panics on Push.
type MaxStack[T any] struct {
	stack   ArrayStack[T] // the values
	maxs    ArrayStack[T] // at height i, the maximum of stack up to height i
	compare func(a, b T) int
}

// NewMaxStack returns an empty MaxStack ordered by cmp.Compare.
func NewMaxStack[T cmp.Ordered]() *MaxStack[T] {
	return NewMaxStackFunc(cmp.Compare[T])
}

// NewMaxStackFunc returns an empty MaxStack ordered by compare, which returns
// a negative number when a < b, zero when a == b and a positive number when
// a > b, like cmp.Compare. It panics if compare is nil.
func NewMaxStackFunc[T any](compare func(a, b T) int) *MaxStack[T] {
	if compare == nil {
		panic("stack: nil compare function")
	}
	return &MaxStack[T]{compare: compare}
}

// Push adds value on top of the stack. Push runs in amortized O(1).
func (s *MaxStack[T]) Push(value T) {
	if s.compare == nil {
		panic("stack: MaxStack must be created with NewMaxStack or NewMaxStackFunc")
	}
	m, ok := s.maxs.Peek()
	if !ok || s.compare(value, m) > 0 {
		m = value
	}
	s.stack.Push(value)
	s.maxs.Push(m)
}

// Pop removes and returns the value on top of the stack, or (zero, false) when
// the stack is empty. Pop runs in O(1).
func (s *MaxStack[T]) Pop() (value T, ok bool) {
	s.maxs.Pop()
	return s.stack.Pop()
}

// Peek returns the value on top of the stack without removing it, or
// (zero, false) when the stack is empty. Peek runs in O(1).
func (s *MaxStack[T]) Peek() (value T, ok bool) {
	return s.stack.Peek()
}

// Max returns the largest value in the stack, or (zero, false) when the stack
// is empty. Max runs in O(1).
func (s *MaxStack[T]) Max() (value T, ok bool) {
	return s.maxs.Peek()
}

// Len returns the number of values in the stack. Len runs in O(1).
func (s *MaxStack[T]) Len() int {
	return s.stack.Len()
}

// Clear removes every value and releases the backing arrays. Clear runs in
// O(1).
func (s *MaxStack[T]) Clear() {
	s.stack.Clear()
	s.maxs.Clear()
}

// All returns an iterator over the values from the top of the stack down to
// the bottom. Each step runs in O(1), so a full walk runs in O(n).
func (s *MaxStack[T]) All() iter.Seq[T] {
	return s.stack.All()
}

// String formats the values from the top down like a slice: [3 2 1].
// String runs in O(n).
func (s *MaxStack[T]) String() string {
	return container.String(s.All())
}
