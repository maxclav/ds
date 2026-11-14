package linkedlist

import (
	"fmt"
	"slices"
	"testing"
)

// testLinkedList checks the whole LinkedList contract. newList must return an
// empty list. Every implementation test calls it.
func testLinkedList(t *testing.T, newList func() LinkedList[int]) {
	t.Run("empty", func(t *testing.T) {
		l := newList()
		checkModel(t, l, nil)
		if v, ok := l.PopFront(); ok || v != 0 {
			t.Errorf("PopFront() = (%d, %t), want (0, false)", v, ok)
		}
		checkModel(t, l, nil)
	})

	tests := []struct {
		name  string
		build func(l LinkedList[int])
		want  []int
	}{
		{"push back keeps insertion order", func(l LinkedList[int]) {
			l.PushBack(1)
			l.PushBack(2)
			l.PushBack(3)
		}, []int{1, 2, 3}},
		{"push front reverses insertion order", func(l LinkedList[int]) {
			l.PushFront(1)
			l.PushFront(2)
			l.PushFront(3)
		}, []int{3, 2, 1}},
		{"mixed pushes", func(l LinkedList[int]) {
			l.PushBack(2)
			l.PushFront(1)
			l.PushBack(3)
		}, []int{1, 2, 3}},
		{"single value is both front and back", func(l LinkedList[int]) {
			l.PushFront(7)
		}, []int{7}},
		{"pop front removes the front", func(l LinkedList[int]) {
			l.PushBack(1)
			l.PushBack(2)
			l.PushBack(3)
			l.PopFront()
		}, []int{2, 3}},
		{"push back after popping the last value", func(l LinkedList[int]) {
			l.PushBack(1)
			l.PopFront()
			l.PushBack(2)
			l.PushBack(3)
		}, []int{2, 3}},
		{"push front after popping the last value", func(l LinkedList[int]) {
			l.PushFront(1)
			l.PopFront()
			l.PushFront(3)
			l.PushFront(2)
		}, []int{2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newList()
			tt.build(l)
			checkModel(t, l, tt.want)
		})
	}

	t.Run("pop front returns values in insertion order", func(t *testing.T) {
		l := newList()
		for i := range 5 {
			l.PushBack(i)
		}
		for want := range 5 {
			if v, ok := l.PopFront(); !ok || v != want {
				t.Fatalf("PopFront() = (%d, %t), want (%d, true)", v, ok, want)
			}
			if got := l.Len(); got != 4-want {
				t.Fatalf("Len() = %d, want %d", got, 4-want)
			}
		}
		if v, ok := l.PopFront(); ok || v != 0 {
			t.Errorf("PopFront() on drained list = (%d, %t), want (0, false)", v, ok)
		}
		checkModel(t, l, nil)
	})

	t.Run("clear then reuse", func(t *testing.T) {
		l := newList()
		for i := range 10 {
			l.PushBack(i)
		}
		l.Clear()
		checkModel(t, l, nil)
		l.Clear() // clearing an empty list is fine too
		checkModel(t, l, nil)
		l.PushBack(4)
		l.PushFront(3)
		l.PushBack(5)
		checkModel(t, l, []int{3, 4, 5})
	})

	t.Run("all stops early", func(t *testing.T) {
		l := newList()
		for i := range 5 {
			l.PushBack(i + 1)
		}
		var got []int
		for v := range l.All() {
			got = append(got, v)
			if len(got) == 2 {
				break
			}
		}
		if !slices.Equal(got, []int{1, 2}) {
			t.Errorf("All() with break after 2 = %v, want [1 2]", got)
		}
		// Breaking must not disturb the list, and All can be walked again.
		checkModel(t, l, []int{1, 2, 3, 4, 5})
	})

	t.Run("all reads the list when it runs", func(t *testing.T) {
		l := newList()
		l.PushBack(1)
		all := l.All() // taken before the mutations below
		l.PushBack(2)
		l.PushFront(0)
		l.PopFront()
		l.PushBack(3)
		if got := slices.Collect(all); !slices.Equal(got, []int{1, 2, 3}) {
			t.Errorf("All() taken before mutating = %v, want [1 2 3]", got)
		}
		l.Clear()
		if got := slices.Collect(all); len(got) != 0 {
			t.Errorf("All() taken before Clear = %v, want []", got)
		}
	})

	t.Run("string", func(t *testing.T) {
		l := newList()
		if got := l.String(); got != "[]" {
			t.Errorf("String() = %q, want %q", got, "[]")
		}
		l.PushBack(1)
		if got := l.String(); got != "[1]" {
			t.Errorf("String() = %q, want %q", got, "[1]")
		}
		l.PushBack(2)
		l.PushBack(3)
		if got := l.String(); got != "[1 2 3]" {
			t.Errorf("String() = %q, want %q", got, "[1 2 3]")
		}
	})
}

// checkModel fails t unless l holds exactly the values of model, front to
// back, as seen through every read-only method of LinkedList.
func checkModel(t *testing.T, l LinkedList[int], model []int) {
	t.Helper()
	if got := l.Len(); got != len(model) {
		t.Fatalf("Len() = %d, want %d", got, len(model))
	}
	if got := slices.Collect(l.All()); !slices.Equal(got, model) {
		t.Fatalf("All() = %v, want %v", got, model)
	}
	var front, back int
	ok := len(model) > 0
	if ok {
		front, back = model[0], model[len(model)-1]
	}
	if v, gotOK := l.Front(); v != front || gotOK != ok {
		t.Fatalf("Front() = (%d, %t), want (%d, %t)", v, gotOK, front, ok)
	}
	if v, gotOK := l.Back(); v != back || gotOK != ok {
		t.Fatalf("Back() = (%d, %t), want (%d, %t)", v, gotOK, back, ok)
	}
	if got, want := l.String(), fmt.Sprint(model); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// checkPop fails t unless (got, ok), the result of the pop called name,
// matches the front of model (or its back when back is true). It returns the
// model without that value.
func checkPop(t *testing.T, name string, got int, ok bool, model []int, back bool) []int {
	t.Helper()
	if len(model) == 0 {
		if ok || got != 0 {
			t.Fatalf("%s() on empty list = (%d, %t), want (0, false)", name, got, ok)
		}
		return model
	}
	i := 0
	if back {
		i = len(model) - 1
	}
	if !ok || got != model[i] {
		t.Fatalf("%s() = (%d, %t), want (%d, true)", name, got, ok, model[i])
	}
	return slices.Delete(model, i, i+1)
}
