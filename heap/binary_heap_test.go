package heap

import (
	"slices"
	"testing"
)

func TestBinaryHeap(t *testing.T) {
	testHeap(t, func(compare func(a, b int) int, values ...int) Heap[int] {
		return NewBinaryHeapFunc(compare, values...)
	})
}

func TestNewBinaryHeap(t *testing.T) {
	tests := []struct {
		name   string
		values []int
	}{
		{"none", nil},
		{"one", []int{1}},
		{"two", []int{2, 1}},
		{"ascending", []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"descending", []int{8, 7, 6, 5, 4, 3, 2, 1}},
		{"odd length", []int{4, 9, 1, 7, 3, 8, 2}},
		{"duplicates", []int{3, 1, 3, 1, 2, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := slices.Clone(tt.values)
			h := NewBinaryHeap(values...)
			h.checkInvariants(t)
			if !slices.Equal(values, tt.values) {
				t.Errorf("NewBinaryHeap reordered the caller's slice: %v, want %v", values, tt.values)
			}
			if got, want := popAll(t, h), slices.Sorted(slices.Values(tt.values)); !slices.Equal(got, want) {
				t.Errorf("pop order = %v, want %v", got, want)
			}
		})
	}
}

func TestBinaryHeapAll(t *testing.T) {
	values := []int{5, 3, 8, 1, 9, 2}
	tests := []struct {
		name  string
		limit int // stop after this many values
		want  []int
	}{
		{"everything", 10, []int{1, 2, 3, 5, 8, 9}},
		{"early break", 2, []int{1, 2}},
		{"break at once", 1, []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewBinaryHeap(values...)
			var got []int
			for v := range h.All() {
				got = append(got, v)
				if len(got) == tt.limit {
					break
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("All() yielded %v, want %v", got, tt.want)
			}
			if n := h.Len(); n != len(values) {
				t.Errorf("Len() = %d after All, want %d", n, len(values))
			}
			h.checkInvariants(t)
		})
	}

	t.Run("empty", func(t *testing.T) {
		for v := range NewBinaryHeap[int]().All() {
			t.Errorf("All() on an empty heap yielded %d", v)
		}
	})

	t.Run("snapshot", func(t *testing.T) {
		h := NewBinaryHeap(3, 1, 2)
		var got []int
		for v := range h.All() {
			h.Push(0) // changes made during the iteration do not show up in it
			got = append(got, v)
		}
		if want := []int{1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("All() yielded %v, want %v", got, want)
		}
		if n := h.Len(); n != 6 {
			t.Errorf("Len() = %d, want 6", n)
		}
	})
}

func TestBinaryHeapRandom(t *testing.T) {
	h := NewBinaryHeap[int]()
	runHeapOps(t, h, randomOps(4_000), h.checkInvariants, nil)
}

// checkInvariants checks heap order: no value is smaller than its parent.
func (h *BinaryHeap[T]) checkInvariants(t *testing.T) {
	t.Helper()
	for i := 1; i < len(h.values); i++ {
		if parent := (i - 1) / 2; h.compare(h.values[i], h.values[parent]) < 0 {
			t.Fatalf("values[%d] = %v is smaller than its parent values[%d] = %v", i, h.values[i], parent, h.values[parent])
		}
	}
}
