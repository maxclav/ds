package queue

import (
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkDeque fails t unless d holds exactly the values of model, listed from
// front to back, as seen through the Queue methods, Front, Back and Backward.
func checkDeque(t *testing.T, d Deque[int], model []int) {
	t.Helper()
	checkQueue(t, d, model)
	want, wantOK := front(model)
	v, ok := d.Front()
	checkResult(t, opFront, v, ok, want, wantOK)
	want, wantOK = back(model)
	v, ok = d.Back()
	checkResult(t, opBack, v, ok, want, wantOK)
	wantBackward := slices.Clone(model)
	slices.Reverse(wantBackward)
	if got := slices.Collect(d.Backward()); !slices.Equal(got, wantBackward) {
		t.Fatalf("Backward() = %v, want %v", got, wantBackward)
	}
	if got, want := firstN(d.Backward(), len(model)/2), wantBackward[:len(model)/2]; !slices.Equal(got, want) {
		t.Fatalf("Backward() with break after %d = %v, want %v", len(want), got, want)
	}
}

// stepDeque applies c to d and to model, which lists the values from front to
// back, fails t if d answers differently from the model, and returns the
// updated model. When capacity is above 0 the model holds at most capacity
// values, and a push into a full model first drops the value at the other
// end, like Python's deque(maxlen=capacity).
func stepDeque(t *testing.T, d Deque[int], model []int, capacity int, c call) []int {
	t.Helper()
	full := capacity > 0 && len(model) == capacity
	wantFront, frontOK := front(model)
	wantBack, backOK := back(model)
	var v int
	var ok bool
	switch c.op {
	case opEnqueue, opPushBack:
		if c.op == opEnqueue {
			d.Enqueue(c.v)
		} else {
			d.PushBack(c.v)
		}
		if full {
			model = model[1:]
		}
		model = append(model, c.v)
	case opPushFront:
		d.PushFront(c.v)
		if full {
			model = model[:len(model)-1]
		}
		model = append([]int{c.v}, model...)
	case opDequeue, opPopFront:
		if c.op == opDequeue {
			v, ok = d.Dequeue()
		} else {
			v, ok = d.PopFront()
		}
		checkResult(t, c.op, v, ok, wantFront, frontOK)
		if frontOK {
			model = model[1:]
		}
	case opPopBack:
		v, ok = d.PopBack()
		checkResult(t, c.op, v, ok, wantBack, backOK)
		if backOK {
			model = model[:len(model)-1]
		}
	case opPeek, opFront:
		if c.op == opPeek {
			v, ok = d.Peek()
		} else {
			v, ok = d.Front()
		}
		checkResult(t, c.op, v, ok, wantFront, frontOK)
	case opBack:
		v, ok = d.Back()
		checkResult(t, c.op, v, ok, wantBack, backOK)
	case opClear:
		d.Clear()
		model = nil
	}
	checkDeque(t, d, model)
	return model
}

// runRandomDequeOps applies steps seeded random operations to d, which must
// be empty, comparing every result against a slice model bounded by capacity
// (0 for unbounded, see stepDeque). When check is not nil it runs after every
// step with the current model, so an implementation test can verify its own
// invariants.
func runRandomDequeOps(t *testing.T, d Deque[int], capacity, steps int, check func(model []int)) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	var model []int
	for range steps {
		c := call{v: rng.IntN(40) - 20}
		switch r := rng.IntN(100); {
		case r < 18:
			c.op = opPushFront
		case r < 36:
			c.op = opPushBack
		case r < 52:
			c.op = opEnqueue
		case r < 64:
			c.op = opPopFront
		case r < 76:
			c.op = opPopBack
		case r < 88:
			c.op = opDequeue
		case r < 92:
			c.op = opFront
		case r < 96:
			c.op = opBack
		case r < 99:
			c.op = opPeek
		default:
			c.op = opClear
		}
		model = stepDeque(t, d, model, capacity, c)
		if check != nil {
			check(model)
		}
	}
}

