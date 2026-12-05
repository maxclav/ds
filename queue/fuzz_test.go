package queue

import "testing"

// decodeQueue turns one fuzz byte into a Queue operation: 0xff clears the
// queue, and otherwise the low two bits pick enqueue (0 and 1, enqueuing
// b>>2, so 0 to 63), dequeue (2) or peek (3).
func decodeQueue(b byte) call {
	if b == 0xff {
		return call{op: opClear}
	}
	switch b % 4 {
	case 0, 1:
		return call{opEnqueue, int(b >> 2)}
	case 2:
		return call{op: opDequeue}
	default:
		return call{op: opPeek}
	}
}

// dequeOps lists the operations decodeDeque picks from, by b%9.
var dequeOps = [...]op{opEnqueue, opDequeue, opPeek, opPushFront, opPushBack, opPopFront, opPopBack, opFront, opBack}

// decodeDeque turns one fuzz byte into a Deque operation: 0xff clears the
// deque, and otherwise b%9 picks one of dequeOps and b/9 (0 to 28) is the
// value it adds, if it adds one.
func decodeDeque(b byte) call {
	if b == 0xff {
		return call{op: opClear}
	}
	return call{dequeOps[b%9], int(b / 9)}
}

// addQueueSeeds gives every Queue fuzz target the same seed corpus, so each
// one also runs as a normal test.
func addQueueSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{2, 3})                                   // dequeue and peek on empty
	f.Add([]byte{0, 4, 8, 12, 3, 2, 2, 2, 2, 2})          // enqueue four, drain past empty
	f.Add([]byte{40, 20, 21, 41, 2, 3, 2, 0xff, 1, 2, 2}) // clear in the middle
	f.Add([]byte{252, 248, 244, 4, 8, 12, 2, 2, 2, 2, 2, 2})
	f.Add([]byte{20, 8, 16, 4, 12, 2, 0, 2, 24, 2, 2, 2, 2})
}

// addDequeSeeds gives every Deque fuzz target the same seed corpus, each with
// a capacity byte that only FuzzCircularBuffer uses.
func addDequeSeeds(f *testing.F) {
	f.Add(uint8(0), []byte{})
	f.Add(uint8(3), []byte{1, 2, 5, 6, 7, 8})                   // every read and pop on empty
	f.Add(uint8(3), []byte{3, 12, 21, 30, 6, 6, 5, 5, 5})       // push front four, pop past empty
	f.Add(uint8(1), []byte{4, 13, 22, 3, 12, 0xff, 0, 9, 1, 2}) // clear in the middle
	f.Add(uint8(15), []byte{4, 13, 22, 31, 40, 49, 58, 67, 6, 5, 76, 85})
	all := make([]byte, 0, 90)
	for b := range byte(90) {
		all = append(all, b)
	}
	f.Add(uint8(7), all) // every operation, with growing values
}

// fuzzQueue replays data on q, which must be empty, comparing every result
// against a slice model ordered by o and calling check (when not nil) after
// every step.
func fuzzQueue(t *testing.T, data []byte, q Queue[int], o order, check func(model []int)) {
	var model []int
	for _, b := range data {
		model = stepQueue(t, q, model, o, decodeQueue(b))
		if check != nil {
			check(model)
		}
	}
}

// fuzzDeque replays data on d, which must be empty, comparing every result
// against a slice model bounded by capacity (0 for unbounded) and calling
// check (when not nil) after every step.
func fuzzDeque(t *testing.T, data []byte, d Deque[int], capacity int, check func(model []int)) {
	var model []int
	for _, b := range data {
		model = stepDeque(t, d, model, capacity, decodeDeque(b))
		if check != nil {
			check(model)
		}
	}
}

func FuzzArrayQueue(f *testing.F) {
	addQueueSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		q := NewArrayQueue[int]()
		fuzzQueue(t, data, q, fifo, func([]int) {
			if err := q.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func FuzzLinkedListQueue(f *testing.F) {
	addQueueSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzQueue(t, data, NewLinkedListQueue[int](), fifo, nil)
	})
}

func FuzzPriorityQueue(f *testing.F) {
	addQueueSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzQueue(t, data, NewPriorityQueue[int](), smallestFirst, nil)
		fuzzQueue(t, data, NewPriorityQueueFunc(reverse), largestFirst, nil)
	})
}

func FuzzCircularBuffer(f *testing.F) {
	addDequeSeeds(f)
	f.Fuzz(func(t *testing.T, capacity uint8, data []byte) {
		c := int(capacity%16) + 1
		b := NewCircularBuffer[int](c)
		fuzzDeque(t, data, b, c, func([]int) {
			if err := b.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func FuzzArrayDeque(f *testing.F) {
	addDequeSeeds(f)
	f.Fuzz(func(t *testing.T, _ uint8, data []byte) {
		d := NewArrayDeque[int]()
		fuzzDeque(t, data, d, 0, func([]int) {
			if err := d.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func FuzzLinkedListDeque(f *testing.F) {
	addDequeSeeds(f)
	f.Fuzz(func(t *testing.T, _ uint8, data []byte) {
		fuzzDeque(t, data, NewLinkedListDeque[int](), 0, nil)
	})
}
