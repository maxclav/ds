package stack

import "testing"

// benchSize is the number of values the benchmarks keep in a stack.
const benchSize = 1024

var benchStacks = []struct {
	name     string
	newStack func() Stack[int]
}{
	{"ArrayStack", func() Stack[int] { return NewArrayStack[int]() }},
	{"LinkedListStack", func() Stack[int] { return NewLinkedListStack[int]() }},
	{"MinStack", func() Stack[int] { return NewMinStack[int]() }},
	{"MaxStack", func() Stack[int] { return NewMaxStack[int]() }},
}

// filled returns a stack from newStack holding benchSize values.
func filled(newStack func() Stack[int]) Stack[int] {
	s := newStack()
	for i := range benchSize {
		s.Push(i)
	}
	return s
}

// BenchmarkFill pushes benchSize values onto an empty stack, then clears it.
func BenchmarkFill(b *testing.B) {
	for _, bs := range benchStacks {
		b.Run(bs.name, func(b *testing.B) {
			b.ReportAllocs()
			s := bs.newStack()
			for b.Loop() {
				for i := range benchSize {
					s.Push(i)
				}
				s.Clear()
			}
		})
	}
}

// BenchmarkPushPop pushes then pops one value on a stack of benchSize values.
func BenchmarkPushPop(b *testing.B) {
	for _, bs := range benchStacks {
		b.Run(bs.name, func(b *testing.B) {
			b.ReportAllocs()
			s := filled(bs.newStack)
			for b.Loop() {
				s.Push(1)
				s.Pop()
			}
		})
	}
}

func BenchmarkPeek(b *testing.B) {
	for _, bs := range benchStacks {
		b.Run(bs.name, func(b *testing.B) {
			b.ReportAllocs()
			s := filled(bs.newStack)
			for b.Loop() {
				s.Peek()
			}
		})
	}
}

// BenchmarkAll walks every value of a stack of benchSize values.
func BenchmarkAll(b *testing.B) {
	for _, bs := range benchStacks {
		b.Run(bs.name, func(b *testing.B) {
			b.ReportAllocs()
			s := filled(bs.newStack)
			for b.Loop() {
				for range s.All() {
				}
			}
		})
	}
}

func BenchmarkMinStack_Min(b *testing.B) {
	b.ReportAllocs()
	s := NewMinStack[int]()
	for i := range benchSize {
		s.Push(benchSize - i)
	}
	for b.Loop() {
		s.Min()
	}
}

func BenchmarkMaxStack_Max(b *testing.B) {
	b.ReportAllocs()
	s := NewMaxStack[int]()
	for i := range benchSize {
		s.Push(i)
	}
	for b.Loop() {
		s.Max()
	}
}

// sink keeps popped values alive, so the compiler cannot drop a read whose
// result is unused.
var sink int

// BenchmarkVsStdlibArrayStack runs the same workloads on an ArrayStack
// (impl=ds) and on a plain slice (impl=stdlib) that pushes with append and
// pops with s = s[:len(s)-1]. Compare them with benchstat -col /impl.
func BenchmarkVsStdlibArrayStack(b *testing.B) {
	b.Run("Fill/impl=ds", func(b *testing.B) { // push benchSize values onto an empty stack
		b.ReportAllocs()
		for b.Loop() {
			s := NewArrayStack[int]()
			for i := range benchSize {
				s.Push(i)
			}
			sink = s.Len()
		}
	})
	b.Run("Fill/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var s []int
			for i := range benchSize {
				s = append(s, i)
			}
			sink = len(s)
		}
	})
	b.Run("PushPop/impl=ds", func(b *testing.B) { // at a steady size of benchSize
		b.ReportAllocs()
		s := filled(func() Stack[int] { return NewArrayStack[int]() }).(*ArrayStack[int])
		n := 0
		for b.Loop() {
			s.Push(1)
			v, _ := s.Pop()
			n += v
		}
		sink = n
	})
	b.Run("PushPop/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		var s []int
		for i := range benchSize {
			s = append(s, i)
		}
		n := 0
		for b.Loop() {
			s = append(s, 1)
			n += s[len(s)-1]
			s = s[:len(s)-1]
		}
		sink = n
	})
}
