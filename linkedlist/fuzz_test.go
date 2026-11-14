package linkedlist

import "testing"

// Each fuzz target reads its input as (op, arg) byte pairs, applies them to a
// list and to a slice model with the same step function as the randomized
// test, and fails on the first disagreement.

func FuzzSinglyLinkedList(f *testing.F) {
	// ops: 0 PushBack, 1 PushFront, 2 PopFront, 3 Reverse, 4 Clear (arg < 16)
	f.Add([]byte{})
	f.Add([]byte{0, 1, 0, 2, 1, 3, 3, 0, 2, 0, 2, 0, 2, 0, 2, 0, 0, 5})
	f.Add([]byte{1, 1, 3, 0, 0, 2, 4, 0, 0, 3, 3, 0, 2, 0, 1, 4})
	f.Fuzz(func(t *testing.T, ops []byte) {
		var l SinglyLinkedList[int]
		var model []int
		for i := 0; i+1 < len(ops); i += 2 {
			model = singlyStep(t, &l, model, ops[i], ops[i+1])
		}
	})
}

func FuzzDoublyLinkedList(f *testing.F) {
	// ops: 0 PushBack, 1 PushFront, 2 PopFront, 3 PopBack, 4 Reverse,
	// 5 Clear (arg < 16)
	f.Add([]byte{})
	f.Add([]byte{0, 1, 0, 2, 1, 3, 4, 0, 3, 0, 2, 0, 3, 0, 3, 0, 0, 5})
	f.Add([]byte{1, 1, 4, 0, 0, 2, 5, 0, 0, 3, 3, 0, 2, 0, 1, 4})
	f.Fuzz(func(t *testing.T, ops []byte) {
		var l DoublyLinkedList[int]
		var model []int
		for i := 0; i+1 < len(ops); i += 2 {
			model = doublyStep(t, &l, model, ops[i], ops[i+1])
		}
	})
}

func FuzzCircularLinkedList(f *testing.F) {
	// ops: 0 PushBack, 1 PushFront, 2 PopFront, 3 Rotate(arg),
	// 4 Clear (arg < 16)
	f.Add([]byte{})
	f.Add([]byte{0, 1, 0, 2, 1, 3, 3, 1, 3, 5, 2, 0, 2, 0, 2, 0, 2, 0, 0, 5})
	f.Add([]byte{1, 1, 3, 9, 0, 2, 4, 0, 0, 3, 3, 255, 2, 0, 1, 4})
	f.Fuzz(func(t *testing.T, ops []byte) {
		var l CircularLinkedList[int]
		var model []int
		for i := 0; i+1 < len(ops); i += 2 {
			model = circularStep(t, &l, model, ops[i], ops[i+1])
		}
	})
}
