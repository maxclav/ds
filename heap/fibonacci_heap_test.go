package heap

import (
	"slices"
	"testing"
)

func TestFibonacciHeap(t *testing.T) {
	testHeap(t, func(compare func(a, b int) int, values ...int) Heap[int] {
		return NewFibonacciHeapFunc(compare, values...)
	})
	testHandleHeap(t, func() *FibonacciHeap[int] { return NewFibonacciHeap[int]() })
}

func TestFibonacciHeapConsolidate(t *testing.T) {
	// Push only adds roots. The first Pop links the n-1 that are left into
	// trees of distinct degrees: one per bit set in n-1, like binomial trees.
	tests := []struct {
		n           int
		wantDegrees []int
	}{
		{1, nil},
		{2, []int{0}},
		{4, []int{0, 1}},
		{9, []int{3}},
		{16, []int{0, 1, 2, 3}},
	}
	for _, tt := range tests {
		h := NewFibonacciHeap[int]()
		for i := range tt.n {
			h.Push(i)
		}
		if got := len(h.roots()); got != tt.n {
			t.Errorf("n=%d: %d roots before Pop, want %d", tt.n, got, tt.n)
		}
		h.Pop()
		h.checkInvariants(t)
		var degrees []int
		for _, x := range h.roots() {
			degrees = append(degrees, x.degree)
		}
		slices.Sort(degrees)
		if !slices.Equal(degrees, tt.wantDegrees) {
			t.Errorf("n=%d: root degrees after Pop %v, want %v", tt.n, degrees, tt.wantDegrees)
		}
	}
}

func TestFibonacciHeapCascadingCut(t *testing.T) {
	h := NewFibonacciHeap[int]()
	nodes := make(map[int]*FibonacciHeapNode[int])
	for v := 0; v <= 80; v += 10 {
		nodes[v] = h.PushHandle(v)
	}
	h.Pop()
	// Consolidating 80, 70, ..., 10 in that order builds one tree:
	//
	//	10
	//	├── 20
	//	├── 30 ── 40
	//	└── 50
	//	    ├── 60
	//	    └── 70 ── 80
	h.checkInvariants(t)
	if got := rootValues(h); !slices.Equal(got, []int{10}) || nodes[10].degree != 3 {
		t.Fatalf("roots after Pop %v, degree of 10 is %d, want [10] and 3", got, nodes[10].degree)
	}
	steps := []struct {
		name       string
		node, to   int
		wantRoots  []int // root values, sorted
		wantMarked []int // values of marked nodes, sorted
	}{
		// 80 drops below 70: cut to the roots, and 70 gets marked.
		{"first child lost", 80, 65, []int{10, 65}, []int{70}},
		// 60 drops below 50: cut, and 50 gets marked.
		{"another parent", 60, 45, []int{10, 45, 65}, []int{50, 70}},
		// 70 drops below 50: cut, and 50, already marked, is cut too.
		{"cascading cut", 70, 47, []int{10, 45, 47, 50, 65}, nil},
	}
	for _, s := range steps {
		h.DecreaseKey(nodes[s.node], s.to)
		h.checkInvariants(t)
		if got := rootValues(h); !slices.Equal(got, s.wantRoots) {
			t.Errorf("%s: roots %v, want %v", s.name, got, s.wantRoots)
		}
		if got := markedValues(h); !slices.Equal(got, s.wantMarked) {
			t.Errorf("%s: marked %v, want %v", s.name, got, s.wantMarked)
		}
	}
	if d := nodes[10].degree; d != 2 {
		t.Errorf("degree of 10 is %d after the cascading cut, want 2", d)
	}
	if got, want := popAll(t, h), []int{10, 20, 30, 40, 45, 47, 50, 65}; !slices.Equal(got, want) {
		t.Errorf("pop order = %v, want %v", got, want)
	}
}

func TestFibonacciHeapCascadingCutChain(t *testing.T) {
	h := NewFibonacciHeap[int]()
	nodes := make(map[int]*FibonacciHeapNode[int])
	for v := 0; v <= 160; v += 10 {
		nodes[v] = h.PushHandle(v)
	}
	h.Pop()
	// One tree B_4. The path that matters is 10 ── 90 ── 130 ── 150:
	//
	//	10
	//	├── 90
	//	│   ├── 100
	//	│   ├── 130
	//	│   │   ├── 140
	//	│   │   └── 150 ── 160
	//	│   └── 110 ── 120
	//	└── 20, 30 ── 40, 50 (and its subtree)
	h.checkInvariants(t)
	if nodes[130].parent != nodes[90] || nodes[90].parent != nodes[10] || nodes[150].parent != nodes[130] {
		t.Fatal("unexpected tree shape after Pop")
	}
	steps := []struct {
		name       string
		node, to   int
		wantRoots  []int
		wantMarked []int
	}{
		{"mark 90", 100, 85, []int{10, 85}, []int{90}},
		{"mark 130", 140, 125, []int{10, 85, 125}, []int{90, 130}},
		// 150 is cut, then 130 and 90, both marked: the cut climbs two levels.
		{"cascade over two marked nodes", 150, 127, []int{10, 85, 90, 125, 127, 130}, nil},
	}
	for _, s := range steps {
		h.DecreaseKey(nodes[s.node], s.to)
		h.checkInvariants(t)
		if got := rootValues(h); !slices.Equal(got, s.wantRoots) {
			t.Errorf("%s: roots %v, want %v", s.name, got, s.wantRoots)
		}
		if got := markedValues(h); !slices.Equal(got, s.wantMarked) {
			t.Errorf("%s: marked %v, want %v", s.name, got, s.wantMarked)
		}
	}
	want := []int{10, 20, 30, 40, 50, 60, 70, 80, 85, 90, 110, 120, 125, 127, 130, 160}
	if got := popAll(t, h); !slices.Equal(got, want) {
		t.Errorf("pop order = %v, want %v", got, want)
	}
}

