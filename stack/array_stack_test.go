package stack

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestArrayStack(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewArrayStack[int]() })
	})
	t.Run("zero value", func(t *testing.T) {
		testStack(t, func() Stack[int] { return new(ArrayStack[int]) })
	})
}

func TestArrayStackZeroValue(t *testing.T) {
	var s ArrayStack[string]
	s.Push("a")
	s.Push("b")
	if v, ok := s.Pop(); !ok || v != "b" {
		t.Errorf("Pop() = (%q, %t), want (%q, true)", v, ok, "b")
	}
	if got := s.String(); got != "[a]" {
		t.Errorf("String() = %q, want %q", got, "[a]")
	}
}

// TestArrayStackDropsReferences checks that Pop zeroes the slot it frees and
// that Clear releases the backing array, so popped values can be collected.
func TestArrayStackDropsReferences(t *testing.T) {
	tests := []struct {
		name         string
		pushes, pops int
	}{
		{"pop one of one", 1, 1},
		{"pop one of many", 5, 1},
		{"pop all", 5, 5},
		{"pop more than pushed", 3, 10},
		{"no pops", 4, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s ArrayStack[*int]
			for i := range tt.pushes {
				s.Push(&i)
			}
			for range tt.pops {
				s.Pop()
			}
			if err := s.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if want := max(tt.pushes-tt.pops, 0); s.Len() != want {
				t.Fatalf("Len() = %d, want %d", s.Len(), want)
			}
			s.Clear()
			if s.values != nil {
				t.Errorf("Clear() kept a backing array of capacity %d", cap(s.values))
			}
		})
	}
}

// TestArrayStackAllSeesLaterPushes checks that All is lazy: an iterator made
// before a Push walks the stack as it is when the walk starts.
func TestArrayStackAllSeesLaterPushes(t *testing.T) {
	s := NewArrayStack[int]()
	s.Push(1)
	all := s.All()
	s.Push(2)
	var got []int
	for v := range all {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{2, 1}) {
		t.Errorf("All() = %v, want [2 1]", got)
	}
}

// TestArrayStackAllWhileShrinking is a regression test: All used to index
// past the end of the slice, a runtime panic, when the loop body popped more
// than one value or cleared the stack. MinStack and MaxStack share the code.
func TestArrayStackAllWhileShrinking(t *testing.T) {
	stacks := []struct {
		name     string
		newStack func() Stack[int]
	}{
		{"ArrayStack", func() Stack[int] { return NewArrayStack[int]() }},
		{"MinStack", func() Stack[int] { return NewMinStack[int]() }},
		{"MaxStack", func() Stack[int] { return NewMaxStack[int]() }},
	}
	bodies := []struct {
		name string
		body func(s Stack[int])
		want []int // values yielded
	}{
		{"pop one", func(s Stack[int]) { s.Pop() }, []int{4, 3, 2, 1, 0}},
		{"pop two", func(s Stack[int]) { s.Pop(); s.Pop() }, []int{4, 2, 0}},
		{"clear", func(s Stack[int]) { s.Clear() }, []int{4}},
	}
	for _, st := range stacks {
		for _, bt := range bodies {
			t.Run(st.name+"/"+bt.name, func(t *testing.T) {
				s := st.newStack()
				for i := range 5 {
					s.Push(i)
				}
				var got []int
				for v := range s.All() {
					got = append(got, v)
					bt.body(s)
				}
				if !slices.Equal(got, bt.want) {
					t.Errorf("All() yielded %v, want %v", got, bt.want)
				}
			})
		}
	}
}

func TestArrayStackRandom(t *testing.T) {
	s := NewArrayStack[int]()
	runRandomOps(t, s, 3000, func([]int) {
		if err := s.checkInvariants(); err != nil {
			t.Fatal(err)
		}
	})
}

// checkInvariants reports an error unless every slot between the length and
// the capacity of the backing array holds the zero value, which is what Pop
// must leave behind so the GC can collect popped values.
func (s *ArrayStack[T]) checkInvariants() error {
	spare := s.values[len(s.values):cap(s.values)]
	for i := range spare {
		if !reflect.ValueOf(&spare[i]).Elem().IsZero() {
			return fmt.Errorf("slot %d above the top still holds %v", len(s.values)+i, spare[i])
		}
	}
	return nil
}
