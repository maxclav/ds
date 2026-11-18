package queue

import (
	stdheap "container/heap"
	"container/list"
	"testing"
)

// benchSize is the number of values the benchmarks keep in a queue.
const benchSize = 1024

var benchQueues = []struct {
	name     string
	newQueue func() Queue[int]
}{
	{"ArrayQueue", func() Queue[int] { return NewArrayQueue[int]() }},
	{"LinkedListQueue", func() Queue[int] { return NewLinkedListQueue[int]() }},
	{"PriorityQueue", func() Queue[int] { return NewPriorityQueue[int]() }},
	{"CircularBuffer", func() Queue[int] { return NewCircularBuffer[int](benchSize + 1) }},
	{"ArrayDeque", func() Queue[int] { return NewArrayDeque[int]() }},
	{"LinkedListDeque", func() Queue[int] { return NewLinkedListDeque[int]() }},
}

var benchDeques = []struct {
	name     string
	newDeque func() Deque[int]
}{
	{"CircularBuffer", func() Deque[int] { return NewCircularBuffer[int](benchSize + 1) }},
	{"ArrayDeque", func() Deque[int] { return NewArrayDeque[int]() }},
	{"LinkedListDeque", func() Deque[int] { return NewLinkedListDeque[int]() }},
}

// filled returns a queue from newQueue holding benchSize values, enqueued in
// a scrambled order so a PriorityQueue does real work.
func filled(newQueue func() Queue[int]) Queue[int] {
	q := newQueue()
	for i := range benchSize {
		q.Enqueue(i * 7919 % benchSize)
	}
	return q
}

// BenchmarkFill enqueues benchSize values into an empty queue, then clears it.
func BenchmarkFill(b *testing.B) {
	for _, bq := range benchQueues {
		b.Run(bq.name, func(b *testing.B) {
			b.ReportAllocs()
			q := bq.newQueue()
			for b.Loop() {
				for i := range benchSize {
					q.Enqueue(i * 7919 % benchSize)
				}
				q.Clear()
			}
		})
	}
}

// BenchmarkEnqueueDequeue enqueues then dequeues one value on a queue of
// benchSize values: the steady state of a queue that is fed as fast as it is
// drained.
func BenchmarkEnqueueDequeue(b *testing.B) {
	for _, bq := range benchQueues {
		b.Run(bq.name, func(b *testing.B) {
			b.ReportAllocs()
			q := filled(bq.newQueue)
			i := 0
			for b.Loop() {
				q.Enqueue(i % benchSize)
				q.Dequeue()
				i++
			}
		})
	}
}

func BenchmarkPeek(b *testing.B) {
	for _, bq := range benchQueues {
		b.Run(bq.name, func(b *testing.B) {
			b.ReportAllocs()
			q := filled(bq.newQueue)
			for b.Loop() {
				q.Peek()
			}
		})
	}
}

// BenchmarkAll walks every value of a queue of benchSize values.
func BenchmarkAll(b *testing.B) {
	for _, bq := range benchQueues {
		b.Run(bq.name, func(b *testing.B) {
			b.ReportAllocs()
			q := filled(bq.newQueue)
			for b.Loop() {
				for range q.All() {
				}
			}
		})
	}
}

// BenchmarkPushFrontPopBack pushes at the front and pops at the back of a
// deque of benchSize values, the reverse of the Queue direction.
func BenchmarkPushFrontPopBack(b *testing.B) {
	for _, bd := range benchDeques {
		b.Run(bd.name, func(b *testing.B) {
			b.ReportAllocs()
			d := bd.newDeque()
			for i := range benchSize {
				d.PushBack(i)
			}
			for b.Loop() {
				d.PushFront(1)
				d.PopBack()
			}
		})
	}
}

// BenchmarkPushPopBack pushes then pops at the back of a deque of benchSize
// values: the deque used as a stack.
func BenchmarkPushPopBack(b *testing.B) {
	for _, bd := range benchDeques {
		b.Run(bd.name, func(b *testing.B) {
			b.ReportAllocs()
			d := bd.newDeque()
			for i := range benchSize {
				d.PushBack(i)
			}
			for b.Loop() {
				d.PushBack(1)
				d.PopBack()
			}
		})
	}
}

// BenchmarkBackward walks every value of a deque of benchSize values from
// back to front.
func BenchmarkBackward(b *testing.B) {
	for _, bd := range benchDeques {
		b.Run(bd.name, func(b *testing.B) {
			b.ReportAllocs()
			d := bd.newDeque()
			for i := range benchSize {
				d.PushBack(i)
			}
			for b.Loop() {
				for range d.Backward() {
				}
			}
		})
	}
}

// BenchmarkCircularBufferOverwrite pushes into a full buffer, which
// overwrites the front value every time.
func BenchmarkCircularBufferOverwrite(b *testing.B) {
	b.ReportAllocs()
	buf := NewCircularBuffer[int](benchSize)
	for i := range benchSize {
		buf.PushBack(i)
	}
	i := 0
	for b.Loop() {
		buf.PushBack(i)
		i++
	}
}

