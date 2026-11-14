package linkedlist

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestDoublyLinkedList(t *testing.T) {
	testLinkedList(t, func() LinkedList[int] { return new(DoublyLinkedList[int]) })
}

func TestDoublyLinkedListPopBack(t *testing.T) {
	tests := []struct {
		in     []int
		want   int
		wantOK bool
		rest   []int
	}{
		{nil, 0, false, nil},
		{[]int{1}, 1, true, nil},
		{[]int{1, 2}, 2, true, []int{1}},
		{[]int{1, 2, 3}, 3, true, []int{1, 2}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			l := NewDoublyLinkedList[int]()
			for _, v := range tt.in {
				l.PushBack(v)
			}
			if v, ok := l.PopBack(); v != tt.want || ok != tt.wantOK {
				t.Fatalf("PopBack() = (%d, %t), want (%d, %t)", v, ok, tt.want, tt.wantOK)
			}
			checkDoubly(t, l, tt.rest)

			// Both ends must still work after popping from the back.
			l.PushBack(8)
			l.PushFront(0)
			checkDoubly(t, l, slices.Concat([]int{0}, tt.rest, []int{8}))
		})
	}
}

func TestDoublyLinkedListBackward(t *testing.T) {
	tests := []struct {
		in    []int
		limit int // stop after this many values
		want  []int
	}{
		{nil, 10, nil},
		{[]int{1}, 10, []int{1}},
		{[]int{1, 2, 3, 4, 5}, 10, []int{5, 4, 3, 2, 1}},
		{[]int{1, 2, 3, 4, 5}, 2, []int{5, 4}},
		{[]int{1, 2, 3, 4, 5}, 1, []int{5}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in, tt.limit), func(t *testing.T) {
			l := NewDoublyLinkedList[int]()
			for _, v := range tt.in {
				l.PushBack(v)
			}
			var got []int
			for v := range l.Backward() {
				got = append(got, v)
				if len(got) == tt.limit {
					break
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Backward() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDoublyLinkedListReverse(t *testing.T) {
	tests := []struct{ in, want []int }{
		{nil, nil},
		{[]int{1}, []int{1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			l := NewDoublyLinkedList[int]()
			for _, v := range tt.in {
				l.PushBack(v)
			}
			l.Reverse()
			checkDoubly(t, l, tt.want)

			// Both ends must follow the reversal.
			l.PushBack(9)
			l.PushFront(0)
			checkDoubly(t, l, slices.Concat([]int{0}, tt.want, []int{9}))
		})
	}
}

func TestDoublyLinkedListRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var l DoublyLinkedList[int]
	var model []int
	for range 5000 {
		model = doublyStep(t, &l, model, byte(r.Uint32()), byte(r.Uint32()))
	}
}

// doublyStep applies the operation that op selects, with argument arg, to
// both l and model (a slice holding the same values), then checks that they
// still agree. The randomized and fuzz tests share it.
func doublyStep(t *testing.T, l *DoublyLinkedList[int], model []int, op, arg byte) []int {
	t.Helper()
	v := int(arg)
	switch op % 6 {
	case 0:
		l.PushBack(v)
		model = append(model, v)
	case 1:
		l.PushFront(v)
		model = slices.Insert(model, 0, v)
	case 2:
		got, ok := l.PopFront()
		model = checkPop(t, "PopFront", got, ok, model, false)
	case 3:
		got, ok := l.PopBack()
		model = checkPop(t, "PopBack", got, ok, model, true)
	case 4:
		l.Reverse()
		slices.Reverse(model)
	case 5:
		if arg < 16 { // clear rarely, so the list grows between clears
			l.Clear()
			model = nil
		}
	}
	checkDoubly(t, l, model)
	return model
}

// checkDoubly runs checkInvariants and checkModel, then checks that Backward
// walks model in reverse.
func checkDoubly(t *testing.T, l *DoublyLinkedList[int], model []int) {
	t.Helper()
	l.checkInvariants(t)
	checkModel(t, l, model)
	want := slices.Clone(model)
	slices.Reverse(want)
	if got := slices.Collect(l.Backward()); !slices.Equal(got, want) {
		t.Fatalf("Backward() = %v, want %v", got, want)
	}
}

// checkInvariants fails t unless the nodes match the bookkeeping: exactly
// size nodes are reachable from head, each one's prev points to the node
// before it (nil for head), and the last of them is tail.
func (l *DoublyLinkedList[T]) checkInvariants(t *testing.T) {
	t.Helper()
	count := 0
	var prev *doublyNode[T]
	for n := l.head; n != nil; n = n.next {
		if n.prev != prev {
			t.Fatalf("node %d: prev does not point to the node before it", count)
		}
		count++
		if count > l.size {
			t.Fatalf("more than size=%d nodes reachable from head", l.size)
		}
		prev = n
	}
	if count != l.size {
		t.Fatalf("%d nodes reachable from head, size is %d", count, l.size)
	}
	if prev != l.tail {
		t.Fatalf("tail is not the last node reachable from head")
	}
}
