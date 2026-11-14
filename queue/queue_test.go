package queue

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// order is the order in which a Queue gives its values back.
type order int

const (
	fifo          order = iota // first in, first out: every Queue but PriorityQueue
	smallestFirst              // a PriorityQueue built by NewPriorityQueue
	largestFirst               // a PriorityQueue built by NewPriorityQueueFunc(reverse)
)

// reverse orders ints from largest to smallest, which turns a PriorityQueue
// into a max-priority queue.
func reverse(a, b int) int { return cmp.Compare(b, a) }

// enqueue adds v to model, which lists the values in the order Dequeue must
// return them under o, and returns the updated model.
func (o order) enqueue(model []int, v int) []int {
	switch o {
	case smallestFirst:
		i, _ := slices.BinarySearch(model, v)
		return slices.Insert(model, i, v)
	case largestFirst:
		i, _ := slices.BinarySearchFunc(model, v, reverse)
		return slices.Insert(model, i, v)
	default:
		return append(model, v)
	}
}

// op is one operation in a test sequence. The first four apply to any Queue,
// the others to a Deque only.
type op int

const (
	opEnqueue op = iota
	opDequeue
	opPeek
	opClear
	opPushFront
	opPushBack
	opPopFront
	opPopBack
	opFront
	opBack
)

// String returns the name of the method o calls, for failure messages.
func (o op) String() string {
	return [...]string{"Enqueue", "Dequeue", "Peek", "Clear", "PushFront", "PushBack", "PopFront", "PopBack", "Front", "Back"}[o]
}

// call is an operation and, for the ones that add a value, that value.
type call struct {
	op op
	v  int
}

// front returns the first value of model, or (0, false) when it is empty.
func front(model []int) (int, bool) {
	if len(model) == 0 {
		return 0, false
	}
	return model[0], true
}

// back returns the last value of model, or (0, false) when it is empty.
func back(model []int) (int, bool) {
	if len(model) == 0 {
		return 0, false
	}
	return model[len(model)-1], true
}

// checkResult fails t unless method o returned (want, wantOK).
func checkResult(t *testing.T, o op, v int, ok bool, want int, wantOK bool) {
	t.Helper()
	if v != want || ok != wantOK {
		t.Fatalf("%v() = (%d, %t), want (%d, %t)", o, v, ok, want, wantOK)
	}
}

// checkQueue fails t unless q holds exactly the values of model, listed in
// the order Dequeue must return them, as seen through Len, Peek, All and
// String.
func checkQueue(t *testing.T, q Queue[int], model []int) {
	t.Helper()
	if got := q.Len(); got != len(model) {
		t.Fatalf("Len() = %d, want %d", got, len(model))
	}
	if got := slices.Collect(q.All()); !slices.Equal(got, model) {
		t.Fatalf("All() = %v, want %v", got, model)
	}
	if got, want := firstN(q.All(), len(model)/2), model[:len(model)/2]; !slices.Equal(got, want) {
		t.Fatalf("All() with break after %d = %v, want %v", len(want), got, want)
	}
	want, wantOK := front(model)
	v, ok := q.Peek()
	checkResult(t, opPeek, v, ok, want, wantOK)
	if got, want := q.String(), fmt.Sprint(model); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// firstN returns the first n values of seq, breaking out of the loop
// instead of draining it.
func firstN(seq iter.Seq[int], n int) []int {
	got := []int{}
	for v := range seq {
		if len(got) == n {
			break
		}
		got = append(got, v)
	}
	return got
}

// stepQueue applies c to q and to model, which lists the values in the order
// Dequeue must return them under o, fails t if q answers differently from
// the model, and returns the updated model.
func stepQueue(t *testing.T, q Queue[int], model []int, o order, c call) []int {
	t.Helper()
	want, wantOK := front(model)
	switch c.op {
	case opEnqueue:
		q.Enqueue(c.v)
		model = o.enqueue(model, c.v)
	case opDequeue:
		v, ok := q.Dequeue()
		checkResult(t, c.op, v, ok, want, wantOK)
		if wantOK {
			model = model[1:]
		}
	case opPeek:
		v, ok := q.Peek()
		checkResult(t, c.op, v, ok, want, wantOK)
	case opClear:
		q.Clear()
		model = nil
	default:
		t.Fatalf("%v is not a Queue operation", c.op)
	}
	checkQueue(t, q, model)
	return model
}

// runRandomQueueOps applies steps seeded random operations to q, which must
// be empty, comparing every result against a slice model ordered by o. When
// check is not nil it runs after every step with the current model, so an
// implementation test can verify its own invariants.
func runRandomQueueOps(t *testing.T, q Queue[int], o order, steps int, check func(model []int)) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	var model []int
	for range steps {
		c := call{v: rng.IntN(40) - 20}
		switch r := rng.IntN(100); {
		case r < 55:
			c.op = opEnqueue
		case r < 90:
			c.op = opDequeue
		case r < 99:
			c.op = opPeek
		default:
			c.op = opClear
		}
		model = stepQueue(t, q, model, o, c)
		if check != nil {
			check(model)
		}
	}
}

