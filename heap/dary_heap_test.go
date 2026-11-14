package heap

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestDaryHeap(t *testing.T) {
	for _, d := range []int{2, 3, 4, 5, 16} {
		t.Run(fmt.Sprintf("d=%d", d), func(t *testing.T) {
			testHeap(t, func(compare func(a, b int) int, values ...int) Heap[int] {
				return NewDaryHeapFunc(d, compare, values...)
			})
		})
	}
}

func TestNewDaryHeapPanics(t *testing.T) {
	for _, d := range []int{math.MinInt, -1, 0, 1} {
		t.Run(fmt.Sprintf("d=%d", d), func(t *testing.T) {
			mustPanic(t, "heap: d must be at least 2", func() { NewDaryHeap[int](d) })
			mustPanic(t, "heap: d must be at least 2", func() { NewDaryHeapFunc(d, cmp.Compare[int], 1, 2) })
		})
	}
}

func TestNewDaryHeap(t *testing.T) {
	tests := []struct {
		name   string
		d      int
		values []int
	}{
		{"binary", 2, []int{4, 9, 1, 7, 3, 8, 2}},
		{"ternary", 3, []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}},
		{"d equals n", 5, []int{5, 4, 3, 2, 1}},
		{"d above n", 8, []int{3, 1, 2}},
		{"huge d", math.MaxInt, []int{6, 2, 9, 1, 5, 3}},
		{"one value", 4, []int{7}},
		{"two values", 3, []int{2, 1}},
		{"none", 4, nil},
		{"duplicates", 3, []int{2, 2, 1, 1, 3, 3, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := slices.Clone(tt.values)
			h := NewDaryHeap(tt.d, values...)
			h.checkInvariants(t)
			if !slices.Equal(values, tt.values) {
				t.Errorf("NewDaryHeap reordered the caller's slice: %v, want %v", values, tt.values)
			}
			h.Push(4)
			h.checkInvariants(t)
			want := slices.Sorted(slices.Values(append(slices.Clone(tt.values), 4)))
			if got := popAll(t, h); !slices.Equal(got, want) {
				t.Errorf("pop order = %v, want %v", got, want)
			}
		})
	}
}

func TestDaryHeapRandom(t *testing.T) {
	for _, d := range []int{2, 3, 4, 7} {
		t.Run(fmt.Sprintf("d=%d", d), func(t *testing.T) {
			h := NewDaryHeap[int](d)
			runHeapOps(t, h, randomOps(4_000), h.checkInvariants, nil)
		})
	}
}

// checkInvariants checks heap order: no value is smaller than its parent.
func (h *DaryHeap[T]) checkInvariants(t *testing.T) {
	t.Helper()
	for i := 1; i < len(h.values); i++ {
		if parent := (i - 1) / h.d; h.compare(h.values[i], h.values[parent]) < 0 {
			t.Fatalf("values[%d] = %v is smaller than its parent values[%d] = %v", i, h.values[i], parent, h.values[parent])
		}
	}
}
