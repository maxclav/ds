package stack

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Stack[int] = (*ArrayStack[int])(nil)

// ArrayStack is a Stack backed by a slice whose last element is the top of the
// stack, so Push and Pop only ever touch the end of the slice. The standard
// library has no stack type: a plain slice used with append and s[:len(s)-1]
// is the idiomatic Go stack, and ArrayStack wraps exactly that.
//
// Pop never shrinks the backing array, so memory stays at the peak size until
// Clear releases it.
//
// The zero value is an empty stack ready to use.
type ArrayStack[T any] struct {
	values []T // bottom at index 0, top at the end
}

// NewArrayStack returns an empty stack.
func NewArrayStack[T any]() *ArrayStack[T] {
	return &ArrayStack[T]{}
}

// Push adds value on top of the stack. Push runs in amortized O(1): append
// grows the backing array geometrically when it is full.
func (s *ArrayStack[T]) Push(value T) {
	s.values = append(s.values, value)
}

// Pop removes and returns the value on top of the stack, or (zero, false) when
// the stack is empty. Pop runs in O(1).
func (s *ArrayStack[T]) Pop() (value T, ok bool) {
	n := len(s.values)
	if n == 0 {
		return value, false
	}
	value = s.values[n-1]
	var zero T
	s.values[n-1] = zero // drop the reference so the GC can collect it
	s.values = s.values[:n-1]
	return value, true
}

// Peek returns the value on top of the stack without removing it, or
// (zero, false) when the stack is empty. Peek runs in O(1).
func (s *ArrayStack[T]) Peek() (value T, ok bool) {
	if len(s.values) == 0 {
		return value, false
	}
	return s.values[len(s.values)-1], true
}

// Len returns the number of values in the stack. Len runs in O(1).
func (s *ArrayStack[T]) Len() int {
	return len(s.values)
}

// Clear removes every value and releases the backing array. Clear runs in
// O(1).
func (s *ArrayStack[T]) Clear() {
	s.values = nil
}

// All returns an iterator over the values from the top of the stack down to
// the bottom. Each step runs in O(1), so a full walk runs in O(n). If the loop
// body pops values, the walk goes on from below the ones it has already
// yielded and never yields a value popped before it got there.
func (s *ArrayStack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		// min keeps i in range when the loop body shrinks the stack.
		for i := len(s.values) - 1; i >= 0; i = min(i, len(s.values)) - 1 {
			if !yield(s.values[i]) {
				return
			}
		}
	}
}

// String formats the values from the top down like a slice: [3 2 1].
// String runs in O(n).
func (s *ArrayStack[T]) String() string {
	return container.String(s.All())
}