// sink keeps read values alive, so the compiler cannot drop a read whose
// result is unused.
var sink int

// BenchmarkVsStdlibArrayQueue runs the same workload on an ArrayQueue
// (impl=ds) and on a plain slice queue (impl=stdlib): append at the back, a
// head index at the front, and the live values copied to the start once the
// head passes the middle. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibArrayQueue(b *testing.B) {
	b.Run("EnqueueDequeue/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		b.ReportAllocs()
		q := NewArrayQueue[int]()
		for i := range benchSize {
			q.Enqueue(i)
		}
		n, i := 0, 0
		for b.Loop() {
			q.Enqueue(i)
			v, _ := q.Dequeue()
			n += v
			i++
		}
		sink = n
	})
	b.Run("EnqueueDequeue/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		var s []int
		for i := range benchSize {
			s = append(s, i)
		}
		head, n, i := 0, 0, 0
		for b.Loop() {
			s = append(s, i)
			n += s[head]
			head++
			if head > len(s)/2 {
				s = s[:copy(s, s[head:])]
				head = 0
			}
			i++
		}
		sink = n
	})
}

// intHeap is a min-heap of ints for container/heap.
type intHeap []int

func (h intHeap) Len() int           { return len(h) }
func (h intHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h intHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *intHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *intHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// BenchmarkVsStdlibPriorityQueue runs the same workload on a PriorityQueue
// (impl=ds) and on container/heap over intHeap (impl=stdlib). Compare them
// with benchstat -col /impl.
func BenchmarkVsStdlibPriorityQueue(b *testing.B) {
	b.Run("EnqueueDequeue/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		b.ReportAllocs()
		q := NewPriorityQueue[int]()
		for i := range benchSize {
			q.Enqueue(i * 7919 % benchSize)
		}
		i := 0
		for b.Loop() {
			q.Enqueue(i % benchSize)
			q.Dequeue()
			i++
		}
	})
	b.Run("EnqueueDequeue/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		var h intHeap
		for i := range benchSize {
			stdheap.Push(&h, i*7919%benchSize)
		}
		i := 0
		for b.Loop() {
			stdheap.Push(&h, i%benchSize)
			stdheap.Pop(&h)
			i++
		}
	})
}

// BenchmarkVsStdlibCircularBuffer runs the same workload on a CircularBuffer
// (impl=ds) and on a buffered channel used as a queue by a single goroutine
// (impl=stdlib). A channel also synchronizes goroutines: this benchmark pays
// for that and does not use it. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibCircularBuffer(b *testing.B) {
	b.Run("EnqueueDequeue/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		b.ReportAllocs()
		q := NewCircularBuffer[int](benchSize + 1)
		for i := range benchSize {
			q.Enqueue(i)
		}
		i := 0
		for b.Loop() {
			q.Enqueue(i)
			q.Dequeue()
			i++
		}
	})
	b.Run("EnqueueDequeue/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		c := make(chan int, benchSize+1)
		for i := range benchSize {
			c <- i
		}
		i := 0
		for b.Loop() {
			c <- i
			<-c
			i++
		}
	})
}

// BenchmarkVsStdlibArrayDeque runs the same workloads on an ArrayDeque
// (impl=ds) and on a container/list used as a deque (impl=stdlib), at a
// steady size of benchSize values. The pushed value, 1, fits in an interface
// without allocating, so container/list pays only for its Element. Compare
// them with benchstat -col /impl.
func BenchmarkVsStdlibArrayDeque(b *testing.B) {
	newDS := func() *ArrayDeque[int] {
		d := NewArrayDeque[int]()
		for i := range benchSize {
			d.PushBack(i)
		}
		return d
	}
	newStdlib := func() *list.List {
		l := list.New()
		for i := range benchSize {
			l.PushBack(i)
		}
		return l
	}
	b.Run("PushBackPopFront/impl=ds", func(b *testing.B) {
		b.ReportAllocs()
		d := newDS()
		for b.Loop() {
			d.PushBack(1)
			d.PopFront()
		}
	})
	b.Run("PushBackPopFront/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		l := newStdlib()
		for b.Loop() {
			l.PushBack(1)
			l.Remove(l.Front())
		}
	})
	b.Run("PushFrontPopBack/impl=ds", func(b *testing.B) {
		b.ReportAllocs()
		d := newDS()
		for b.Loop() {
			d.PushFront(1)
			d.PopBack()
		}
	})
	b.Run("PushFrontPopBack/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		l := newStdlib()
		for b.Loop() {
			l.PushFront(1)
			l.Remove(l.Back())
		}
	})
	b.Run("All/impl=ds", func(b *testing.B) { // walk every value, front to back
		b.ReportAllocs()
		d := newDS()
		n := 0
		for b.Loop() {
			for v := range d.All() {
				n += v
			}
		}
		sink = n
	})
	b.Run("All/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		l := newStdlib()
		n := 0
		for b.Loop() {
			for e := l.Front(); e != nil; e = e.Next() {
				n += e.Value.(int)
			}
		}
		sink = n
	})
}
