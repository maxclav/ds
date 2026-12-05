package queue

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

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

// TestArrayQueueDropsReferences checks that no slot outside the queue keeps
// a dequeued value, including the slots a compaction copies away from, and
// that Clear releases the backing array, so dequeued values can be collected.
func TestArrayQueueDropsReferences(t *testing.T) {
	tests := []struct {
		name               string
		enqueues, dequeues int
	}{
		{"dequeue one of one", 1, 1},
		{"dequeue one of many", 5, 1},
		{"dequeue enough to compact", 5, 3},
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
			for range tt.dequeues {
				q.Dequeue()
			}
			if err := q.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			gone := min(tt.dequeues, tt.enqueues)
			if got := q.Len(); got != tt.enqueues-gone {
				t.Fatalf("Len() = %d, want %d", got, tt.enqueues-gone)
			}
			want := gone
			for p := range q.All() {
				if p == nil || *p != want {
					t.Errorf("value %d lost after %d dequeues", want, gone)
				}
				want++
			}
			q.Clear()
			if q.values != nil || q.head != 0 {
				t.Errorf("Clear() kept a backing array of capacity %d and head %d", cap(q.values), q.head)
			}
		})
	}
}

// TestArrayQueueSteadyState checks that a queue whose length stays small
// does not keep a backing array growing with the number of operations:
// Dequeue moves the values back to the front of the array before the empty
// slots there pile up.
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

// TestArrayQueueReusesItsArray checks that a queue fed as fast as it is
// drained reuses its backing array: once the array has reached its steady
// size, Enqueue and Dequeue neither allocate nor grow it, however many
// cycles run.
func TestArrayQueueReusesItsArray(t *testing.T) {
	var q ArrayQueue[int]
	for i := range 1000 {
		q.Enqueue(i)
	}
	cycles := func() {
		for i := range 10_000 {
			q.Enqueue(i)
			q.Dequeue()
		}
	}
	cycles() // the array reaches its steady size
	before := cap(q.values)
	if n := testing.AllocsPerRun(10, cycles); n != 0 {
		t.Errorf("10000 Enqueue and Dequeue cycles allocate %v times, want 0", n)
	}
	if got := cap(q.values); got != before {
		t.Errorf("cap(values) = %d after 110000 more cycles, want %d", got, before)
	}
}

// TestArrayQueueEnqueueWhileWalking checks that All yields at most the
// values the queue held when the walk started, so enqueuing in the loop body
// ends.
func TestArrayQueueEnqueueWhileWalking(t *testing.T) {
	var q ArrayQueue[int]
	start := []int{1, 2, 3, 4}
	Enqueue(&q, start...)
	n := 0
	for v := range q.All() {
		q.Enqueue(v)
		if n++; n > len(start) {
			t.Fatal("All() kept walking into values enqueued during the walk")
		}
	}
	checkQueue(t, &q, slices.Concat(start, start))
}

func TestArrayQueueRandom(t *testing.T) {
	q := NewArrayQueue[int]()
	runRandomQueueOps(t, q, fifo, 3000, func([]int) {
		if err := q.checkInvariants(); err != nil {
			t.Fatal(err)
		}
	})
}

// checkInvariants reports an error unless head fits in values, the empty
// slots before head are less than half of values (none when values is
// empty), and every slot outside the queue, before head or from len(values)
// up to cap(values), holds the zero value.
func (q *ArrayQueue[T]) checkInvariants() error {
	if q.head < 0 || q.head > len(q.values) {
		return fmt.Errorf("head = %d, out of %d values", q.head, len(q.values))
	}
	if q.head > 0 && 2*q.head >= len(q.values) {
		return fmt.Errorf("%d empty slots before head in %d values, want less than half", q.head, len(q.values))
	}
	all := q.values[:cap(q.values)]
	for i := range all {
		if i >= q.head && i < len(q.values) {
			continue // a slot of the queue
		}
		if !reflect.ValueOf(&all[i]).Elem().IsZero() {
			return fmt.Errorf("slot %d, outside the queue, still holds %v", i, all[i])
		}
	}
	return nil
}
