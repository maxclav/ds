package heap

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

const (
	notInHeap    = "heap: node is not in this heap"
	greaterValue = "heap: new value is greater than the current one"
	mergeItself  = "heap: merge a heap with itself"
)

// testHeap checks the Heap contract. newHeap returns a heap ordered by
// compare that holds values.
func testHeap(t *testing.T, newHeap func(compare func(a, b int) int, values ...int) Heap[int]) {
	t.Helper()

	t.Run("Empty", func(t *testing.T) {
		h := newHeap(cmp.Compare[int])
		if n := h.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if v, ok := h.Peek(); ok || v != 0 {
			t.Errorf("Peek() = %d, %t, want 0, false", v, ok)
		}
		if v, ok := h.Pop(); ok || v != 0 {
			t.Errorf("Pop() = %d, %t, want 0, false", v, ok)
		}
		if s := h.String(); s != "[]" {
			t.Errorf("String() = %q, want %q", s, "[]")
		}
	})

	t.Run("Order", func(t *testing.T) {
		tests := []struct {
			name            string
			initial, pushed []int
			want            []int
		}{
			{"one value", nil, []int{7}, []int{7}},
			{"ascending", nil, []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
			{"descending", nil, []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
			{"shuffled", nil, []int{5, 3, 8, 1, 9, 2, 7}, []int{1, 2, 3, 5, 7, 8, 9}},
			{"duplicates", nil, []int{2, 1, 2, 1, 2}, []int{1, 1, 2, 2, 2}},
			{"all equal", nil, []int{4, 4, 4}, []int{4, 4, 4}},
			{"negatives", nil, []int{0, -5, 3, -1}, []int{-5, -1, 0, 3}},
			{"initial values", []int{9, 4, 6, 1}, nil, []int{1, 4, 6, 9}},
			{"initial then pushed", []int{9, 4, 6}, []int{5, 1, 10}, []int{1, 4, 5, 6, 9, 10}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := newHeap(cmp.Compare[int], tt.initial...)
				for _, v := range tt.pushed {
					h.Push(v)
				}
				if n := h.Len(); n != len(tt.want) {
					t.Errorf("Len() = %d, want %d", n, len(tt.want))
				}
				if v, ok := h.Peek(); !ok || v != tt.want[0] {
					t.Errorf("Peek() = %d, %t, want %d, true", v, ok, tt.want[0])
				}
				if got := popAll(t, h); !slices.Equal(got, tt.want) {
					t.Errorf("pop order = %v, want %v", got, tt.want)
				}
			})
		}
	})

	t.Run("Len", func(t *testing.T) {
		h := newHeap(cmp.Compare[int], 3, 1)
		steps := []struct {
			name string
			do   func()
			want int
		}{
			{"initial values", func() {}, 2},
			{"Push", func() { h.Push(2) }, 3},
			{"Peek", func() { h.Peek() }, 3},
			{"String", func() { _ = h.String() }, 3},
			{"Pop", func() { h.Pop() }, 2},
			{"Pop", func() { h.Pop() }, 1},
			{"Pop", func() { h.Pop() }, 0},
			{"Pop on empty", func() { h.Pop() }, 0},
		}
		for _, s := range steps {
			s.do()
			if n := h.Len(); n != s.want {
				t.Fatalf("after %s: Len() = %d, want %d", s.name, n, s.want)
			}
		}
	})

	t.Run("ClearThenReuse", func(t *testing.T) {
		h := newHeap(cmp.Compare[int], 3, 1, 2)
		h.Push(0)
		h.Clear()
		if n := h.Len(); n != 0 {
			t.Errorf("Len() after Clear = %d, want 0", n)
		}
		if v, ok := h.Peek(); ok {
			t.Errorf("Peek() after Clear = %d, true, want 0, false", v)
		}
		if v, ok := h.Pop(); ok {
			t.Errorf("Pop() after Clear = %d, true, want 0, false", v)
		}
		if s := h.String(); s != "[]" {
			t.Errorf("String() after Clear = %q, want %q", s, "[]")
		}
		h.Clear() // clearing an empty heap is fine
		for _, v := range []int{5, 4, 6} {
			h.Push(v)
		}
		if got, want := popAll(t, h), []int{4, 5, 6}; !slices.Equal(got, want) {
			t.Errorf("pop order after reuse = %v, want %v", got, want)
		}
	})

	t.Run("String", func(t *testing.T) {
		tests := []struct {
			values []int
			want   string
		}{
			{nil, "[]"},
			{[]int{1}, "[1]"},
			{[]int{3, 1, 2}, "[1 2 3]"},
			{[]int{2, -1, 2, 0}, "[-1 0 2 2]"},
		}
		for _, tt := range tests {
			h := newHeap(cmp.Compare[int], tt.values...)
			if got := h.String(); got != tt.want {
				t.Errorf("String() of %v = %q, want %q", tt.values, got, tt.want)
			}
			if got := fmt.Sprint(h); got != tt.want {
				t.Errorf("fmt.Sprint of %v = %q, want %q", tt.values, got, tt.want)
			}
			// String works on a copy: the heap still pops everything in order.
			if got, want := popAll(t, h), slices.Sorted(slices.Values(tt.values)); !slices.Equal(got, want) {
				t.Errorf("pop order after String = %v, want %v", got, want)
			}
		}
	})

	t.Run("HeapSort", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		for _, n := range []int{0, 1, 2, 3, 10, 100, 1000} {
			values := make([]int, n)
			for i := range values {
				values[i] = rng.IntN(500) - 250 // plenty of duplicates
			}
			want := slices.Clone(values)
			slices.Sort(want)

			built := newHeap(cmp.Compare[int], values...)
			if got := popAll(t, built); !slices.Equal(got, want) {
				t.Errorf("n=%d: sorting the initial values: got %v, want %v", n, got, want)
			}
			pushed := newHeap(cmp.Compare[int])
			for _, v := range values {
				pushed.Push(v)
			}
			if got := popAll(t, pushed); !slices.Equal(got, want) {
				t.Errorf("n=%d: sorting pushed values: got %v, want %v", n, got, want)
			}
		}
	})

	t.Run("MaxHeap", func(t *testing.T) {
		reversed := func(a, b int) int { return cmp.Compare(b, a) }
		h := newHeap(reversed, 3, 9, 1)
		h.Push(7)
		h.Push(5)
		if v, ok := h.Peek(); !ok || v != 9 {
			t.Errorf("Peek() = %d, %t, want 9, true", v, ok)
		}
		if s, want := h.String(), "[9 7 5 3 1]"; s != want {
			t.Errorf("String() = %q, want %q", s, want)
		}
		if got, want := popAll(t, h), []int{9, 7, 5, 3, 1}; !slices.Equal(got, want) {
			t.Errorf("pop order = %v, want %v", got, want)
		}
	})

}

