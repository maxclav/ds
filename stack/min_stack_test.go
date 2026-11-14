package stack

import (
	"cmp"
	"fmt"
	"testing"
)

func TestMinStack(t *testing.T) {
	t.Run("NewMinStack", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewMinStack[int]() })
	})
	t.Run("NewMinStackFunc", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewMinStackFunc(cmp.Compare[int]) })
	})
}

func TestMinStackMin(t *testing.T) {
	tests := []struct {
		name   string
		pushes []int
		pops   int
		want   int
		wantOK bool
	}{
		{"empty", nil, 0, 0, false},
		{"single value", []int{3}, 0, 3, true},
		{"increasing", []int{1, 2, 3}, 0, 1, true},
		{"decreasing", []int{3, 2, 1}, 0, 1, true},
		{"popping the minimum restores the one below", []int{3, 1, 2, 0}, 1, 1, true},
		{"pop down to the bottom", []int{3, 1, 2, 0}, 3, 3, true},
		{"duplicate minimum popped once", []int{2, 1, 1}, 1, 1, true},
		{"negative values", []int{-1, -5, 4}, 0, -5, true},
		{"drained", []int{1, 2}, 2, 0, false},
		{"LeetCode 155", []int{-2, 0, -3}, 1, -2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMinStack[int]()
			for _, v := range tt.pushes {
				s.Push(v)
			}
			for range tt.pops {
				s.Pop()
			}
			if err := s.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if got, ok := s.Min(); got != tt.want || ok != tt.wantOK {
				t.Errorf("Min() = (%d, %t), want (%d, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// TestMinStackFunc checks a custom order and that, among values that compare
// equal, Min returns the one pushed first.
func TestMinStackFunc(t *testing.T) {
	byLen := func(a, b string) int { return cmp.Compare(len(a), len(b)) }
	s := NewMinStackFunc(byLen)
	steps := []struct {
		push    string // empty means Pop
		wantMin string
	}{
		{"bbb", "bbb"},
		{"cc", "cc"},
		{"a", "a"},
		{"z", "a"}, // ties with "a": the first pushed stays the minimum
		{"dd", "a"},
		{"", "a"},
		{"", "a"},
		{"", "cc"},
		{"", "bbb"},
	}
	for i, st := range steps {
		if st.push == "" {
			s.Pop()
		} else {
			s.Push(st.push)
		}
		if err := s.checkInvariants(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if got, ok := s.Min(); !ok || got != st.wantMin {
			t.Fatalf("step %d: Min() = (%q, %t), want (%q, true)", i, got, ok, st.wantMin)
		}
	}

	rev := NewMinStackFunc(func(a, b int) int { return cmp.Compare(b, a) })
	for _, v := range []int{2, 9, 4} {
		rev.Push(v)
	}
	if got, _ := rev.Min(); got != 9 {
		t.Errorf("Min() under the reversed order = %d, want 9", got)
	}
}

func TestMinStackZeroValue(t *testing.T) {
	// Everything but Push works on the zero value: it reads as empty.
	var s MinStack[int]
	if v, ok := s.Min(); ok || v != 0 {
		t.Errorf("Min() = (%d, %t), want (0, false)", v, ok)
	}
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("Pop() = (%d, %t), want (0, false)", v, ok)
	}
	s.Clear()
	checkModel(t, &s, nil)
}

func TestMinStackPanics(t *testing.T) {
	tests := []struct {
		name string
		f    func()
	}{
		{"nil compare", func() { NewMinStackFunc[int](nil) }},
		{"push on the zero value", func() {
			var s MinStack[int]
			s.Push(1)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.f)
		})
	}
}

func TestMinStackRandom(t *testing.T) {
	tests := []struct {
		name    string
		compare func(a, b int) int
	}{
		{"cmp.Compare", cmp.Compare[int]},
		{"coarse order with ties", coarse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMinStackFunc(tt.compare)
			runRandomOps(t, s, 3000, func(model []int) {
				checkMin(t, s, model, tt.compare)
			})
		})
	}
}

// checkMin fails t unless s satisfies its invariants and Min returns the
// first pushed of the smallest values of model (bottom to top).
func checkMin(t *testing.T, s *MinStack[int], model []int, compare func(a, b int) int) {
	t.Helper()
	if err := s.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	want, wantOK := firstMin(model, compare)
	if got, ok := s.Min(); got != want || ok != wantOK {
		t.Fatalf("Min() = (%d, %t), want (%d, %t) for %v", got, ok, want, wantOK, model)
	}
}

// firstMin is the reference model for Min: a linear scan that keeps the first
// of the smallest values.
func firstMin(model []int, compare func(a, b int) int) (int, bool) {
	if len(model) == 0 {
		return 0, false
	}
	best := model[0]
	for _, v := range model[1:] {
		if compare(v, best) < 0 {
			best = v
		}
	}
	return best, true
}

// checkInvariants reports an error unless both inner stacks are sound, they
// have the same height, and every entry of mins is the smaller of the value at
// the same height and the minimum below it.
func (s *MinStack[T]) checkInvariants() error {
	if err := s.stack.checkInvariants(); err != nil {
		return fmt.Errorf("values: %w", err)
	}
	if err := s.mins.checkInvariants(); err != nil {
		return fmt.Errorf("mins: %w", err)
	}
	values, mins := s.stack.values, s.mins.values
	if len(values) != len(mins) {
		return fmt.Errorf("%d values but %d minimums", len(values), len(mins))
	}
	for i, v := range values {
		want := v
		if i > 0 && s.compare(mins[i-1], v) <= 0 {
			want = mins[i-1]
		}
		if s.compare(mins[i], want) != 0 {
			return fmt.Errorf("minimum at height %d is %v, want %v", i, mins[i], want)
		}
	}
	return nil
}