func TestFibonacciHeapRandom(t *testing.T) {
	runHandleHeapOps(t,
		func() *FibonacciHeap[int] { return NewFibonacciHeap[int]() },
		randomOps(4_000),
		(*FibonacciHeap[int]).checkInvariants,
		func(n *FibonacciHeapNode[int]) bool { return n.id != nil },
	)
}

// roots returns the nodes of the root list, starting at the minimum.
func (h *FibonacciHeap[T]) roots() []*FibonacciHeapNode[T] {
	var roots []*FibonacciHeapNode[T]
	if h.min == nil {
		return roots
	}
	for x := h.min; ; {
		roots = append(roots, x)
		if x = x.right; x == h.min {
			return roots
		}
	}
}

// rootValues returns the sorted values of the roots of h.
func rootValues(h *FibonacciHeap[int]) []int {
	var values []int
	for _, x := range h.roots() {
		values = append(values, x.value)
	}
	slices.Sort(values)
	return values
}

// markedValues returns the sorted values of the marked nodes of h.
func markedValues(h *FibonacciHeap[int]) []int {
	var values []int
	var visit func(first *FibonacciHeapNode[int])
	visit = func(first *FibonacciHeapNode[int]) {
		for x := first; ; {
			if x.marked {
				values = append(values, x.value)
			}
			if x.child != nil {
				visit(x.child)
			}
			if x = x.right; x == first {
				return
			}
		}
	}
	if h.min != nil {
		visit(h.min)
	}
	slices.Sort(values)
	return values
}

// checkInvariants checks the root list (circular links, no parent, no mark,
// min is the smallest), then every tree, and that the sizes add up.
func (h *FibonacciHeap[T]) checkInvariants(t *testing.T) {
	t.Helper()
	count := 0
	for _, x := range h.roots() {
		if x.parent != nil || x.marked {
			t.Fatalf("root %v has a parent or a mark", x.value)
		}
		if h.compare(x.value, h.min.value) < 0 {
			t.Fatalf("root %v is smaller than min %v", x.value, h.min.value)
		}
		count += h.checkTree(t, x)
	}
	if count != h.size {
		t.Fatalf("%d nodes, but size is %d", count, h.size)
	}
}

// checkTree checks the subtree of x (sibling links, parents, degrees, heap
// order, ownership) and the bound behind the name: a node of degree k has at
// least F(k+2) nodes in its subtree. It returns the size of the subtree.
func (h *FibonacciHeap[T]) checkTree(t *testing.T, x *FibonacciHeapNode[T]) int {
	if x.right.left != x || x.left.right != x {
		t.Fatalf("broken sibling links at %v", x.value)
	}
	if !h.owns(x) {
		t.Fatalf("node %v is not owned by its heap", x.value)
	}
	size, degree := 1, 0
	if first := x.child; first != nil {
		for c := first; ; {
			if c.parent != x {
				t.Fatalf("child %v does not point to its parent %v", c.value, x.value)
			}
			if h.compare(c.value, x.value) < 0 {
				t.Fatalf("child %v is smaller than its parent %v", c.value, x.value)
			}
			size += h.checkTree(t, c)
			degree++
			if c = c.right; c == first {
				break
			}
		}
	}
	if degree != x.degree {
		t.Fatalf("node %v has %d children, degree says %d", x.value, degree, x.degree)
	}
	if f := fibonacci(x.degree + 2); size < f {
		t.Fatalf("node %v of degree %d has %d nodes in its subtree, want at least F(%d) = %d", x.value, x.degree, size, x.degree+2, f)
	}
	return size
}

// fibonacci returns F(n), with F(0) = 0 and F(1) = 1.
func fibonacci(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}

func TestFibonacciHeapRandomMerges(t *testing.T) {
	runMultiHandleHeapOps(t,
		func() *FibonacciHeap[int] { return NewFibonacciHeap[int]() },
		4_000,
		(*FibonacciHeap[int]).checkInvariants,
		func(n *FibonacciHeapNode[int]) bool { return n.id != nil },
	)
}
