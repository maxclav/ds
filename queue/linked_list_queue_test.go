package queue

import "testing"

func TestLinkedListQueue(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return NewLinkedListQueue[int]() }, fifo)
	})
	t.Run("zero value", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return new(LinkedListQueue[int]) }, fifo)
	})
}

func TestLinkedListQueueZeroValue(t *testing.T) {
	var q LinkedListQueue[string]
	q.Enqueue("a")
	q.Enqueue("b")
	if v, ok := q.Dequeue(); !ok || v != "a" {
		t.Errorf("Dequeue() = (%q, %t), want (%q, true)", v, ok, "a")
	}
	if got := q.String(); got != "[b]" {
		t.Errorf("String() = %q, want %q", got, "[b]")
	}
}

// TestLinkedListQueueRefill checks the list's head and tail pointers when the
// queue empties and fills again: the edge cases of a singly linked queue.
func TestLinkedListQueueRefill(t *testing.T) {
	tests := []struct {
		name  string
		calls []call
	}{
		{"one in one out, repeated", []call{{opEnqueue, 1}, {opDequeue, 0}, {opEnqueue, 2}, {opDequeue, 0}, {opEnqueue, 3}}},
		{"empty by dequeue then enqueue two", []call{{opEnqueue, 1}, {opDequeue, 0}, {opEnqueue, 2}, {opEnqueue, 3}}},
		{"empty by clear then enqueue two", []call{{opEnqueue, 1}, {opClear, 0}, {opEnqueue, 2}, {opEnqueue, 3}}},
		{"dequeue down to one then enqueue", []call{{opEnqueue, 1}, {opEnqueue, 2}, {opDequeue, 0}, {opEnqueue, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q LinkedListQueue[int]
			var model []int
			for _, c := range tt.calls {
				model = stepQueue(t, &q, model, fifo, c)
			}
		})
	}
}

func TestLinkedListQueueRandom(t *testing.T) {
	runRandomQueueOps(t, NewLinkedListQueue[int](), fifo, 3000, nil)
}