// popAll pops every value of h, smallest first, and checks that h ends empty.
func popAll(t *testing.T, h Heap[int]) []int {
	t.Helper()
	var got []int
	for n := h.Len(); n > 0; n-- {
		v, ok := h.Pop()
		if !ok {
			t.Fatalf("Pop() = _, false with Len() = %d", h.Len())
		}
		got = append(got, v)
	}
	if v, ok := h.Pop(); ok {
		t.Fatalf("Pop() = %d, true after popping Len() values", v)
	}
	if n := h.Len(); n != 0 {
		t.Fatalf("Len() = %d after popping everything, want 0", n)
	}
	return got
}

// mustPanic checks that f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r != want {
			t.Errorf("panic = %v, want %q", r, want)
		}
	}()
	f()
}

// randomOps returns n pseudo-random bytes for runHeapOps and runHandleHeapOps,
// the same ones on every run.
func randomOps(n int) []byte {
	rng := rand.New(rand.NewPCG(1, 2))
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(rng.UintN(256))
	}
	return data
}

// opReader hands out the bytes of an input one at a time, then zeros.
type opReader []byte

func (r *opReader) next() byte {
	if len(*r) == 0 {
		return 0
	}
	b := (*r)[0]
	*r = (*r)[1:]
	return b
}

// sortedString formats the values like String should.
func sortedString(values []int) string {
	return fmt.Sprint(slices.Sorted(slices.Values(values)))
}

