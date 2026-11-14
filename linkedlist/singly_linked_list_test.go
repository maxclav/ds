package linkedlist

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSinglyLinkedList(t *testing.T) {
	testLinkedList(t, func() LinkedList[int] { return new(SinglyLinkedList[int]) })
}

func TestSinglyLinkedListReverse(t *testing.T) {
	tests := []struct{ in, want []int }{
		{nil, nil},
		{[]int{1}, []int{1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			l := NewSinglyLinkedList[int]()
			for _, v := range tt.in {
				l.PushBack(v)
			}
			l.Reverse()
			l.checkInvariants(t)
			checkModel(t, l, tt.want)

			// The tail must follow the reversal: PushBack goes after the
			// new last value, and reversing again restores the order.
			l.PushBack(9)
			l.checkInvariants(t)
			checkModel(t, l, append(slices.Clone(tt.want), 9))
			l.Reverse()
			l.checkInvariants(t)
			checkModel(t, l, append([]int{9}, tt.in...))
		})
	}
}

func TestSinglyLinkedListRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var l SinglyLinkedList[int]
	var model []int
	for range 5000 {
		model = singlyStep(t, &l, model, byte(r.Uint32()), byte(r.Uint32()))
	}
}

// singlyStep applies the operation that op selects, with argument arg, to
// both l and model (a slice holding the same values), then checks that they
// still agree. The randomized and fuzz tests share it.
func singlyStep(t *testing.T, l *SinglyLinkedList[int], model []int, op, arg byte) []int {
	t.Helper()
	v := int(arg)
	switch op % 5 {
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
		l.Reverse()
		slices.Reverse(model)
	case 4:
		if arg < 16 { // clear rarely, so the list grows between clears
			l.Clear()
			model = nil
		}
	}
	l.checkInvariants(t)
	checkModel(t, l, model)
	return model
}

// checkInvariants fails t unless the nodes match the bookkeeping: exactly
// size nodes are reachable from head, and the last of them is tail.
func (l *SinglyLinkedList[T]) checkInvariants(t *testing.T) {
	t.Helper()
	count := 0
	var last *node[T]
	for n := l.head; n != nil; n = n.next {
		count++
		if count > l.size {
			t.Fatalf("more than size=%d nodes reachable from head", l.size)
		}
		last = n
	}
	if count != l.size {
		t.Fatalf("%d nodes reachable from head, size is %d", count, l.size)
	}
	if last != l.tail {
		t.Fatalf("tail is not the last node reachable from head")
	}
}