// testDeque checks the whole Deque contract, starting with the Queue contract
// in fifo order. newDeque must return an empty deque that holds at least 16
// values without dropping any. Every Deque implementation test calls it.
func testDeque(t *testing.T, newDeque func() Deque[int]) {
	t.Run("queue", func(t *testing.T) {
		testQueue(t, func() Queue[int] { return newDeque() }, fifo)
	})

	t.Run("empty", func(t *testing.T) {
		d := newDeque()
		checkDeque(t, d, nil)
		v, ok := d.PopFront()
		checkResult(t, opPopFront, v, ok, 0, false)
		v, ok = d.PopBack()
		checkResult(t, opPopBack, v, ok, 0, false)
		for v := range d.Backward() {
			t.Fatalf("Backward() yielded %d on an empty deque", v)
		}
		checkDeque(t, d, nil)
	})

	pf := func(v int) call { return call{opPushFront, v} }
	pb := func(v int) call { return call{opPushBack, v} }
	e := func(v int) call { return call{opEnqueue, v} }
	popf, popb, deq := call{op: opPopFront}, call{op: opPopBack}, call{op: opDequeue}
	f, b := call{op: opFront}, call{op: opBack}
	var wrap []call // pushes at the front wrap around the start of a ring
	for i := range 6 {
		wrap = append(wrap, pf(i), pb(10+i))
	}
	for i := range 4 {
		wrap = append(wrap, popb, pf(20+i), f, b)
	}
	tests := []struct {
		name  string
		calls []call
	}{
		{"push front", []call{pf(1), pf(2), pf(3)}},
		{"push back", []call{pb(1), pb(2), pb(3)}},
		{"pushes at both ends", []call{pb(1), pf(2), pb(3), pf(4)}},
		{"pop front", []call{pb(1), pb(2), pb(3), popf}},
		{"pop back", []call{pb(1), pb(2), pb(3), popb}},
		{"pops on empty are no-ops", []call{popf, popb, f, b, pb(1)}},
		{"pop back the only value", []call{pf(1), popb, pf(2)}},
		{"pop front the only value", []call{pb(1), popf, pb(2)}},
		{"stack at the front", []call{pf(1), pf(2), popf, pf(3), popf, popf}},
		{"stack at the back", []call{pb(1), pb(2), popb, pb(3), popb, popb}},
		{"queue from back to front", []call{pf(1), pf(2), pf(3), popb, popb}},
		{"enqueue and dequeue mix with pushes", []call{e(1), pf(2), deq, pb(3), e(4), deq}},
		{"duplicates", []call{pf(5), pb(5), pf(5), popb}},
		{"clear in the middle", []call{pf(1), pb(2), {op: opClear}, pf(3)}},
		{"wrap around", wrap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDeque()
			var model []int
			for _, step := range tt.calls {
				model = stepDeque(t, d, model, 0, step)
			}
		})
	}

	t.Run("both ends", func(t *testing.T) {
		d := newDeque()
		d.PushBack(1)
		d.PushBack(2)
		d.PushBack(3)
		d.PushFront(0)
		d.PushFront(-1)
		checkDeque(t, d, []int{-1, 0, 1, 2, 3})
		v, ok := d.PopBack()
		checkResult(t, opPopBack, v, ok, 3, true)
		v, ok = d.PopFront()
		checkResult(t, opPopFront, v, ok, -1, true)
		checkDeque(t, d, []int{0, 1, 2})
	})

	t.Run("backward stops early", func(t *testing.T) {
		d := newDeque()
		for i := range 5 {
			d.PushBack(i + 1)
		}
		var got []int
		for v := range d.Backward() {
			got = append(got, v)
			if len(got) == 2 {
				break
			}
		}
		if !slices.Equal(got, []int{5, 4}) {
			t.Errorf("Backward() with break after 2 = %v, want [5 4]", got)
		}
		checkDeque(t, d, []int{1, 2, 3, 4, 5})
	})

	t.Run("backward after mutation", func(t *testing.T) {
		// Backward is lazy: an iterator taken before a change walks the
		// deque as it is when the walk starts.
		d := newDeque()
		for i := range 3 {
			d.PushBack(i + 1)
		}
		seq := d.Backward()
		d.PopBack()
		d.PushFront(0)
		if got := slices.Collect(seq); !slices.Equal(got, []int{2, 1, 0}) {
			t.Errorf("Backward() taken before PopBack and PushFront = %v, want [2 1 0]", got)
		}
	})

	t.Run("change while walking", func(t *testing.T) {
		// A change in the loop body may change what the walk yields, but it
		// must not panic or yield a value that was never pushed.
		walks := map[string]func(Deque[int]) iter.Seq[int]{
			"all":      func(d Deque[int]) iter.Seq[int] { return d.All() },
			"backward": func(d Deque[int]) iter.Seq[int] { return d.Backward() },
		}
		changes := map[string]func(Deque[int]){
			"pop front": func(d Deque[int]) { d.PopFront() },
			"pop back":  func(d Deque[int]) { d.PopBack() },
			"clear":     func(d Deque[int]) { d.Clear() },
		}
		for walkName, walk := range walks {
			for changeName, change := range changes {
				t.Run(walkName+" "+changeName, func(t *testing.T) {
					d := newDeque()
					for v := range 5 {
						d.PushBack(v + 1)
					}
					for v := range walk(d) {
						if v < 1 || v > 5 {
							t.Fatalf("yielded %d, which was never pushed", v)
						}
						change(d)
					}
					d.Clear()
					d.PushFront(7)
					checkDeque(t, d, []int{7})
				})
			}
		}
	})

	t.Run("clear then reuse", func(t *testing.T) {
		d := newDeque()
		for i := range 5 {
			d.PushFront(i)
			d.PushBack(i)
		}
		d.Clear()
		checkDeque(t, d, nil)
		d.PushFront(2)
		d.PushFront(1)
		d.PushBack(3)
		checkDeque(t, d, []int{1, 2, 3})
	})

	t.Run("string", func(t *testing.T) {
		d := newDeque()
		d.PushFront(1)
		d.PushBack(2)
		d.PushFront(0)
		if got := d.String(); got != "[0 1 2]" {
			t.Errorf("String() = %q, want %q", got, "[0 1 2]")
		}
	})
}
