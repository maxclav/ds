package stack

import (
	"cmp"
	"fmt"
	"testing"
)

func TestMaxStack(t *testing.T) {
	t.Run("NewMaxStack", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewMaxStack[int]() })
	})
	t.Run("NewMaxStackFunc", func(t *testing.T) {
		testStack(t, func() Stack[int] { return NewMaxStackFunc(cmp.Compare[int]) })
	})
}

func TestMaxStackMax(t *testing.T) {
	tests := []struct {
		name   string
		pushes []int
		pops   int
		want   int
		wantOK bool
	}{
		{"empty", nil, 0, 0, false},
		{"single value", []int{3}, 0, 3, true},
		{"increasing", []int{1, 2, 3}, 0, 3, true},
		{"decreasing", []int{3, 2, 1}, 0, 3, true},
		{"popping the maximum restores the one below", []int{1, 3, 2, 4}, 1, 3, true},
		{"pop down to the bottom", []int{1, 3, 2, 4}, 3, 1, true},
		{"duplicate maximum popped once", []int{1, 2, 2}, 1, 2, true},
		{"negative values", []int{-7, -1, -5}, 0, -1, true},
		{"drained", []int{1, 2}, 2, 0, false},
		{"LeetCode 716", []int{5, 1, 5}, 1, 5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMaxStack[int]()
			for _, v := range tt.pushes {
				s.Push(v)
			}
			for range tt.pops {
				s.Pop()
			}
			if err := s.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if got, ok := s.Max(); got != tt.want || ok != tt.wantOK {
				t.Errorf("Max() = (%d, %t), want (%d, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// TestMaxStackFunc checks a custom order and that, among values that compare
// equal, Max returns the one pushed first.
func TestMaxStackFunc(t *testing.T) {
	byLen := func(a, b string) int { return cmp.Compare(len(a), len(b)) }
	s := NewMaxStackFunc(byLen)
	steps := []struct {
		push    string // empty means Pop
		wantMax string
	}{
		{"a", "a"},
		{"bb", "bb"},
		{"ccc", "ccc"},
		{"zzz", "ccc"}, // ties with "ccc": the first pushed stays the maximum
		{"d", "ccc"},
		{"", "ccc"},
		{"", "ccc"},
		{"", "bb"},
		{"", "a"},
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
		if got, ok := s.Max(); !ok || got != st.wantMax {
			t.Fatalf("step %d: Max() = (%q, %t), want (%q, true)", i, got, ok, st.wantMax)
		}
	}

	rev := NewMaxStackFunc(func(a, b int) int { return cmp.Compare(b, a) })
	for _, v := range []int{4, 2, 9} {
		rev.Push(v)
	}
	if got, _ := rev.Max(); got != 2 {
		t.Errorf("Max() under the reversed order = %d, want 2", got)
	}
}

func TestMaxStackZeroValue(t *testing.T) {
	// Everything but Push works on the zero value: it reads as empty.
	var s MaxStack[int]
	if v, ok := s.Max(); ok || v != 0 {
		t.Errorf("Max() = (%d, %t), want (0, false)", v, ok)
	}
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("Pop() = (%d, %t), want (0, false)", v, ok)
	}
	s.Clear()
	checkModel(t, &s, nil)
}

func TestMaxStackPanics(t *testing.T) {
	tests := []struct {
		name string
		f    func()
	}{
		{"nil compare", func() { NewMaxStackFunc[int](nil) }},
		{"push on the zero value", func() {
			var s MaxStack[int]
			s.Push(1)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.f)
		})
	}
}

func TestMaxStackRandom(t *testing.T) {
	tests := []struct {
		name    string
		compare func(a, b int) int
	}{
		{"cmp.Compare", cmp.Compare[int]},
		{"coarse order with ties", coarse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMaxStackFunc(tt.compare)
			runRandomOps(t, s, 3000, func(model []int) {
				checkMax(t, s, model, tt.compare)
			})
		})
	}
}

// checkMax fails t unless s satisfies its invariants and Max returns the
// first pushed of the largest values of model (bottom to top).
func checkMax(t *testing.T, s *MaxStack[int], model []int, compare func(a, b int) int) {
	t.Helper()
	if err := s.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	// The first largest value is the first smallest one under the reversed order.
	want, wantOK := firstMin(model, func(a, b int) int { return compare(b, a) })
	if got, ok := s.Max(); got != want || ok != wantOK {
		t.Fatalf("Max() = (%d, %t), want (%d, %t) for %v", got, ok, want, wantOK, model)
	}
}

// checkInvariants reports an error unless both inner stacks are sound, they
// have the same height, and every entry of maxs is the larger of the value at
// the same height and the maximum below it.
func (s *MaxStack[T]) checkInvariants() error {
	if err := s.stack.checkInvariants(); err != nil {
		return fmt.Errorf("values: %w", err)
	}
	if err := s.maxs.checkInvariants(); err != nil {
		return fmt.Errorf("maxs: %w", err)
	}
	values, maxs := s.stack.values, s.maxs.values
	if len(values) != len(maxs) {
		return fmt.Errorf("%d values but %d maximums", len(values), len(maxs))
	}
	for i, v := range values {
		want := v
		if i > 0 && s.compare(maxs[i-1], v) >= 0 {
			want = maxs[i-1]
		}
		if s.compare(maxs[i], want) != 0 {
			return fmt.Errorf("maximum at height %d is %v, want %v", i, maxs[i], want)
		}
	}
	return nil
}
