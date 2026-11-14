package queue

import (
	"iter"

	"github.com/maxclav/ds/container"
)

// Queue is first in, first out: Dequeue returns the value enqueued earliest.
// All yields the values from front to back.
type Queue[T any] interface {
	container.Collection[T]
	Enqueue(value T)
	Dequeue() (value T, ok bool)
	Peek() (value T, ok bool)
}

// Enqueue adds values to queue in order, as if queue.Enqueue were called on
// each of them. It runs in k times the cost of one Enqueue, k = len(values).
func Enqueue[T any](queue Queue[T], values ...T) {
	for _, value := range values {
		queue.Enqueue(value)
	}
}

// Broadcast enqueues values, in order, into every queue of queues. It runs in
// len(queues) * len(values) times the cost of one Enqueue.
func Broadcast[T any](queues []Queue[T], values ...T) {
	for _, q := range queues {
		Enqueue(q, values...)
	}
}

// Dequeue removes and returns the front value of queue, or (zero, false) when
// it is empty. It costs one queue.Dequeue.
func Dequeue[T any](queue Queue[T]) (value T, ok bool) {
	return queue.Dequeue()
}

// Drain returns an iterator that dequeues the values of q and yields them,
// until q is empty. A value leaves q when it is yielded, so breaking out of
// the loop leaves the values not yet yielded in q, and values enqueued during
// the loop are yielded too (a breadth-first search fits in one loop). Each
// step costs one q.Dequeue.
func Drain[T any](q Queue[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			v, ok := q.Dequeue()
			if !ok || !yield(v) {
				return
			}
		}
	}
}

// Peek returns the front value of queue without removing it, or
// (zero, false) when it is empty. It costs one queue.Peek.
func Peek[T any](queue Queue[T]) (value T, ok bool) {
	return queue.Peek()
}