// testQueue checks the whole Queue contract. newQueue must return an empty
// queue that gives its values back in order o and holds at least 16 values
// without dropping any. Every implementation test calls it.
func testQueue(t *testing.T, newQueue func() Queue[int], o order) {
	t.Run("empty", func(t *testing.T) {
		q := newQueue()
		checkQueue(t, q, nil)
		v, ok := q.Dequeue()
		checkResult(t, opDequeue, v, ok, 0, false)
		for v := range q.All() {
			t.Fatalf("All() yielded %d on an empty queue", v)
		}
		checkQueue(t, q, nil)
	})

	e := func(v int) call { return call{opEnqueue, v} }
	d, p, c := call{op: opDequeue}, call{op: opPeek}, call{op: opClear}
	var wrap []call // fills 16 values, then frees the front half and refills it
	for i := range 16 {
		wrap = append(wrap, e(i))
	}
	for i := range 8 {
		wrap = append(wrap, d, e(16+i))
	}
	tests := []struct {
		name  string
		calls []call
	}{
		{"single value", []call{e(7)}},
		{"several values", []call{e(1), e(2), e(3)}},
		{"values out of order", []call{e(3), e(1), e(2)}},
		{"dequeue removes the front", []call{e(1), e(2), e(3), d}},
		{"peek does not remove", []call{e(1), e(2), p, p}},
		{"dequeue on empty is a no-op", []call{d, p, e(1)}},
		{"enqueue after dequeuing the last value", []call{e(1), d, e(2), e(3)}},
		{"interleaved", []call{e(5), e(1), d, e(4), e(2), d, e(3), d}},
		{"duplicates", []call{e(5), e(5), e(5), d}},
		{"zero and negative values", []call{e(0), e(-1), e(-2)}},
		{"clear in the middle", []call{e(1), e(2), c, e(3)}},
		{"drain past empty then refill", []call{e(1), e(2), d, d, d, e(3), e(4)}},
		{"wrap around", wrap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := newQueue()
			var model []int
			for _, step := range tt.calls {
				model = stepQueue(t, q, model, o, step)
			}
		})
	}

	t.Run("dequeue order", func(t *testing.T) {
		want := map[order][]int{
			fifo:          {3, 1, 4, 1, 5, 9, 2, 6},
			smallestFirst: {1, 1, 2, 3, 4, 5, 6, 9},
			largestFirst:  {9, 6, 5, 4, 3, 2, 1, 1},
		}[o]
		q := newQueue()
		for _, v := range []int{3, 1, 4, 1, 5, 9, 2, 6} {
			q.Enqueue(v)
		}
		for i, w := range want {
			v, ok := q.Peek()
			checkResult(t, opPeek, v, ok, w, true)
			v, ok = q.Dequeue()
			checkResult(t, opDequeue, v, ok, w, true)
			if got := q.Len(); got != len(want)-i-1 {
				t.Fatalf("Len() = %d, want %d", got, len(want)-i-1)
			}
		}
		v, ok := q.Dequeue()
		checkResult(t, opDequeue, v, ok, 0, false)
		checkQueue(t, q, nil)
	})

	t.Run("clear then reuse", func(t *testing.T) {
		q := newQueue()
		for i := range 10 {
			q.Enqueue(i)
		}
		q.Clear()
		checkQueue(t, q, nil)
		q.Clear() // clearing an empty queue is fine too
		checkQueue(t, q, nil)
		q.Enqueue(4)
		q.Enqueue(5)
		checkQueue(t, q, o.enqueue([]int{4}, 5))
	})

	t.Run("all stops early", func(t *testing.T) {
		q := newQueue()
		var model []int
		for _, v := range []int{3, 1, 4, 1, 5} {
			q.Enqueue(v)
			model = o.enqueue(model, v)
		}
		var got []int
		for v := range q.All() {
			got = append(got, v)
			if len(got) == 2 {
				break
			}
		}
		if !slices.Equal(got, model[:2]) {
			t.Errorf("All() with break after 2 = %v, want %v", got, model[:2])
		}
		// Breaking must not disturb the queue, and All can be walked again.
		checkQueue(t, q, model)
	})

	t.Run("all after mutation", func(t *testing.T) {
		// All is lazy: an iterator taken before a change walks the queue as
		// it is when the walk starts.
		q := newQueue()
		var model []int
		for _, v := range []int{3, 1, 2} {
			q.Enqueue(v)
			model = o.enqueue(model, v)
		}
		seq := q.All()
		q.Dequeue()
		q.Enqueue(4)
		model = o.enqueue(model[1:], 4)
		if got := slices.Collect(seq); !slices.Equal(got, model) {
			t.Errorf("All() taken before Dequeue and Enqueue = %v, want %v", got, model)
		}
	})

	t.Run("change while walking", func(t *testing.T) {
		// A change in the loop body may change what the walk yields, but it
		// must not panic or yield a value that was never enqueued.
		changes := []struct {
			name   string
			change func(Queue[int])
		}{
			{"dequeue", func(q Queue[int]) { q.Dequeue() }},
			{"clear", func(q Queue[int]) { q.Clear() }},
		}
		for _, tt := range changes {
			t.Run(tt.name, func(t *testing.T) {
				q := newQueue()
				for v := range 5 {
					q.Enqueue(v + 1)
				}
				for v := range q.All() {
					if v < 1 || v > 5 {
						t.Fatalf("All() yielded %d, which was never enqueued", v)
					}
					tt.change(q)
				}
				q.Clear()
				q.Enqueue(7)
				checkQueue(t, q, []int{7})
			})
		}
	})

	t.Run("string", func(t *testing.T) {
		q := newQueue()
		q.Enqueue(1)
		if got := q.String(); got != "[1]" {
			t.Errorf("String() = %q, want %q", got, "[1]")
		}
		q.Enqueue(3)
		q.Enqueue(2)
		want := map[order]string{fifo: "[1 3 2]", smallestFirst: "[1 2 3]", largestFirst: "[3 2 1]"}[o]
		if got := q.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})
}

