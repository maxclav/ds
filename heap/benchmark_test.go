package heap

import (
	stdheap "container/heap"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

const benchSize = 1 << 10

// benchValues returns benchSize pseudo-random values.
func benchValues() []int {
	rng := rand.New(rand.NewPCG(1, 2))
	values := make([]int, benchSize)
	for i := range values {
		values[i] = rng.IntN(1 << 20)
	}
	return values
}

// benchmarkHeap measures the Heap operations. newHeap builds a min-heap
// holding values.
func benchmarkHeap(b *testing.B, newHeap func(values ...int) Heap[int]) {
	values := benchValues()
	b.Run("Push", func(b *testing.B) {
		b.ReportAllocs()
		h := newHeap()
		i := 0
		for b.Loop() {
			if h.Len() == benchSize {
				h.Clear()
			}
			h.Push(values[i%benchSize])
			i++
		}
	})
	b.Run("PushPop", func(b *testing.B) { // at a steady size of benchSize
		b.ReportAllocs()
		h := newHeap(values...)
		i := 0
		for b.Loop() {
			h.Push(values[i%benchSize])
			h.Pop()
			i++
		}
	})
	b.Run("Peek", func(b *testing.B) {
		b.ReportAllocs()
		h := newHeap(values...)
		for b.Loop() {
			h.Peek()
		}
	})
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newHeap(values...)
		}
	})
	b.Run("HeapSort", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			h := newHeap(values...)
			for h.Len() > 0 {
				h.Pop()
			}
		}
	})
}

// benchmarkHandleHeap measures Merge and DecreaseKey. newHeap returns an
// empty min-heap.
func benchmarkHandleHeap[H handleHeap[H, N], N handle](b *testing.B, newHeap func() H) {
	values := benchValues()
	b.Run("Merge", func(b *testing.B) { // a one-value heap into a growing one
		b.ReportAllocs()
		h, other := newHeap(), newHeap()
		i := 0
		for b.Loop() {
			if h.Len() == benchSize {
				h.Clear()
			}
			other.Push(values[i%benchSize])
			h.Merge(other)
			i++
		}
	})
	b.Run("DecreaseKey", func(b *testing.B) {
		b.ReportAllocs()
		h := newHeap()
		nodes := make([]N, benchSize)
		for i, v := range values {
			nodes[i] = h.PushHandle(v)
		}
		h.Push(math.MinInt) // popping it builds trees out of the nodes
		h.Pop()
		i := 0
		for b.Loop() {
			n := nodes[i%benchSize]
			h.DecreaseKey(n, n.Value()-1)
			i++
		}
	})
}

func BenchmarkBinaryHeap(b *testing.B) {
	benchmarkHeap(b, func(values ...int) Heap[int] { return NewBinaryHeap(values...) })
	b.Run("All", func(b *testing.B) {
		b.ReportAllocs()
		h := NewBinaryHeap(benchValues()...)
		for b.Loop() {
			for range h.All() {
			}
		}
	})
}

func BenchmarkDaryHeap(b *testing.B) {
	for _, d := range []int{3, 4, 8} {
		b.Run(fmt.Sprintf("d=%d", d), func(b *testing.B) {
			benchmarkHeap(b, func(values ...int) Heap[int] { return NewDaryHeap(d, values...) })
		})
	}
}

func BenchmarkBinomialHeap(b *testing.B) {
	benchmarkHeap(b, func(values ...int) Heap[int] { return NewBinomialHeap(values...) })
	b.Run("Merge", func(b *testing.B) { // a one-value heap into a growing one
		b.ReportAllocs()
		values := benchValues()
		h, other := NewBinomialHeap[int](), NewBinomialHeap[int]()
		i := 0
		for b.Loop() {
			if h.Len() == benchSize {
				h.Clear()
			}
			other.Push(values[i%benchSize])
			h.Merge(other)
			i++
		}
	})
}

func BenchmarkFibonacciHeap(b *testing.B) {
	benchmarkHeap(b, func(values ...int) Heap[int] { return NewFibonacciHeap(values...) })
	benchmarkHandleHeap(b, func() *FibonacciHeap[int] { return NewFibonacciHeap[int]() })
}

func BenchmarkPairingHeap(b *testing.B) {
	benchmarkHeap(b, func(values ...int) Heap[int] { return NewPairingHeap(values...) })
	benchmarkHandleHeap(b, func() *PairingHeap[int] { return NewPairingHeap[int]() })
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

// BenchmarkVsStdlibBinaryHeap runs the same workloads on a BinaryHeap
// (impl=ds) and on container/heap over intHeap (impl=stdlib), with the
// benchSize values of benchValues. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibBinaryHeap(b *testing.B) {
	values := benchValues()
	b.Run("Push/impl=ds", func(b *testing.B) {
		b.ReportAllocs()
		h := NewBinaryHeap[int]()
		i := 0
		for b.Loop() {
			if h.Len() == benchSize {
				h.Clear()
			}
			h.Push(values[i%benchSize])
			i++
		}
	})
	b.Run("Push/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		var h intHeap
		i := 0
		for b.Loop() {
			if h.Len() == benchSize {
				h = nil // release the slice, like Clear
			}
			stdheap.Push(&h, values[i%benchSize])
			i++
		}
	})
	b.Run("Pop/impl=ds", func(b *testing.B) { // refilled by heapifying values
		b.ReportAllocs()
		h := NewBinaryHeap[int]()
		for b.Loop() {
			if h.Len() == 0 {
				h = NewBinaryHeap(values...)
			}
			h.Pop()
		}
	})
	b.Run("Pop/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		var h intHeap
		for b.Loop() {
			if h.Len() == 0 {
				h = slices.Clone(values)
				stdheap.Init(&h)
			}
			stdheap.Pop(&h)
		}
	})
	b.Run("PushThenPop/impl=ds", func(b *testing.B) { // push benchSize values, pop them all
		b.ReportAllocs()
		for b.Loop() {
			h := NewBinaryHeap[int]()
			for _, v := range values {
				h.Push(v)
			}
			for h.Len() > 0 {
				h.Pop()
			}
		}
	})
	b.Run("PushThenPop/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var h intHeap
			for _, v := range values {
				stdheap.Push(&h, v)
			}
			for h.Len() > 0 {
				stdheap.Pop(&h)
			}
		}
	})
}
