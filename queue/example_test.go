package queue

import (
	"cmp"
	"fmt"
)

func ExampleNewArrayQueue() {
	q := NewArrayQueue[int]()
	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)
	fmt.Println(q, q.Len())
	// Output: [1 2 3] 3
}

func ExampleArrayQueue_Dequeue() {
	var q ArrayQueue[string] // the zero value is ready to use
	q.Enqueue("a")
	q.Enqueue("b")
	for q.Len() > 0 {
		v, _ := q.Dequeue()
		fmt.Println(v)
	}
	_, ok := q.Dequeue()
	fmt.Println(ok)
	// Output:
	// a
	// b
	// false
}

func ExampleNewLinkedListQueue() {
	q := NewLinkedListQueue[string]()
	q.Enqueue("x")
	q.Enqueue("y")
	front, _ := q.Peek()
	fmt.Println(front, q)
	// Output: x [x y]
}

func ExampleNewPriorityQueue() {
	pq := NewPriorityQueue(5, 1, 4)
	pq.Enqueue(2)
	for pq.Len() > 0 {
		v, _ := pq.Dequeue()
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 4
	// 5
}

func ExampleNewPriorityQueueFunc() {
	type job struct {
		name     string
		priority int
	}
	// Highest priority first: compare b to a instead of a to b.
	pq := NewPriorityQueueFunc(func(a, b job) int { return cmp.Compare(b.priority, a.priority) })
	pq.Enqueue(job{"backup", 1})
	pq.Enqueue(job{"page on-call", 9})
	pq.Enqueue(job{"deploy", 5})
	for j := range Drain[job](pq) {
		fmt.Println(j.priority, j.name)
	}
	// Output:
	// 9 page on-call
	// 5 deploy
	// 1 backup
}

func ExamplePriorityQueue_All() {
	pq := NewPriorityQueue(3, 1, 2)
	for v := range pq.All() {
		fmt.Println(v)
	}
	fmt.Println(pq.Len()) // All works on a copy: nothing was dequeued
	// Output:
	// 1
	// 2
	// 3
	// 3
}

// A CircularBuffer keeps the last values pushed, here to average the last
// three readings.
func ExampleNewCircularBuffer() {
	last := NewCircularBuffer[float64](3)
	for _, reading := range []float64{10, 20, 30, 40, 50} {
		last.PushBack(reading) // once full, this drops the oldest reading
		sum := 0.0
		for v := range last.All() {
			sum += v
		}
		fmt.Println(last, sum/float64(last.Len()))
	}
	// Output:
	// [10] 10
	// [10 20] 15
	// [10 20 30] 20
	// [20 30 40] 30
	// [30 40 50] 40
}

// The LeetCode 622 walkthrough: a circular queue of capacity 3 that rejects a
// push when full, by checking IsFull first.
func ExampleCircularBuffer_IsFull() {
	q := NewCircularBuffer[int](3)
	enQueue := func(v int) bool {
		if q.IsFull() {
			return false
		}
		q.Enqueue(v)
		return true
	}
	fmt.Println(enQueue(1), enQueue(2), enQueue(3), enQueue(4))
	fmt.Println(q.Back())
	fmt.Println(q.IsFull())
	q.Dequeue()
	fmt.Println(enQueue(4))
	fmt.Println(q.Back())
	// Output:
	// true true true false
	// 3 true
	// true
	// true
	// 4 true
}

func ExampleCircularBuffer_PushFront() {
	b := NewCircularBuffer[int](3)
	b.PushBack(1)
	b.PushBack(2)
	b.PushBack(3)
	b.PushFront(0) // full: the back value 3 is overwritten
	fmt.Println(b)
	// Output: [0 1 2]
}

func ExampleNewArrayDeque() {
	d := NewArrayDeque[int]()
	d.PushBack(2)
	d.PushBack(3)
	d.PushFront(1)
	front, _ := d.PopFront()
	back, _ := d.PopBack()
	fmt.Println(front, back, d)
	// Output: 1 3 [2]
}

func ExampleArrayDeque_Backward() {
	var d ArrayDeque[string] // the zero value is ready to use
	for _, s := range []string{"a", "b", "c"} {
		d.PushBack(s)
	}
	for s := range d.Backward() {
		fmt.Print(s)
	}
	fmt.Println()
	// Output: cba
}

// The monotonic queue pattern, on LeetCode 239 (sliding window maximum): the
// deque keeps the indexes of the window whose values could still be its
// maximum, their values decreasing from front to back, so the front is always
// the maximum of the current window. Every index is pushed and popped at most
// once, so the whole scan runs in O(n) instead of O(n*k).
func ExampleArrayDeque_slidingWindowMaximum() {
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	var window ArrayDeque[int] // indexes into nums
	var maxima []int
	for i, n := range nums {
		// Drop the front index once it slides out of the window.
		if front, ok := window.Front(); ok && front <= i-k {
			window.PopFront()
		}
		// Drop the values n beats: they can never be a maximum again.
		for back, ok := window.Back(); ok && nums[back] <= n; back, ok = window.Back() {
			window.PopBack()
		}
		window.PushBack(i)
		if i >= k-1 {
			front, _ := window.Front()
			maxima = append(maxima, nums[front])
		}
	}
	fmt.Println(maxima)
	// Output: [3 3 5 5 6 7]
}

func ExampleNewLinkedListDeque() {
	d := NewLinkedListDeque[int]()
	d.PushFront(2)
	d.PushFront(1)
	d.PushBack(3)
	fmt.Println(d.Front())
	fmt.Println(d.Back())
	fmt.Println(d)
	// Output:
	// 1 true
	// 3 true
	// [1 2 3]
}

func ExampleEnqueue() {
	q := NewArrayQueue[int]()
	Enqueue(q, 1, 2, 3)
	fmt.Println(q)
	// Output: [1 2 3]
}

func ExampleBroadcast() {
	fifo, pq := NewLinkedListQueue[int](), NewPriorityQueue[int]()
	Broadcast([]Queue[int]{fifo, pq}, 3, 1, 2)
	fmt.Println(fifo, pq)
	// Output: [3 1 2] [1 2 3]
}

// Drain makes a breadth-first search one loop: values enqueued while
// draining are yielded too. Here it lists a binary tree level by level.
func ExampleDrain() {
	children := map[string][]string{"root": {"a", "b"}, "a": {"c", "d"}, "b": {"e"}}
	q := NewArrayQueue[string]()
	q.Enqueue("root")
	var order []string
	for node := range Drain[string](q) {
		order = append(order, node)
		Enqueue(q, children[node]...)
	}
	fmt.Println(order)
	// Output: [root a b c d e]
}

func ExampleDequeue() {
	q := NewLinkedListQueue[int]()
	q.Enqueue(7)
	fmt.Println(Dequeue[int](q))
	fmt.Println(Dequeue[int](q))
	// Output:
	// 7 true
	// 0 false
}

func ExamplePeek() {
	q := NewArrayDeque[int]()
	q.Enqueue(7)
	fmt.Println(Peek[int](q))
	fmt.Println(q.Len())
	// Output:
	// 7 true
	// 1
}