func TestEnqueue(t *testing.T) {
	tests := []struct {
		name                 string
		before, values, want []int
	}{
		{"no values", nil, nil, nil},
		{"one value", nil, []int{1}, []int{1}},
		{"several values keep their order", nil, []int{3, 1, 2}, []int{3, 1, 2}},
		{"after existing values", []int{9}, []int{1, 2}, []int{9, 1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q ArrayQueue[int]
			for _, v := range tt.before {
				q.Enqueue(v)
			}
			Enqueue(&q, tt.values...)
			checkQueue(t, &q, tt.want)
		})
	}
}

func TestBroadcast(t *testing.T) {
	t.Run("every queue gets every value", func(t *testing.T) {
		array, list, pq := NewArrayQueue[int](), NewLinkedListQueue[int](), NewPriorityQueue[int]()
		array.Enqueue(0)
		Broadcast([]Queue[int]{array, list, pq}, 3, 1, 2)
		checkQueue(t, array, []int{0, 3, 1, 2})
		checkQueue(t, list, []int{3, 1, 2})
		checkQueue(t, pq, []int{1, 2, 3})
	})
	t.Run("same queue twice", func(t *testing.T) {
		q := NewArrayQueue[int]()
		Broadcast([]Queue[int]{q, q}, 1, 2)
		checkQueue(t, q, []int{1, 2, 1, 2})
	})
	t.Run("no values", func(t *testing.T) {
		q := NewArrayQueue[int]()
		q.Enqueue(1)
		Broadcast([]Queue[int]{q})
		checkQueue(t, q, []int{1})
	})
	t.Run("no queues", func(t *testing.T) {
		Broadcast(nil, 1, 2) // nothing to do, and no panic
	})
}

