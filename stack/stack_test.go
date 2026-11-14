package stack

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// testStack checks the whole Stack contract. newStack must return an empty
// stack. Every implementation test calls it.
func testStack(t *testing.T, newStack func() Stack[int]) {
	t.Run("empty", func(t *testing.T) {
		s := newStack()
		checkModel(t, s, nil)
		if v, ok := s.Pop(); ok || v != 0 {
			t.Errorf("Pop() = (%d, %t), want (0, false)", v, ok)
		}
		if v, ok := s.Peek(); ok || v != 0 {
			t.Errorf("Peek() = (%d, %t), want (0, false)", v, ok)
		}
		if got := s.String(); got != "[]" {
			t.Errorf("String() = %q, want %q", got, "[]")
		}
		checkModel(t, s, nil)
	})

	// want lists the values from the bottom of the stack to the top.
	tests := []struct {
		name  string
		build func(s Stack[int])
		want  []int
	}{
		{"single value", func(s Stack[int]) {
			s.Push(7)
		}, []int{7}},
		{"pushes stack up", func(s Stack[int]) {
			s.Push(1)
			s.Push(2)
			s.Push(3)
		}, []int{1, 2, 3}},
		{"pop removes the top", func(s Stack[int]) {
			s.Push(1)
			s.Push(2)
			s.Push(3)
			s.Pop()
		}, []int{1, 2}},
		{"peek does not remove", func(s Stack[int]) {
			s.Push(1)
			s.Push(2)
			s.Peek()
			s.Peek()
		}, []int{1, 2}},
		{"pop on empty is a no-op", func(s Stack[int]) {
			s.Pop()
			s.Push(1)
		}, []int{1}},
		{"push after popping the last value", func(s Stack[int]) {
			s.Push(1)
			s.Pop()
			s.Push(2)
			s.Push(3)
		}, []int{2, 3}},
		{"duplicates", func(s Stack[int]) {
			s.Push(5)
			s.Push(5)
			s.Push(5)
			s.Pop()
		}, []int{5, 5}},
		{"zero and negative values", func(s Stack[int]) {
			s.Push(0)
			s.Push(-1)
			s.Push(-2)
		}, []int{0, -1, -2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStack()
			tt.build(s)
			checkModel(t, s, tt.want)
		})
	}

	t.Run("pop returns values in reverse push order", func(t *testing.T) {
		s := newStack()
		for i := range 5 {
			s.Push(i)
		}
		for i := range 5 {
			want := 4 - i
			if v, ok := s.Peek(); !ok || v != want {
				t.Fatalf("Peek() = (%d, %t), want (%d, true)", v, ok, want)
			}
			if v, ok := s.Pop(); !ok || v != want {
				t.Fatalf("Pop() = (%d, %t), want (%d, true)", v, ok, want)
			}
			if got := s.Len(); got != want {
				t.Fatalf("Len() = %d, want %d", got, want)
			}
		}
		if v, ok := s.Pop(); ok || v != 0 {
			t.Errorf("Pop() on drained stack = (%d, %t), want (0, false)", v, ok)
		}
		checkModel(t, s, nil)
	})

	t.Run("clear then reuse", func(t *testing.T) {
		s := newStack()
		for i := range 10 {
			s.Push(i)
		}
		s.Clear()
		checkModel(t, s, nil)
		s.Clear() // clearing an empty stack is fine too
		checkModel(t, s, nil)
		s.Push(4)
		s.Push(5)
		checkModel(t, s, []int{4, 5})
	})

	t.Run("all stops early", func(t *testing.T) {
		s := newStack()
		for i := range 5 {
			s.Push(i + 1)
		}
		var got []int
		for v := range s.All() {
			got = append(got, v)
			if len(got) == 2 {
				break
			}
		}
		if !slices.Equal(got, []int{5, 4}) {
			t.Errorf("All() with break after 2 = %v, want [5 4]", got)
		}
		// Breaking must not disturb the stack, and All can be walked again.
		checkModel(t, s, []int{1, 2, 3, 4, 5})
	})

	t.Run("string", func(t *testing.T) {
		s := newStack()
		s.Push(1)
		if got := s.String(); got != "[1]" {
			t.Errorf("String() = %q, want %q", got, "[1]")
		}
		s.Push(2)
		s.Push(3)
		if got := s.String(); got != "[3 2 1]" {
			t.Errorf("String() = %q, want %q", got, "[3 2 1]")
		}
	})
}

// checkModel fails t unless s holds exactly the values of model, listed from
// the bottom of the stack to the top, as seen through Len, Peek and All.
func checkModel(t *testing.T, s Stack[int], model []int) {
	t.Helper()
	if got := s.Len(); got != len(model) {
		t.Fatalf("Len() = %d, want %d", got, len(model))
	}
	want := slices.Clone(model)
	slices.Reverse(want) // All yields from the top down
	if got := slices.Collect(s.All()); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	wantTop, wantOK := 0, len(model) > 0
	if wantOK {
		wantTop = model[len(model)-1]
	}
	if v, ok := s.Peek(); v != wantTop || ok != wantOK {
		t.Fatalf("Peek() = (%d, %t), want (%d, %t)", v, ok, wantTop, wantOK)
	}
}

// op is one Stack operation in a randomized or fuzzed sequence.
type op int

const (
	opPush op = iota
	opPop
	opPeek
	opClear
)

// step applies o (with value v for opPush) to s and to model, which lists the
// values from the bottom to the top, and fails t if s answers differently from
// the model. It returns the updated model.
func step(t *testing.T, s Stack[int], model []int, o op, v int) []int {
	t.Helper()
	wantTop, wantOK := 0, len(model) > 0
	if wantOK {
		wantTop = model[len(model)-1]
	}
	switch o {
	case opPush:
		s.Push(v)
		model = append(model, v)
	case opPop:
		if got, ok := s.Pop(); got != wantTop || ok != wantOK {
			t.Fatalf("Pop() = (%d, %t), want (%d, %t)", got, ok, wantTop, wantOK)
		}
		if wantOK {
			model = model[:len(model)-1]
		}
	case opPeek:
		if got, ok := s.Peek(); got != wantTop || ok != wantOK {
			t.Fatalf("Peek() = (%d, %t), want (%d, %t)", got, ok, wantTop, wantOK)
		}
	case opClear:
		s.Clear()
		model = nil
	}
	checkModel(t, s, model)
	return model
}

// runRandomOps applies steps seeded random operations to s, which must be
// empty, comparing every result against a slice model. When check is not nil
// it runs after every step with the current model (bottom to top), so an
// implementation test can verify its own extra methods and invariants.
func runRandomOps(t *testing.T, s Stack[int], steps int, check func(model []int)) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	var model []int
	for range steps {
		var o op
		switch r := rng.IntN(100); {
		case r < 55:
			o = opPush
		case r < 90:
			o = opPop
		case r < 99:
			o = opPeek
		default:
			o = opClear
		}
		model = step(t, s, model, o, rng.IntN(40)-20)
		if check != nil {
			check(model)
		}
	}
}

// coarse orders ints by a/4, so neighbouring values compare equal. It lets
// the MinStack and MaxStack tests tell which of several tied values comes out.
func coarse(a, b int) int {
	return cmp.Compare(a/4, b/4)
}

// mustPanic fails t unless f panics with a message prefixed by "stack: ".
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatal("did not panic")
		}
		if msg := fmt.Sprint(r); !strings.HasPrefix(msg, "stack: ") {
			t.Fatalf("panic message %q does not start with %q", msg, "stack: ")
		}
	}()
	f()
}
