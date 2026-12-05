package concurrent

import (
	"fmt"
	"sync"
)

// BlockingQueue is a bounded FIFO queue that many goroutines can share: Put
// waits while it is full and Take waits while it is empty, so producers
// cannot run ahead of consumers by more than its capacity (backpressure). It
// is the bounded blocking queue of LeetCode 1188, like Java's
// ArrayBlockingQueue.
//
// The values sit in a ring buffer guarded by one sync.Mutex, with two
// condition variables on that mutex: Put waits on notFull and Take on
// notEmpty, and each wakes one waiter of the other kind when it changes the
// queue. Waiting on a condition variable releases the mutex and takes it back
// before returning. Go's sync.Cond has Mesa semantics (Lampson and Redell,
// "Experience with Processes and Monitors in Mesa", 1980): by the time a
// woken goroutine holds the mutex again, another one may already have filled
// or emptied the queue, so every wait sits in a loop that checks the
// condition again.
//
// Prefer a buffered channel in real code: make(chan T, n) is Go's bounded
// blocking queue, and unlike this type it works with select, so a send or
// receive can also stop on a context.Context or a timer. This type exists to
// show how such a queue is built from a lock and condition variables.
//
// Close works like closing a channel: it tells consumers no more values will
// come. Put reports false instead of panicking once the queue is closed.
//
// The zero value is not usable: create one with NewBlockingQueue.
type BlockingQueue[T any] struct {
	mu       sync.Mutex
	notFull  *sync.Cond // Put waits on it; Take signals it when a slot frees up
	notEmpty *sync.Cond // Take waits on it; Put signals it when a value arrives
	values   []T        // the ring; len(values) is the capacity
	head     int        // index of the front value
	size     int        // number of values, from head onward
	closed   bool
}

// NewBlockingQueue returns an empty queue holding at most capacity values. It
// panics if capacity < 1. NewBlockingQueue runs in O(capacity).
func NewBlockingQueue[T any](capacity int) *BlockingQueue[T] {
	if capacity < 1 {
		panic("concurrent: BlockingQueue capacity must be at least 1")
	}
	q := &BlockingQueue[T]{values: make([]T, capacity)}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

// Put adds value at the back, first waiting while the queue is full. It
// reports false, without adding value, if the queue is closed, including when
// Close is called while Put waits. Put runs in O(1) plus the time it waits.
func (q *BlockingQueue[T]) Put(value T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == len(q.values) && !q.closed {
		q.notFull.Wait() // unlocks mu while waiting, locks it again on waking
	}
	if q.closed {
		return false
	}
	q.push(value)
	return true
}

// TryPut adds value at the back if there is room, without waiting. It reports
// false if the queue is full or closed. TryPut runs in O(1).
func (q *BlockingQueue[T]) TryPut(value T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.size == len(q.values) || q.closed {
		return false
	}
	q.push(value)
	return true
}

// Take removes and returns the value at the front, first waiting while the
// queue is empty. Once the queue is closed, Take still returns the values left
// in it, then (zero, false), like a receive from a closed channel. Take runs
// in O(1) plus the time it waits.
func (q *BlockingQueue[T]) Take() (value T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == 0 && !q.closed {
		q.notEmpty.Wait() // unlocks mu while waiting, locks it again on waking
	}
	if q.size == 0 { // closed and drained
		return value, false
	}
	return q.pop(), true
}

// TryTake removes and returns the value at the front if there is one, without
// waiting, or returns (zero, false). TryTake runs in O(1).
func (q *BlockingQueue[T]) TryTake() (value T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.size == 0 {
		return value, false
	}
	return q.pop(), true
}

// Close marks the queue closed and wakes every waiting Put and Take. From
// then on Put and TryPut report false, and Take returns the values left, then
// reports false. Closing twice has no effect. Close runs in O(w) for w
// waiting goroutines.
func (q *BlockingQueue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	// Broadcast, not Signal: every waiter must see that the queue is closed.
	q.notFull.Broadcast()
	q.notEmpty.Broadcast()
}

// Len returns the number of values in the queue. Len runs in O(1).
func (q *BlockingQueue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.size
}

// Cap returns the maximum number of values. It needs no lock: the capacity
// never changes. Cap runs in O(1).
func (q *BlockingQueue[T]) Cap() int { return len(q.values) }

// String formats the values from front to back like a slice, [1 2 3]. It
// copies them under the lock and formats the copy after unlocking. String runs
// in O(n).
func (q *BlockingQueue[T]) String() string {
	q.mu.Lock()
	values := make([]T, q.size)
	for i := range values {
		values[i] = q.values[(q.head+i)%len(q.values)]
	}
	q.mu.Unlock()
	return fmt.Sprint(values)
}

// push adds value at the back of a queue that is not full. The caller holds
// mu.
func (q *BlockingQueue[T]) push(value T) {
	q.values[(q.head+q.size)%len(q.values)] = value
	q.size++
	q.notEmpty.Signal() // one new value: wake one waiting Take, if any
}

// pop removes and returns the front value of a queue that is not empty. The
// caller holds mu.
func (q *BlockingQueue[T]) pop() T {
	value := q.values[q.head]
	var zero T
	q.values[q.head] = zero // drop the reference so the GC can collect it
	q.head = (q.head + 1) % len(q.values)
	q.size--
	q.notFull.Signal() // one free slot: wake one waiting Put, if any
	return value
}
