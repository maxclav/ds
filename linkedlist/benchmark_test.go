package linkedlist

import (
	"container/list"
	"container/ring"
	"testing"
)

const benchSize = 1000

// fill pushes 0, 1, ..., n-1 at the back of l and returns l.
func fill[L LinkedList[int]](l L, n int) L {
	for i := range n {
		l.PushBack(i)
	}
	return l
}

// benchLinkedList benchmarks the LinkedList operations on lists from newList.
func benchLinkedList(b *testing.B, newList func() LinkedList[int]) {
	b.Run("PushBack", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			fill(newList(), benchSize)
		}
	})
	b.Run("PushFront", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			l := newList()
			for i := range benchSize {
				l.PushFront(i)
			}
		}
	})
	b.Run("PushBackPopFront", func(b *testing.B) {
		l := fill(newList(), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			l.PushBack(1)
			l.PopFront()
		}
	})
	b.Run("All", func(b *testing.B) {
		l := fill(newList(), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			for range l.All() {
			}
		}
	})
}

func BenchmarkSinglyLinkedList(b *testing.B) {
	benchLinkedList(b, func() LinkedList[int] { return NewSinglyLinkedList[int]() })
	b.Run("Reverse", func(b *testing.B) {
		l := fill(NewSinglyLinkedList[int](), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			l.Reverse()
		}
	})
}

func BenchmarkDoublyLinkedList(b *testing.B) {
	benchLinkedList(b, func() LinkedList[int] { return NewDoublyLinkedList[int]() })
	b.Run("PushFrontPopBack", func(b *testing.B) {
		l := fill(NewDoublyLinkedList[int](), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			l.PushFront(1)
			l.PopBack()
		}
	})
	b.Run("Backward", func(b *testing.B) {
		l := fill(NewDoublyLinkedList[int](), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			for range l.Backward() {
			}
		}
	})
	b.Run("Reverse", func(b *testing.B) {
		l := fill(NewDoublyLinkedList[int](), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			l.Reverse()
		}
	})
}

func BenchmarkCircularLinkedList(b *testing.B) {
	benchLinkedList(b, func() LinkedList[int] { return NewCircularLinkedList[int]() })
	b.Run("Rotate", func(b *testing.B) {
		l := fill(NewCircularLinkedList[int](), benchSize)
		b.ReportAllocs()
		for b.Loop() {
			l.Rotate(benchSize / 2)
		}
	})
}

// sink keeps read values alive, so the compiler cannot drop a read whose
// result is unused.
var sink int

// BenchmarkVsStdlibDoublyLinkedList runs the same workloads on a
// DoublyLinkedList (impl=ds) and on a container/list (impl=stdlib), which
// stores each value as an any. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibDoublyLinkedList(b *testing.B) {
	newDS := func() *DoublyLinkedList[int] {
		l := NewDoublyLinkedList[int]()
		for i := range benchSize {
			l.PushBack(i)
		}
		return l
	}
	newStdlib := func() *list.List {
		l := list.New()
		for i := range benchSize {
			l.PushBack(i)
		}
		return l
	}
	b.Run("PushBack/impl=ds", func(b *testing.B) { // build a list of benchSize values
		b.ReportAllocs()
		for b.Loop() {
			newDS()
		}
	})
	b.Run("PushBack/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newStdlib()
		}
	})
	b.Run("PushBackPopFront/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		l := newDS()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			l.PushBack(1)
			v, _ := l.PopFront()
			n += v
		}
		sink = n
	})
	b.Run("PushBackPopFront/impl=stdlib", func(b *testing.B) {
		l := newStdlib()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			l.PushBack(1)
			n += l.Remove(l.Front()).(int)
		}
		sink = n
	})
	b.Run("All/impl=ds", func(b *testing.B) { // walk every value, front to back
		l := newDS()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			for v := range l.All() {
				n += v
			}
		}
		sink = n
	})
	b.Run("All/impl=stdlib", func(b *testing.B) {
		l := newStdlib()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			for e := l.Front(); e != nil; e = e.Next() {
				n += e.Value.(int)
			}
		}
		sink = n
	})
}

// ringPushBack adds v at the back of the ring whose head is r, that is just
// before r, and returns the head.
func ringPushBack(r *ring.Ring, v int) *ring.Ring {
	e := &ring.Ring{Value: v} // the zero Ring is a ring of one
	if r == nil {
		return e
	}
	r.Prev().Link(e)
	return r
}

// BenchmarkVsStdlibCircularLinkedList runs the operations that a
// CircularLinkedList (impl=ds) and a container/ring (impl=stdlib) both
// support. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibCircularLinkedList(b *testing.B) {
	newDS := func() *CircularLinkedList[int] {
		l := NewCircularLinkedList[int]()
		for i := range benchSize {
			l.PushBack(i)
		}
		return l
	}
	newStdlib := func() *ring.Ring {
		var r *ring.Ring
		for i := range benchSize {
			r = ringPushBack(r, i)
		}
		return r
	}
	b.Run("PushBack/impl=ds", func(b *testing.B) { // build a ring of benchSize values
		b.ReportAllocs()
		for b.Loop() {
			newDS()
		}
	})
	b.Run("PushBack/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newStdlib()
		}
	})
	b.Run("PushBackPopFront/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		l := newDS()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			l.PushBack(1)
			v, _ := l.PopFront()
			n += v
		}
		sink = n
	})
	b.Run("PushBackPopFront/impl=stdlib", func(b *testing.B) {
		r := newStdlib()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			r = ringPushBack(r, 1)
			next := r.Next()
			n += r.Prev().Unlink(1).Value.(int) // unlinks the head, r
			r = next
		}
		sink = n
	})
	b.Run("All/impl=ds", func(b *testing.B) { // walk every value once
		l := newDS()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			for v := range l.All() {
				n += v
			}
		}
		sink = n
	})
	b.Run("All/impl=stdlib", func(b *testing.B) {
		r := newStdlib()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			r.Do(func(v any) { n += v.(int) })
		}
		sink = n
	})
	b.Run("Rotate/impl=ds", func(b *testing.B) { // move the head benchSize/2 steps
		l := newDS()
		b.ReportAllocs()
		for b.Loop() {
			l.Rotate(benchSize / 2)
		}
	})
	b.Run("Rotate/impl=stdlib", func(b *testing.B) {
		r := newStdlib()
		b.ReportAllocs()
		for b.Loop() {
			r = r.Move(benchSize / 2)
		}
		sink = r.Value.(int)
	})
}
