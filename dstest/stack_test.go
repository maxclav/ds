package dstest_test

import (
	"fmt"
	"iter"
	"slices"
	"strings"
	"testing"

	"github.com/maxclav/ds/dstest"
	"github.com/maxclav/ds/stack"
)

func TestTestStackPasses(t *testing.T) {
	tests := []struct {
		name     string
		newStack func() dstest.Stack
	}{
		{"ArrayStack", func() dstest.Stack { return stack.NewArrayStack[int]() }},
		{"ArrayStack zero value", func() dstest.Stack { return new(stack.ArrayStack[int]) }},
		{"LinkedListStack", func() dstest.Stack { return stack.NewLinkedListStack[int]() }},
		{"LinkedListStack zero value", func() dstest.Stack { return new(stack.LinkedListStack[int]) }},
		{"MinStack", func() dstest.Stack { return stack.NewMinStack[int]() }},
		{"MaxStack", func() dstest.Stack { return stack.NewMaxStack[int]() }},
		{"required methods only", func() dstest.Stack { return &sliceStack{} }},
		{"optional methods too", func() dstest.Stack { return &fullStack{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := dstest.TestStack(tt.newStack); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestTestStackFails checks that the contract bites: each stack below breaks
// one rule, and TestStack must report it in the case that targets it.
func TestTestStackFails(t *testing.T) {
	tests := []struct {
		name     string
		newStack func() dstest.Stack
		want     string // the start of the error
	}{
		{"Pop takes the bottom", func() dstest.Stack { return &popsBottom{} },
			"LIFO order, step 4: Pop() = (1, true), want (3, true)"},
		{"Pop does not remove", func() dstest.Stack { return &popKeeps{} },
			"push then pop, step 3: Len() = 1, want 0"},
		{"Pop on empty reports ok", func() dstest.Stack { return &popEmptyOK{} },
			"empty stack, step 1: Pop() = (0, true), want (0, false)"},
		{"Peek removes", func() dstest.Stack { return &peekRemoves{} },
			"push then pop, step 2: Len() = 0, want 1"},
		{"Len off by one", func() dstest.Stack { return &lenOffByOne{} },
			"empty stack, step 1: Len() = 1, want 0"},
		{"Clear keeps the values", func() dstest.Stack { return &clearKeeps{} },
			"clear, step 3: Len() = 2, want 0"},
		{"holds at most 16 values", func() dstest.Stack { return &capped{} },
			"a hundred values, step 17: Len() = 16, want 17"},
		{"Push drops values below -10", func() dstest.Stack { return &dropsBelowMinusTen{} },
			"random operations, step "},
		{"All yields from the bottom", func() dstest.Stack { return &allBottomUp{} },
			"LIFO order, step 2: All() = [1 2], want [2 1]"},
		{"All ignores a break", func() dstest.Stack { return &allIgnoresBreak{} },
			"LIFO order, step 2: All() with a break at the first value: yield calls = 2, want 1"},
		{"String from the bottom", func() dstest.Stack { return &stringBottomUp{} },
			"LIFO order, step 2: String() = [1 2], want [2 1]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := dstest.TestStack(tt.newStack)
			if err == nil {
				t.Fatal("TestStack() = nil, want an error")
			}
			if !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("TestStack() = %q, want it to start with %q", err, tt.want)
			}
		})
	}
}

// TestTestStackHistory checks that an error late in a long run lists only
// the latest operations.
func TestTestStackHistory(t *testing.T) {
	err := dstest.TestStack(func() dstest.Stack { return &capped{} })
	want := "(last operations: Push(9), Push(10), Push(11), Push(12), Push(13), Push(14), Push(15), Push(16))"
	if err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("TestStack() = %v, want it to end with %q", err, want)
	}
}

// fullStack adds the optional methods to sliceStack. The broken stacks
// below embed it and override one method each.
type fullStack struct {
	sliceStack
}

func (s *fullStack) Clear() {
	s.values = nil
}

func (s *fullStack) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range slices.Backward(s.values) {
			if !yield(v) {
				return
			}
		}
	}
}

func (s *fullStack) String() string {
	return fmt.Sprint(slices.Collect(s.All()))
}

type popKeeps struct{ fullStack }

func (s *popKeeps) Pop() (int, bool) { return s.Peek() }

type popEmptyOK struct{ fullStack }

func (s *popEmptyOK) Pop() (int, bool) {
	v, _ := s.fullStack.Pop()
	return v, true
}

type peekRemoves struct{ fullStack }

func (s *peekRemoves) Peek() (int, bool) { return s.Pop() }

type lenOffByOne struct{ fullStack }

func (s *lenOffByOne) Len() int { return len(s.values) + 1 }

type clearKeeps struct{ fullStack }

func (s *clearKeeps) Clear() {}

// capped is a fixed array of 16 values that ignores pushes once full.
type capped struct{ fullStack }

func (s *capped) Push(v int) {
	if len(s.values) < 16 {
		s.values = append(s.values, v)
	}
}

// dropsBelowMinusTen ignores values the scripted cases never push, so only
// the random operations catch it.
type dropsBelowMinusTen struct{ fullStack }

func (s *dropsBelowMinusTen) Push(v int) {
	if v >= -10 {
		s.values = append(s.values, v)
	}
}

type allBottomUp struct{ fullStack }

func (s *allBottomUp) All() iter.Seq[int] { return slices.Values(s.values) }

// allIgnoresBreak keeps calling yield after it returns false, which a range
// loop over it turns into a runtime panic.
type allIgnoresBreak struct{ fullStack }

func (s *allIgnoresBreak) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range slices.Backward(s.values) {
			yield(v)
		}
	}
}

type stringBottomUp struct{ fullStack }

func (s *stringBottomUp) String() string { return fmt.Sprint(s.values) }
