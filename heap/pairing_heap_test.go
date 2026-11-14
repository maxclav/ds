package heap

import (
	"slices"
	"testing"
)

func TestPairingHeap(t *testing.T) {
	testHeap(t, func(compare func(a, b int) int, values ...int) Heap[int] {
		return NewPairingHeapFunc(compare, values...)
	})
	testHandleHeap(t, func() *PairingHeap[int] { return NewPairingHeap[int]() })
}

func TestPairingHeapTwoPassPop(t *testing.T) {
	// Each push of a larger value adds a leftmost child to the root, so the
	// root 0 gets the children 8, 7, ..., 1, all leaves.
	h := NewPairingHeap(0, 1, 2, 3, 4, 5, 6, 7, 8)
	if got, want := childValues(h.root), []int{8, 7, 6, 5, 4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Fatalf("children of the root %v, want %v", got, want)
	}
	// Pass 1 pairs them left to right: 7(8), 5(6), 3(4), 1(2). Pass 2 melds
	// those right to left: 1 takes 3, then 5, then 7, each as leftmost child.
	h.Pop()
	h.checkInvariants(t)
	tests := []struct {
		node *PairingHeapNode[int]
		want []int
	}{
		{h.root, []int{7, 5, 3, 2}},
		{h.root.child, []int{8}},           // 7
		{h.root.child.next, []int{6}},      // 5
		{h.root.child.next.next, []int{4}}, // 3
		{h.root.child.next.next.next, nil}, // 2
	}
	for _, tt := range tests {
		if got := childValues(tt.node); !slices.Equal(got, tt.want) {
			t.Errorf("children of %d: %v, want %v", tt.node.value, got, tt.want)
		}
	}
}

func TestPairingHeapRandom(t *testing.T) {
	runHandleHeapOps(t,
		func() *PairingHeap[int] { return NewPairingHeap[int]() },
		randomOps(4_000),
		(*PairingHeap[int]).checkInvariants,
		func(n *PairingHeapNode[int]) bool { return n.id != nil },
	)
}

// childValues returns the values of the children of x, left to right.
func childValues(x *PairingHeapNode[int]) []int {
	var values []int
	for c := x.child; c != nil; c = c.next {
		values = append(values, c.value)
	}
	return values
}

// checkInvariants checks that the root has no siblings, then the whole tree,
// and that the sizes add up.
func (h *PairingHeap[T]) checkInvariants(t *testing.T) {
	t.Helper()
	count := 0
	if h.root != nil {
		if h.root.prev != nil || h.root.next != nil {
			t.Fatalf("root %v has a sibling or a parent", h.root.value)
		}
		count = h.checkTree(t, h.root)
	}
	if count != h.size {
		t.Fatalf("%d nodes, but size is %d", count, h.size)
	}
}

// checkTree checks the subtree of x (prev links, heap order, ownership) and
// returns its size.
func (h *PairingHeap[T]) checkTree(t *testing.T, x *PairingHeapNode[T]) int {
	if !h.owns(x) {
		t.Fatalf("node %v is not owned by its heap", x.value)
	}
	size, prev := 1, x
	for c := x.child; c != nil; prev, c = c, c.next {
		if c.prev != prev {
			t.Fatalf("node %v: wrong prev link", c.value)
		}
		if h.compare(c.value, x.value) < 0 {
			t.Fatalf("child %v is smaller than its parent %v", c.value, x.value)
		}
		size += h.checkTree(t, c)
	}
	return size
}

func TestPairingHeapRandomMerges(t *testing.T) {
	runMultiHandleHeapOps(t,
		func() *PairingHeap[int] { return NewPairingHeap[int]() },
		4_000,
		(*PairingHeap[int]).checkInvariants,
		func(n *PairingHeapNode[int]) bool { return n.id != nil },
	)
}
