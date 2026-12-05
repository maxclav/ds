package dstest_test

import (
	"fmt"

	"github.com/maxclav/ds/dstest"
)

// sliceStack is a stack written from memory with only the required methods.
// The end of the slice is the top of the stack.
type sliceStack struct {
	values []int
}

func (s *sliceStack) Push(v int) {
	s.values = append(s.values, v)
}

func (s *sliceStack) Pop() (int, bool) {
	v, ok := s.Peek()
	if ok {
		s.values = s.values[:len(s.values)-1]
	}
	return v, ok
}

func (s *sliceStack) Peek() (int, bool) {
	if len(s.values) == 0 {
		return 0, false
	}
	return s.values[len(s.values)-1], true
}

func (s *sliceStack) Len() int {
	return len(s.values)
}

func ExampleTestStack() {
	err := dstest.TestStack(func() dstest.Stack { return &sliceStack{} })
	fmt.Println(err)
	// Output: <nil>
}

// popsBottom is a common slip: its Pop takes the oldest value, like a queue.
type popsBottom struct {
	sliceStack
}

func (s *popsBottom) Pop() (int, bool) {
	if len(s.values) == 0 {
		return 0, false
	}
	v := s.values[0]
	s.values = s.values[1:]
	return v, true
}

func ExampleTestStack_failure() {
	err := dstest.TestStack(func() dstest.Stack { return &popsBottom{} })
	fmt.Println(err)
	// Output: LIFO order, step 4: Pop() = (1, true), want (3, true) (last operations: Push(1), Push(2), Push(3), Pop())
}
