package queue

import "testing"

func TestLinkedListDeque(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testDeque(t, func() Deque[int] { return NewLinkedListDeque[int]() })
	})
	t.Run("zero value", func(t *testing.T) {
		testDeque(t, func() Deque[int] { return new(LinkedListDeque[int]) })
	})
}

func TestLinkedListDequeZeroValue(t *testing.T) {
	var d LinkedListDeque[string]
	d.PushBack("b")
	d.PushFront("a")
	if v, ok := d.PopBack(); !ok || v != "b" {
		t.Errorf("PopBack() = (%q, %t), want (%q, true)", v, ok, "b")
	}
	if got := d.String(); got != "[a]" {
		t.Errorf("String() = %q, want %q", got, "[a]")
	}
}

// TestLinkedListDequeLastNode checks the list's head and tail pointers when
// the last node goes from either end and the deque fills again.
func TestLinkedListDequeLastNode(t *testing.T) {
	tests := []struct {
		name  string
		calls []call
	}{
		{"pop back the last, push front", []call{{opPushBack, 1}, {opPopBack, 0}, {opPushFront, 2}, {opPushBack, 3}}},
		{"pop front the last, push back", []call{{opPushFront, 1}, {opPopFront, 0}, {opPushBack, 2}, {opPushFront, 3}}},
		{"pop back down to one, pop front", []call{{opPushBack, 1}, {opPushBack, 2}, {opPopBack, 0}, {opPopFront, 0}, {opPushBack, 3}}},
		{"clear then push both ends", []call{{opPushBack, 1}, {opClear, 0}, {opPushFront, 2}, {opPushBack, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d LinkedListDeque[int]
			var model []int
			for _, c := range tt.calls {
				model = stepDeque(t, &d, model, 0, c)
			}
		})
	}
}

func TestLinkedListDequeRandom(t *testing.T) {
	runRandomDequeOps(t, NewLinkedListDeque[int](), 0, 5000, nil)
}
