package stack

import (
	"fmt"
	"slices"
	"testing"
)

func TestLinkedListStack(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewLinkedListStack[int]() })
	})
	t.Run("zero value", func(t *testing.T) {
		testStack(t, func() Stack[int] { return new(LinkedListStack[int]) })
	})
}

func TestLinkedListStackZeroValue(t *testing.T) {
	var s LinkedListStack[string]
	s.Push("a")
	s.Push("b")
	if v, ok := s.Pop(); !ok || v != "b" {
		t.Errorf("Pop() = (%q, %t), want (%q, true)", v, ok, "b")
	}
	if got := s.String(); got != "[a]" {
		t.Errorf("String() = %q, want %q", got, "[a]")
	}
}

// TestLinkedListStackTopIsFront checks that the top of the stack is the front
// of the wrapped list, so the list reads like All.
func TestLinkedListStackTopIsFront(t *testing.T) {
	tests := []struct {
		name         string
		pushes, pops int
		want         []int // list from front to back
	}{
		{"empty", 0, 0, nil},
		{"one value", 1, 0, []int{0}},
		{"several values", 4, 0, []int{3, 2, 1, 0}},
		{"after pops", 4, 2, []int{1, 0}},
		{"drained", 3, 3, nil},
		{"over drained", 2, 5, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s LinkedListStack[int]
			for i := range tt.pushes {
				s.Push(i)
			}
			for range tt.pops {
				s.Pop()
			}
			if got := slices.Collect(s.list.All()); !slices.Equal(got, tt.want) {
				t.Errorf("list = %v, want %v", got, tt.want)
			}
			front, frontOK := s.list.Front()
			top, topOK := s.Peek()
			if front != top || frontOK != topOK {
				t.Errorf("list.Front() = (%d, %t), Peek() = (%d, %t)", front, frontOK, top, topOK)
			}
			if got := fmt.Sprint(slices.Collect(s.All())); got != fmt.Sprint(tt.want) {
				t.Errorf("All() = %s, want %v", got, tt.want)
			}
		})
	}
}

func TestLinkedListStackRandom(t *testing.T) {
	s := NewLinkedListStack[int]()
	runRandomOps(t, s, 3000, func(model []int) {
		if s.list.Len() != len(model) {
			t.Fatalf("list.Len() = %d, want %d", s.list.Len(), len(model))
		}
	})
}
