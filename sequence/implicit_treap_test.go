package sequence

import (
	"slices"
	"strings"
	"testing"
)

func TestImplicitTreap(t *testing.T) {
	s := NewImplicitTreap(1, 2, 3, 4, 5)
	model := []int{1, 2, 3, 4, 5}
	check(t, s, model)

	s.Insert(0, 0)
	s.Insert(6, 6)
	s.Insert(3, 10)
	model = []int{0, 1, 2, 10, 3, 4, 5, 6}
	check(t, s, model)

	if got := s.Delete(3); got != 10 {
		t.Errorf("Delete(3) = %d, want 10", got)
	}
	if got := s.Delete(0); got != 0 {
		t.Errorf("Delete(0) = %d, want 0", got)
	}
	if got := s.Delete(s.Len() - 1); got != 6 {
		t.Errorf("Delete(Len-1) = %d, want 6", got)
	}
	model = []int{1, 2, 3, 4, 5}
	check(t, s, model)

	s.Reverse(1, 4)
	model = []int{1, 4, 3, 2, 5}
	check(t, s, model)
	s.Reverse(0, 5)
	model = []int{5, 2, 3, 4, 1}
	check(t, s, model)
	s.Reverse(2, 2) // empty range
	s.Reverse(3, 4) // one value
	check(t, s, model)

	s.Set(1, 20)
	s.Append(6, 7)
	model = []int{5, 20, 3, 4, 1, 6, 7}
	check(t, s, model)
	for i, want := range model {
		if got := s.At(i); got != want {
			t.Errorf("At(%d) = %d, want %d", i, got, want)
		}
	}

	s.Clear()
	check(t, s, nil)
	s.Insert(0, 42)
	check(t, s, []int{42})
}

// TestNestedReverse reverses overlapping ranges, so flags meet in the tree
// and must cancel or compose.
func TestNestedReverse(t *testing.T) {
	s := NewImplicitTreap[int]()
	var model []int
	for i := range 200 {
		s.Append(i)
		model = append(model, i)
	}
	for i := range 100 {
		l, r := i, 200-i/2
		s.Reverse(l, r)
		slices.Reverse(model[l:r])
		s.Set(i, -i)
		model[i] = -i
		s.Insert(r/2, i)
		model = slices.Insert(model, r/2, i)
		s.Delete(l + 1)
		model = slices.Delete(model, l+1, l+2)
		if got := s.At(r / 3); got != model[r/3] {
			t.Fatalf("step %d: At(%d) = %d, want %d", i, r/3, got, model[r/3])
		}
	}
	check(t, s, model)
}

func TestZeroValue(t *testing.T) {
	var s ImplicitTreap[int]
	check(t, &s, nil)
	if got := s.String(); got != "[]" {
		t.Errorf("String() = %q, want []", got)
	}
	s.Append(2)
	s.Insert(0, 1)
	if got := s.String(); got != "[1 2]" {
		t.Errorf("String() = %q, want [1 2]", got)
	}
}

func TestAllStops(t *testing.T) {
	s := NewImplicitTreap(1, 2, 3, 4, 5)
	s.Reverse(0, 5)
	var got []int
	for v := range s.All() {
		got = append(got, v)
		if v == 3 {
			break
		}
	}
	if !slices.Equal(got, []int{5, 4, 3}) {
		t.Errorf("All() until 3 = %v, want [5 4 3]", got)
	}
}

func TestPanics(t *testing.T) {
	s := NewImplicitTreap(1, 2, 3)
	tests := []struct {
		name string
		f    func()
	}{
		{"Insert(-1)", func() { s.Insert(-1, 0) }},
		{"Insert(4)", func() { s.Insert(4, 0) }},
		{"Delete(-1)", func() { s.Delete(-1) }},
		{"Delete(3)", func() { s.Delete(3) }},
		{"At(3)", func() { s.At(3) }},
		{"Set(-1)", func() { s.Set(-1, 0) }},
		{"Reverse(-1, 2)", func() { s.Reverse(-1, 2) }},
		{"Reverse(2, 1)", func() { s.Reverse(2, 1) }},
		{"Reverse(0, 4)", func() { s.Reverse(0, 4) }},
		{"zero value At(0)", func() { new(ImplicitTreap[int]).At(0) }},
	}
	for _, tt := range tests {
		mustPanic(t, tt.name, tt.f)
	}
	check(t, s, []int{1, 2, 3})
}

// mustPanic checks that f panics with a message starting with "sequence: ".
func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "sequence: ") {
			t.Errorf("%s: recovered %v, want a panic message starting with \"sequence: \"", name, r)
		}
	}()
	f()
}

// check compares s with model through Len and All, and checks the treap
// invariants.
func check(t *testing.T, s *ImplicitTreap[int], model []int) {
	t.Helper()
	if got := s.Len(); got != len(model) {
		t.Fatalf("Len() = %d, want %d", got, len(model))
	}
	if got := slices.Collect(s.All()); !slices.Equal(got, model) {
		t.Fatalf("All() = %v, want %v", got, model)
	}
	checkInvariants(t, s.root)
}

// checkInvariants checks that every node's size counts its subtree and that
// its priority is no smaller than its children's, and returns the size.
func checkInvariants[T any](t *testing.T, n *node[T]) int {
	t.Helper()
	if n == nil {
		return 0
	}
	for _, c := range []*node[T]{n.left, n.right} {
		if c != nil && c.priority > n.priority {
			t.Fatalf("heap order broken: child priority %d above %d", c.priority, n.priority)
		}
	}
	size := 1 + checkInvariants(t, n.left) + checkInvariants(t, n.right)
	if n.size != size {
		t.Fatalf("node size %d, want %d", n.size, size)
	}
	return size
}
