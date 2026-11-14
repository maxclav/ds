package heap

import (
	"cmp"
	"fmt"
)

func ExampleNewBinaryHeap() {
	h := NewBinaryHeap(5, 2, 8)
	h.Push(1)
	fmt.Println(h, h.Len())

	var sorted []int
	for h.Len() > 0 {
		v, _ := h.Pop()
		sorted = append(sorted, v)
	}
	fmt.Println(sorted)
	// Output:
	// [1 2 5 8] 4
	// [1 2 5 8]
}

func ExampleNewBinaryHeapFunc() {
	// A reversed compare makes a max-heap.
	h := NewBinaryHeapFunc(func(a, b int) int { return cmp.Compare(b, a) }, 3, 1, 4, 1, 5)
	top, _ := h.Peek()
	fmt.Println(top, h)
	// Output: 5 [5 4 3 1 1]
}

func ExampleBinaryHeap_All() {
	h := NewBinaryHeap(30, 10, 20)
	for v := range h.All() {
		fmt.Println(v)
	}
	fmt.Println(h.Len())
	// Output:
	// 10
	// 20
	// 30
	// 3
}

func ExampleNewDaryHeap() {
	h := NewDaryHeap(4, 9, 3, 7, 1)
	v, _ := h.Pop()
	fmt.Println(v, h)
	// Output: 1 [3 7 9]
}

func ExampleNewBinomialHeap() {
	h := NewBinomialHeap(4, 2, 6)
	h.Push(1)
	v, _ := h.Pop()
	fmt.Println(v, h)
	// Output: 1 [2 4 6]
}

func ExampleBinomialHeap_Merge() {
	a := NewBinomialHeap(1, 4, 7)
	b := NewBinomialHeap(2, 5)
	a.Merge(b)
	fmt.Println(a, b.Len())
	// Output: [1 2 4 5 7] 0
}

func ExampleNewFibonacciHeap() {
	h := NewFibonacciHeap("pear", "apple", "fig")
	v, _ := h.Pop()
	fmt.Println(v, h)
	// Output: apple [fig pear]
}

func ExampleFibonacciHeap_DecreaseKey() {
	type task struct {
		name     string
		priority int
	}
	h := NewFibonacciHeapFunc(func(a, b task) int { return cmp.Compare(a.priority, b.priority) })
	h.Push(task{"write docs", 3})
	bug := h.PushHandle(task{"fix bug", 5})
	h.Push(task{"review", 4})

	h.DecreaseKey(bug, task{"fix bug", 1}) // urgent now
	for h.Len() > 0 {
		t, _ := h.Pop()
		fmt.Println(t.priority, t.name)
	}
	// Output:
	// 1 fix bug
	// 3 write docs
	// 4 review
}

func ExampleFibonacciHeap_Merge() {
	a := NewFibonacciHeap(3, 8)
	b := NewFibonacciHeap[int]()
	n := b.PushHandle(9)
	a.Merge(b)
	a.DecreaseKey(n, 1) // the handle now belongs to a
	fmt.Println(a, b.Len())
	// Output: [1 3 8] 0
}

func ExampleNewPairingHeap() {
	h := NewPairingHeap(5, 3, 9)
	v, _ := h.Peek()
	fmt.Println(v, h.Len())
	// Output: 3 3
}

func ExamplePairingHeap_DecreaseKey() {
	h := NewPairingHeap(5, 8)
	n := h.PushHandle(9)
	h.DecreaseKey(n, 2)
	fmt.Println(n.Value(), h)
	// Output: 2 [2 5 8]
}

func ExamplePairingHeap_Merge() {
	a := NewPairingHeap(4, 6)
	b := NewPairingHeap(5, 1)
	a.Merge(b)
	fmt.Println(a, b.Len())
	// Output: [1 4 5 6] 0
}
