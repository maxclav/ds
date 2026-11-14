package heap

import (
	"math/bits"
	"slices"
	"testing"
)

func TestBinomialHeap(t *testing.T) {
	testHeap(t, func(compare func(a, b int) int, values ...int) Heap[int] {
		return NewBinomialHeapFunc(compare, values...)
	})
}

func TestBinomialHeapRootDegrees(t *testing.T) {
	// The root list mirrors the binary digits of n: one tree B_k per bit k set.
	tests := []struct {
		n    int
		want []int
	}{
		{0, nil},
		{1, []int{0}},
		{2, []int{1}},
		{3, []int{0, 1}},
		{7, []int{0, 1, 2}},
		{8, []int{3}},
		{13, []int{0, 2, 3}}, // 0b1101
		{16, []int{4}},
	}
	for _, tt := range tests {
		h := NewBinomialHeap[int]()
		for i := range tt.n {
			h.Push(tt.n - i)
		}
		h.checkInvariants(t)
		if got := h.rootDegrees(); !slices.Equal(got, tt.want) {
			t.Errorf("n=%d: root degrees %v, want %v", tt.n, got, tt.want)
		}
		if tt.n > 1 {
			h.Pop() // n-1 values: the digits of n-1
			h.checkInvariants(t)
			if got, want := len(h.rootDegrees()), bits.OnesCount(uint(tt.n-1)); got != want {
				t.Errorf("n=%d: %d roots after Pop, want %d", tt.n, got, want)
			}
		}
	}
}

func TestBinomialHeapMerge(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"both empty", nil, nil, nil},
		{"into an empty heap", nil, []int{3, 1, 2}, []int{1, 2, 3}},
		{"from an empty heap", []int{3, 1, 2}, nil, []int{1, 2, 3}},
		{"same sizes", []int{1, 4, 7, 10}, []int{2, 5, 8, 3}, []int{1, 2, 3, 4, 5, 7, 8, 10}},
		{"carries all the way", []int{1, 3, 5, 7, 9, 11, 13}, []int{2}, []int{1, 2, 3, 5, 7, 9, 11, 13}},
		{"three trees of one degree", []int{6, 4, 2}, []int{5, 3, 1}, []int{1, 2, 3, 4, 5, 6}},
		{"minimum from the other heap", []int{5, 6}, []int{1}, []int{1, 5, 6}},
		{"duplicates", []int{2, 2}, []int{2, 1}, []int{1, 2, 2, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := NewBinomialHeap(tt.a...), NewBinomialHeap(tt.b...)
			a.Merge(b)
			a.checkInvariants(t)
			b.checkInvariants(t)
			if n := b.Len(); n != 0 {
				t.Errorf("other.Len() = %d after Merge, want 0", n)
			}
			if got := popAll(t, a); !slices.Equal(got, tt.want) {
				t.Errorf("pop order = %v, want %v", got, tt.want)
			}
			b.Push(9) // the emptied heap is still usable
			if v, ok := b.Pop(); !ok || v != 9 {
				t.Errorf("other.Pop() = %d, %t after reuse, want 9, true", v, ok)
			}
		})
	}

	t.Run("with itself", func(t *testing.T) {
		h := NewBinomialHeap(1, 2)
		mustPanic(t, mergeItself, func() { h.Merge(h) })
	})
}

func TestBinomialHeapRandom(t *testing.T) {
	h := NewBinomialHeap[int]()
	runHeapOps(t, h, randomOps(4_000), h.checkInvariants, func(values ...int) {
		other := NewBinomialHeap(values...)
		h.Merge(other)
		if n := other.Len(); n != 0 {
			t.Fatalf("other.Len() = %d after Merge, want 0", n)
		}
	})
}

// rootDegrees returns the degrees of the root list, in order.
func (h *BinomialHeap[T]) rootDegrees() []int {
	var degrees []int
	for x := h.head; x != nil; x = x.sibling {
		degrees = append(degrees, x.degree)
	}
	return degrees
}

// checkInvariants checks that the roots have strictly increasing degrees, that
// each tree is a heap-ordered binomial tree, and that the sizes add up.
func (h *BinomialHeap[T]) checkInvariants(t *testing.T) {
	t.Helper()
	count, prev := 0, -1
	for x := h.head; x != nil; x = x.sibling {
		if x.degree <= prev {
			t.Fatalf("root of degree %d after one of degree %d", x.degree, prev)
		}
		prev = x.degree
		count += h.checkTree(t, x)
	}
	if count != h.size {
		t.Fatalf("%d nodes, but size is %d", count, h.size)
	}
}

// checkTree checks that x roots a heap-ordered binomial tree B_k, whose
// children have degrees k-1 down to 0, and returns its size, 2^k.
func (h *BinomialHeap[T]) checkTree(t *testing.T, x *binomialNode[T]) int {
	size, want := 1, x.degree-1
	for c := x.child; c != nil; c = c.sibling {
		if c.degree != want {
			t.Fatalf("child of degree %d, want %d", c.degree, want)
		}
		if h.compare(c.value, x.value) < 0 {
			t.Fatalf("child %v is smaller than its parent %v", c.value, x.value)
		}
		size += h.checkTree(t, c)
		want--
	}
	if want != -1 {
		t.Fatalf("node of degree %d has %d children", x.degree, x.degree-1-want)
	}
	if size != 1<<x.degree {
		t.Fatalf("tree of degree %d has %d nodes, want %d", x.degree, size, 1<<x.degree)
	}
	return size
}