// runHeapOps decodes data into Push, Pop, Peek, String, Clear and Merge
// operations, runs them on the min-heap h and on a slice model, and fails at
// the first disagreement. check verifies the structural invariants of h after
// every step. merge, when not nil, merges a new heap holding values into h.
func runHeapOps(t *testing.T, h Heap[int], data []byte, check func(*testing.T), merge func(values ...int)) {
	t.Helper()
	var model []int
	r := opReader(data)
	for len(r) > 0 {
		op := r.next()
		switch op % 8 {
		case 0, 1, 2:
			v := int(r.next())
			h.Push(v)
			model = append(model, v)
		case 3, 4:
			got, ok := h.Pop()
			if len(model) == 0 {
				if ok {
					t.Fatalf("Pop() on an empty heap = %d, true", got)
				}
				break
			}
			i := slices.Index(model, slices.Min(model))
			if !ok || got != model[i] {
				t.Fatalf("Pop() = %d, %t, want %d, true", got, ok, model[i])
			}
			model = slices.Delete(model, i, i+1)
		case 5:
			checkPeek(t, h, model)
		case 6:
			if merge == nil {
				checkPeek(t, h, model)
				break
			}
			values := make([]int, r.next()%8)
			for i := range values {
				values[i] = int(r.next())
			}
			merge(values...)
			model = append(model, values...)
		case 7:
			if op == 0xff && r.next() == 0xff {
				h.Clear()
				model = nil
				break
			}
			if got, want := h.String(), sortedString(model); got != want {
				t.Fatalf("String() = %q, want %q", got, want)
			}
		}
		if got := h.Len(); got != len(model) {
			t.Fatalf("Len() = %d, want %d", got, len(model))
		}
		check(t)
	}
}

// checkPeek checks that Peek returns the smallest value of model.
func checkPeek(t *testing.T, h Heap[int], model []int) {
	t.Helper()
	got, ok := h.Peek()
	if len(model) == 0 {
		if ok {
			t.Fatalf("Peek() on an empty heap = %d, true", got)
		}
		return
	}
	if want := slices.Min(model); !ok || got != want {
		t.Fatalf("Peek() = %d, %t, want %d, true", got, ok, want)
	}
}

// handleHeap is the API that FibonacciHeap and PairingHeap add to Heap.
type handleHeap[H, N any] interface {
	Heap[int]
	PushHandle(value int) N
	DecreaseKey(node N, value int)
	Merge(other H)
}

// handle is the API of FibonacciHeapNode and PairingHeapNode.
type handle interface {
	Value() int
}

