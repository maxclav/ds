package queue

import "testing"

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
