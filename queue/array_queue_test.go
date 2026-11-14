package queue

import "testing"

func TestArrayQueue(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return NewArrayQueue[int]() }, fifo)
	})
	t.Run("zero value", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return new(ArrayQueue[int]) }, fifo)
	})
}

func TestArrayQueueZeroValue(t *testing.T) {
	var q ArrayQueue[string]
	q.Enqueue("a")
	q.Enqueue("b")
	if v, ok := q.Dequeue(); !ok || v != "a" {
		t.Errorf("Dequeue() = (%q, %t), want (%q, true)", v, ok, "a")
	}
	if got := q.String(); got != "[b]" {
		t.Errorf("String() = %q, want %q", got, "[b]")
	}
}

// TestArrayQueueDropsReferences checks that Dequeue zeroes the slot it leaves
// behind and that Clear releases the backing array, so dequeued values can be
// collected.
func TestArrayQueueDropsReferences(t *testing.T) {
	tests := []struct {
		name               string
		enqueues, dequeues int
	}{
		{"dequeue one of one", 1, 1},
		{"dequeue one of many", 5, 1},
		{"dequeue all", 5, 5},
		{"dequeue more than enqueued", 3, 10},
		{"no dequeues", 4, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q ArrayQueue[*int]
			for i := range tt.enqueues {
				q.Enqueue(&i)
			}
			backing := q.values // still sees the slots Dequeue leaves behind
			for range tt.dequeues {
				q.Dequeue()
			}
			gone := min(tt.dequeues, tt.enqueues)
			for i, p := range backing[:gone] {
				if p != nil {
					t.Errorf("slot %d still holds a dequeued value", i)
				}
			}
			for i, p := range backing[gone:] {
				if p == nil || *p != gone+i {
					t.Errorf("slot %d lost its value", gone+i)
				}
			}
			if got := q.Len(); got != tt.enqueues-gone {
				t.Fatalf("Len() = %d, want %d", got, tt.enqueues-gone)
			}
			q.Clear()
			if q.values != nil {
				t.Errorf("Clear() kept a backing array of capacity %d", cap(q.values))
			}
		})
	}
}

// TestArrayQueueSteadyState checks that a queue whose length stays small
// does not keep a backing array growing with the number of operations:
// append drops the slots Dequeue left behind when it reallocates.
func TestArrayQueueSteadyState(t *testing.T) {
	var q ArrayQueue[int]
	for i := range 10_000 {
		q.Enqueue(i)
		q.Enqueue(i)
		q.Dequeue()
		if q.Len() > 8 {
			q.Dequeue()
		}
	}
	if c := cap(q.values); c > 64 {
		t.Errorf("cap(values) = %d after 10000 steps at length <= 9, want <= 64", c)
	}
}

func TestArrayQueueRandom(t *testing.T) {
	runRandomQueueOps(t, NewArrayQueue[int](), fifo, 3000, nil)
}