// testHandleHeap checks PushHandle, DecreaseKey and Merge. newHeap returns an
// empty min-heap.
func testHandleHeap[H handleHeap[H, N], N handle](t *testing.T, newHeap func() H) {
	t.Helper()

	t.Run("DecreaseKey", func(t *testing.T) {
		type decrease struct{ node, to int }
		tens := func(n int) []int { // 0, 10, 20, ... so node i holds 10*i
			values := make([]int, n)
			for i := range values {
				values[i] = 10 * i
			}
			return values
		}
		tests := []struct {
			name      string
			values    []int // pushed with PushHandle: node i holds values[i]
			pops      int   // pops before the decreases, so that trees form
			decreases []decrease
			want      []int // pop order afterwards
		}{
			{"only value", []int{5}, 0, []decrease{{0, 1}}, []int{1}},
			{"new minimum", []int{5, 7, 9}, 0, []decrease{{2, 1}}, []int{1, 5, 7}},
			{"same value", []int{3, 4}, 0, []decrease{{1, 4}}, []int{3, 4}},
			{"tie with the minimum", []int{2, 3}, 0, []decrease{{1, 2}}, []int{2, 2}},
			{"still above its parent", tens(9), 1, []decrease{{8, 75}}, []int{10, 20, 30, 40, 50, 60, 70, 75}},
			{"below its parent", tens(9), 1, []decrease{{8, 15}}, []int{10, 15, 20, 30, 40, 50, 60, 70}},
			{"below the minimum", tens(9), 1, []decrease{{5, -1}}, []int{-1, 10, 20, 30, 40, 60, 70, 80}},
			{"same node twice", tens(9), 1, []decrease{{6, 55}, {6, 5}}, []int{5, 10, 20, 30, 40, 50, 70, 80}},
			{
				"deep nodes one after another", tens(17), 1,
				[]decrease{{16, 1}, {15, 2}, {14, 3}, {13, 4}, {12, 5}},
				[]int{1, 2, 3, 4, 5, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := newHeap()
				nodes := make([]N, len(tt.values))
				for i, v := range tt.values {
					nodes[i] = h.PushHandle(v)
				}
				for range tt.pops {
					h.Pop()
				}
				for _, d := range tt.decreases {
					h.DecreaseKey(nodes[d.node], d.to)
					if got := nodes[d.node].Value(); got != d.to {
						t.Errorf("Value() = %d after DecreaseKey to %d", got, d.to)
					}
				}
				if got := popAll(t, h); !slices.Equal(got, tt.want) {
					t.Errorf("pop order = %v, want %v", got, tt.want)
				}
			})
		}
	})

	t.Run("Merge", func(t *testing.T) {
		tests := []struct {
			name    string
			a, b    []int
			want    []int
			decrDst int // after the merge, decrease the first node of b to this
		}{
			{"both empty", nil, nil, nil, 0},
			{"into an empty heap", nil, []int{3, 1, 2}, []int{0, 1, 2}, 0},
			{"from an empty heap", []int{3, 1, 2}, nil, []int{1, 2, 3}, 0},
			{"interleaved", []int{1, 4, 7}, []int{2, 5, 8, 3}, []int{1, 2, 3, 4, 5, 7, 8}, 2},
			{"minimum from the other heap", []int{5, 6}, []int{1}, []int{-3, 5, 6}, -3},
			{"duplicates", []int{2, 2}, []int{2, 1}, []int{1, 2, 2, 2}, 2},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				a, b := newHeap(), newHeap()
				for _, v := range tt.a {
					a.PushHandle(v)
				}
				var bNodes []N
				for _, v := range tt.b {
					bNodes = append(bNodes, b.PushHandle(v))
				}
				a.Merge(b)
				if n := b.Len(); n != 0 {
					t.Errorf("other.Len() = %d after Merge, want 0", n)
				}
				if v, ok := b.Peek(); ok {
					t.Errorf("other.Peek() = %d, true after Merge, want 0, false", v)
				}
				if n, want := a.Len(), len(tt.a)+len(tt.b); n != want {
					t.Errorf("Len() = %d after Merge, want %d", n, want)
				}
				if len(bNodes) > 0 {
					a.DecreaseKey(bNodes[0], tt.decrDst) // handles from b now belong to a
					mustPanic(t, notInHeap, func() { b.DecreaseKey(bNodes[0], tt.decrDst) })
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
	})

	t.Run("HandlesFollowMerges", func(t *testing.T) {
		a, b, c := newHeap(), newHeap(), newHeap()
		a.PushHandle(50)
		nb := b.PushHandle(60)
		nc := c.PushHandle(70)
		b.Merge(c)
		a.Merge(b)
		a.DecreaseKey(nc, 10)
		a.DecreaseKey(nb, 20)
		if got, want := popAll(t, a), []int{10, 20, 50}; !slices.Equal(got, want) {
			t.Errorf("pop order = %v, want %v", got, want)
		}
		mustPanic(t, notInHeap, func() { a.DecreaseKey(nc, 0) }) // popped
		n := c.PushHandle(1)                                     // c was emptied by the merge, and works alone
		c.DecreaseKey(n, 0)
		mustPanic(t, notInHeap, func() { a.DecreaseKey(n, 0) })
		mustPanic(t, notInHeap, func() { b.DecreaseKey(n, 0) })

		a.Merge(c)
		a.Clear()
		mustPanic(t, notInHeap, func() { a.DecreaseKey(n, 0) })
	})

	t.Run("HandlesFollowMergesOfMerges", func(t *testing.T) {
		// Merging two merged pairs chains a handle of d through the IDs of c
		// and a: finding its heap walks (and halves) a path of two links.
		a, b, c, d := newHeap(), newHeap(), newHeap(), newHeap()
		nodes := []N{a.PushHandle(10), b.PushHandle(20), c.PushHandle(30), d.PushHandle(40)}
		a.Merge(b)
		c.Merge(d)
		a.Merge(c)
		for i, n := range slices.Backward(nodes) {
			a.DecreaseKey(n, i) // 40 becomes 3, 30 becomes 2, ...
			for _, other := range []H{b, c, d} {
				mustPanic(t, notInHeap, func() { other.DecreaseKey(n, i) })
			}
		}
		if got, want := popAll(t, a), []int{0, 1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("pop order = %v, want %v", got, want)
		}
	})

	t.Run("Panics", func(t *testing.T) {
		tests := []struct {
			name string
			want string
			f    func()
		}{
			{"greater value", greaterValue, func() {
				h := newHeap()
				h.DecreaseKey(h.PushHandle(5), 6)
			}},
			{"popped node", notInHeap, func() {
				h := newHeap()
				n := h.PushHandle(5)
				h.Pop()
				h.DecreaseKey(n, 1)
			}},
			{"cleared node", notInHeap, func() {
				h := newHeap()
				n := h.PushHandle(5)
				h.Clear()
				h.DecreaseKey(n, 1)
			}},
			{"node of another heap", notInHeap, func() {
				a, b := newHeap(), newHeap()
				n := a.PushHandle(5)
				b.PushHandle(7)
				b.DecreaseKey(n, 1)
			}},
			{"node merged away", notInHeap, func() {
				a, b := newHeap(), newHeap()
				n := a.PushHandle(5)
				b.Merge(a)
				a.DecreaseKey(n, 1)
			}},
			{"nil node", notInHeap, func() {
				var n N
				newHeap().DecreaseKey(n, 1)
			}},
			{"merge with itself", mergeItself, func() {
				h := newHeap()
				h.Merge(h)
			}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
		}
	})
}

// runHandleHeapOps is runHeapOps for heaps with handles: it decodes data into
// PushHandle, Pop, Peek, String, DecreaseKey, Merge and Clear operations and
// checks every handle against the model too. check verifies the structural
// invariants of a heap and inHeap reports whether a node is still in a heap.
func runHandleHeapOps[H handleHeap[H, N], N handle](t *testing.T, newHeap func() H, data []byte, check func(H, *testing.T), inHeap func(N) bool) {
	t.Helper()
	h := newHeap()
	var (
		nodes []N   // handles of the values in h
		model []int // model[i] is the value of nodes[i]
	)
	r := opReader(data)
	for len(r) > 0 {
		op := r.next()
		switch op % 8 {
		case 0, 1:
			v := int(r.next())
			nodes = append(nodes, h.PushHandle(v))
			model = append(model, v)
		case 2, 3:
			got, ok := h.Pop()
			if len(model) == 0 {
				if ok {
					t.Fatalf("Pop() on an empty heap = %d, true", got)
				}
				break
			}
			if want := slices.Min(model); !ok || got != want {
				t.Fatalf("Pop() = %d, %t, want %d, true", got, ok, want)
			}
			gone := slices.IndexFunc(nodes, func(n N) bool { return !inHeap(n) })
			if gone < 0 || model[gone] != got {
				t.Fatalf("Pop() = %d, but no handle holding %d left the heap", got, got)
			}
			nodes = slices.Delete(nodes, gone, gone+1)
			model = slices.Delete(model, gone, gone+1)
		case 4:
			checkPeek(t, h, model)
		case 5:
			if len(nodes) == 0 {
				checkPeek(t, h, model)
				break
			}
			i := int(r.next()) % len(nodes)
			model[i] -= int(r.next() % 16)
			h.DecreaseKey(nodes[i], model[i])
		case 6:
			other := newHeap()
			for range r.next() % 8 {
				v := int(r.next())
				nodes = append(nodes, other.PushHandle(v))
				model = append(model, v)
			}
			h.Merge(other)
			if n := other.Len(); n != 0 {
				t.Fatalf("other.Len() = %d after Merge, want 0", n)
			}
			check(other, t)
		case 7:
			if op == 0xff && r.next() == 0xff {
				h.Clear()
				if len(nodes) > 0 {
					mustPanic(t, notInHeap, func() { h.DecreaseKey(nodes[0], model[0]) })
				}
				nodes, model = nil, nil
				break
			}
			if got, want := h.String(), sortedString(model); got != want {
				t.Fatalf("String() = %q, want %q", got, want)
			}
		}
		if got := h.Len(); got != len(model) {
			t.Fatalf("Len() = %d, want %d", got, len(model))
		}
		for i, n := range nodes {
			if !inHeap(n) || n.Value() != model[i] {
				t.Fatalf("handle %d: in heap %t, Value() %d, want true, %d", i, inHeap(n), n.Value(), model[i])
			}
		}
		check(h, t)
	}
}

// runMultiHandleHeapOps runs random operations over a few heaps with handles,
// where runHandleHeapOps only ever merges a fresh heap into one: heaps that
// already hold trees merge in both directions, Clear is frequent, and every
// DecreaseKey through the wrong heap, on a popped or cleared handle, or to a
// greater value must panic. A slice model per heap checks every result.
func runMultiHandleHeapOps[H handleHeap[H, N], N handle](t *testing.T, newHeap func() H, steps int, check func(H, *testing.T), inHeap func(N) bool) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	heaps := []H{newHeap(), newHeap(), newHeap(), newHeap()}
	nodes := make([][]N, len(heaps)) // nodes[i] are the handles in heaps[i]
	model := make([][]int, len(heaps))
	var gone []N // popped or cleared handles
	for range steps {
		i, j := rng.IntN(len(heaps)), rng.IntN(len(heaps))
		h := heaps[i]
		switch op := rng.IntN(16); {
		case op < 6:
			v := rng.IntN(64)
			nodes[i] = append(nodes[i], h.PushHandle(v))
			model[i] = append(model[i], v)
		case op < 9:
			got, ok := h.Pop()
			if len(model[i]) == 0 {
				if ok {
					t.Fatalf("Pop() on an empty heap = %d, true", got)
				}
				break
			}
			k := slices.IndexFunc(nodes[i], func(n N) bool { return !inHeap(n) })
			if want := slices.Min(model[i]); !ok || got != want || k < 0 || model[i][k] != got {
				t.Fatalf("Pop() = %d, %t, want %d, true and its handle out of the heap", got, ok, want)
			}
			gone = append(gone, nodes[i][k])
			nodes[i], model[i] = slices.Delete(nodes[i], k, k+1), slices.Delete(model[i], k, k+1)
		case op < 12:
			if len(nodes[i]) == 0 {
				break
			}
			k := rng.IntN(len(nodes[i]))
			n, v := nodes[i][k], model[i][k]-rng.IntN(8)
			mustPanic(t, greaterValue, func() { h.DecreaseKey(n, model[i][k]+1) })
			if j != i {
				mustPanic(t, notInHeap, func() { heaps[j].DecreaseKey(n, v) })
			}
			h.DecreaseKey(n, v)
			model[i][k] = v
		case op < 14:
			if i == j {
				mustPanic(t, mergeItself, func() { h.Merge(h) })
				break
			}
			h.Merge(heaps[j])
			nodes[i], model[i] = append(nodes[i], nodes[j]...), append(model[i], model[j]...)
			nodes[j], model[j] = nil, nil
		case op < 15:
			if got, want := h.String(), sortedString(model[i]); got != want {
				t.Fatalf("String() = %q, want %q", got, want)
			}
		default:
			h.Clear()
			gone = append(gone, nodes[i]...)
			nodes[i], model[i] = nil, nil
		}
		if len(gone) > 0 {
			n := gone[rng.IntN(len(gone))]
			mustPanic(t, notInHeap, func() { heaps[j].DecreaseKey(n, -1) })
		}
		for i, h := range heaps {
			if got := h.Len(); got != len(model[i]) {
				t.Fatalf("heap %d: Len() = %d, want %d", i, got, len(model[i]))
			}
			checkPeek(t, h, model[i])
			for k, n := range nodes[i] {
				if n.Value() != model[i][k] {
					t.Fatalf("heap %d: handle Value() = %d, want %d", i, n.Value(), model[i][k])
				}
			}
			check(h, t)
		}
	}
}
