package linkedlist

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCircularLinkedList(t *testing.T) {
	testLinkedList(t, func() LinkedList[int] { return new(CircularLinkedList[int]) })
}

func TestCircularLinkedListRotate(t *testing.T) {
	tests := []struct {
		in   []int
		n    int
		want []int
	}{
		{nil, 0, nil},
		{nil, 3, nil},
		{[]int{1}, 5, []int{1}},
		{[]int{1, 2, 3}, 0, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 1, []int{2, 3, 1}},
		{[]int{1, 2, 3}, 2, []int{3, 1, 2}},
		{[]int{1, 2, 3}, 3, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 4, []int{2, 3, 1}},
		{[]int{1, 2, 3}, 302, []int{3, 1, 2}},
		{[]int{1, 2, 3}, math.MaxInt, []int{2, 3, 1}}, // must step n mod Len times, not n
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in, tt.n), func(t *testing.T) {
			l := NewCircularLinkedList[int]()
			for _, v := range tt.in {
				l.PushBack(v)
			}
			l.Rotate(tt.n)
			l.checkInvariants(t)
			checkModel(t, l, tt.want)

			// Both ends must follow the rotation.
			l.PushBack(9)
			l.PushFront(0)
			l.checkInvariants(t)
			checkModel(t, l, slices.Concat([]int{0}, tt.want, []int{9}))
		})
	}
}

func TestCircularLinkedListRotateNegative(t *testing.T) {
	for _, size := range []int{0, 3} {
		t.Run(fmt.Sprint("size ", size), func(t *testing.T) {
			l := NewCircularLinkedList[int]()
			for i := range size {
				l.PushBack(i)
			}
			defer func() {
				const want = "linkedlist: negative rotation"
				if r := recover(); r != want {
					t.Errorf("Rotate(-1) panicked with %v, want %q", r, want)
				}
			}()
			l.Rotate(-1)
		})
	}
}

func TestCircularLinkedListRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var l CircularLinkedList[int]
	var model []int
	for range 5000 {
		model = circularStep(t, &l, model, byte(r.Uint32()), byte(r.Uint32()))
	}
}

// circularStep applies the operation that op selects, with argument arg, to
// both l and model (a slice holding the same values), then checks that they
// still agree. The randomized and fuzz tests share it.
func circularStep(t *testing.T, l *CircularLinkedList[int], model []int, op, arg byte) []int {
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
		l.Rotate(v)
		if len(model) > 0 {
			k := v % len(model)
			model = slices.Concat(model[k:], model[:k])
		}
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

// checkInvariants fails t unless the nodes match the bookkeeping: an empty
// list has no tail, and otherwise walking size steps from tail comes back to
// tail without meeting it earlier.
func (l *CircularLinkedList[T]) checkInvariants(t *testing.T) {
	t.Helper()
	if l.tail == nil {
		if l.size != 0 {
			t.Fatalf("no tail but size is %d", l.size)
		}
		return
	}
	if l.size <= 0 {
		t.Fatalf("has a tail but size is %d", l.size)
	}
	n := l.tail
	for i := range l.size {
		n = n.next
		if n == nil {
			t.Fatalf("node %d has a nil next pointer", i)
		}
		if n == l.tail && i < l.size-1 {
			t.Fatalf("ring closes after %d nodes, size is %d", i+1, l.size)
		}
	}
	if n != l.tail {
		t.Fatalf("ring does not close after size=%d nodes", l.size)
	}
}
