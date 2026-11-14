package queue

import (
	"cmp"
	"slices"
	"testing"
)

func TestPriorityQueue(t *testing.T) {
	t.Run("smallest first", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return NewPriorityQueue[int]() }, smallestFirst)
	})
	t.Run("largest first", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return NewPriorityQueueFunc(reverse) }, largestFirst)
	})
}

func TestNewPriorityQueue(t *testing.T) {
	tests := []struct {
		name         string
		values, want []int
	}{
		{"no values", nil, nil},
		{"one value", []int{4}, []int{4}},
		{"sorted", []int{1, 2, 3}, []int{1, 2, 3}},
		{"reversed", []int{3, 2, 1}, []int{1, 2, 3}},
		{"shuffled", []int{5, 1, 4, 2, 3}, []int{1, 2, 3, 4, 5}},
		{"duplicates", []int{2, 1, 2, 1}, []int{1, 1, 2, 2}},
		{"negative values", []int{0, -3, 7, -1}, []int{-3, -1, 0, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := slices.Clone(tt.values)
			pq := NewPriorityQueue(values...)
			for i := range values {
				values[i] = 100 // the queue must not share the caller's slice
			}
			checkQueue(t, pq, tt.want)
			var got []int
			for range tt.want {
				v, _ := pq.Dequeue()
				got = append(got, v)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Dequeue order = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewPriorityQueueFunc(t *testing.T) {
	type task struct {
		name     string
		priority int
	}
	byPriority := func(a, b task) int { return cmp.Compare(a.priority, b.priority) }
	tests := []struct {
		name    string
		compare func(a, b task) int
		want    []string
	}{
		{"lowest priority first", byPriority, []string{"write", "test", "ship"}},
		{"highest priority first", func(a, b task) int { return byPriority(b, a) }, []string{"ship", "test", "write"}},
		{"by name", func(a, b task) int { return cmp.Compare(a.name, b.name) }, []string{"ship", "test", "write"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pq := NewPriorityQueueFunc(tt.compare, task{"test", 2}, task{"ship", 3})
			pq.Enqueue(task{"write", 1})
			var got []string
			for v := range pq.All() {
				got = append(got, v.name)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("All() = %v, want %v", got, tt.want)
			}
			got = got[:0]
			for v := range Drain[task](pq) {
				got = append(got, v.name)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Dequeue order = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPriorityQueuePanics(t *testing.T) {
	t.Run("nil compare", func(t *testing.T) {
		mustPanic(t, func() { NewPriorityQueueFunc[int](nil) })
		mustPanic(t, func() { NewPriorityQueueFunc(nil, 2, 1) })
	})
	t.Run("zero value", func(t *testing.T) {
		var pq PriorityQueue[int]
		mustPanic(t, func() { pq.Enqueue(1) })
	})
}

// TestPriorityQueueAllLeavesQueueUnchanged checks that All works on a copy:
// walking it, fully or not, never removes a value.
func TestPriorityQueueAllLeavesQueueUnchanged(t *testing.T) {
	pq := NewPriorityQueue(5, 3, 8, 1)
	for range pq.All() {
		break
	}
	_ = slices.Collect(pq.All())
	checkQueue(t, pq, []int{1, 3, 5, 8})
	pq.Enqueue(0)
	checkQueue(t, pq, []int{0, 1, 3, 5, 8})
}

func TestPriorityQueueRandom(t *testing.T) {
	t.Run("smallest first", func(t *testing.T) {
		runRandomQueueOps(t, NewPriorityQueue[int](), smallestFirst, 3000, nil)
	})
	t.Run("largest first", func(t *testing.T) {
		runRandomQueueOps(t, NewPriorityQueueFunc(reverse), largestFirst, 3000, nil)
	})
}
