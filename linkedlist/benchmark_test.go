package linkedlist

import "testing"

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