func TestDequeueAndPeek(t *testing.T) {
	q := NewLinkedListQueue[string]()
	if v, ok := Dequeue(q); ok || v != "" {
		t.Errorf("Dequeue(empty) = (%q, %t), want (\"\", false)", v, ok)
	}
	if v, ok := Peek(q); ok || v != "" {
		t.Errorf("Peek(empty) = (%q, %t), want (\"\", false)", v, ok)
	}
	q.Enqueue("a")
	q.Enqueue("b")
	if v, ok := Peek(q); !ok || v != "a" {
		t.Errorf("Peek() = (%q, %t), want (%q, true)", v, ok, "a")
	}
	if v, ok := Dequeue(q); !ok || v != "a" {
		t.Errorf("Dequeue() = (%q, %t), want (%q, true)", v, ok, "a")
	}
	if got := q.String(); got != "[b]" {
		t.Errorf("String() = %q, want %q", got, "[b]")
	}
}

func TestDrain(t *testing.T) {
	tests := []struct {
		name      string
		q         Queue[int]
		values    []int
		stopAfter int // break after this many values, 0 to drain everything
		want      []int
		left      []int // what Drain leaves in the queue
	}{
		{"empty", NewArrayQueue[int](), nil, 0, nil, nil},
		{"fifo order", NewLinkedListQueue[int](), []int{3, 1, 2}, 0, []int{3, 1, 2}, nil},
		{"priority order", NewPriorityQueue[int](), []int{3, 1, 2}, 0, []int{1, 2, 3}, nil},
		{"break keeps the rest", NewArrayQueue[int](), []int{1, 2, 3, 4, 5}, 2, []int{1, 2}, []int{3, 4, 5}},
		{"break on the last value", NewArrayDeque[int](), []int{1, 2}, 2, []int{1, 2}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Enqueue(tt.q, tt.values...)
			var got []int
			for v := range Drain(tt.q) {
				got = append(got, v)
				if len(got) == tt.stopAfter {
					break
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Drain() yielded %v, want %v", got, tt.want)
			}
			checkQueue(t, tt.q, tt.left)
		})
	}

	t.Run("values enqueued while draining", func(t *testing.T) {
		q := NewArrayQueue[int]()
		q.Enqueue(0)
		var got []int
		for v := range Drain[int](q) {
			got = append(got, v)
			if v < 3 {
				q.Enqueue(v + 1)
			}
		}
		if !slices.Equal(got, []int{0, 1, 2, 3}) {
			t.Errorf("Drain() yielded %v, want [0 1 2 3]", got)
		}
	})
}

// mustPanic fails t unless f panics with a message prefixed by "queue: ".
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatal("did not panic")
		}
		if msg := fmt.Sprint(r); !strings.HasPrefix(msg, "queue: ") {
			t.Fatalf("panic message %q does not start with %q", msg, "queue: ")
		}
	}()
	f()
}
