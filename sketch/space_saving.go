package sketch

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

// counter is one monitored value: count is at least its true frequency and
// count - err at most.
type counter[T comparable] struct {
	value T
	count uint64
	err   uint64
}

// SpaceSaving finds the most frequent values of a stream with k counters
// (Metwally, Agrawal and El Abbadi 2005). It monitors at most k values. A
// value that is not monitored when it arrives takes over the counter with the
// smallest count, inheriting that count as its maximum overestimation.
//
// Let N be Total(). Every estimate is at most N/k too high, and every value
// that occurred more than N/k times is monitored, so the heavy hitters are
// always among Top. A value that is not monitored occurred at most as often as
// the smallest counter.
//
// The counters sit in a min-heap by count, indexed by a map, so Add runs in
// O(log k). Counts are uint64: Add and Merge panic if the total would overflow.
//
// The zero value is not usable: create one with NewSpaceSaving.
type SpaceSaving[T comparable] struct {
	heap  []counter[T] // min-heap by count, at most k
	index map[T]int    // value to its position in heap
	k     int
	total uint64
}

var _ container.Container = (*SpaceSaving[int])(nil)

// NewSpaceSaving returns an empty SpaceSaving summary with k counters. It
// panics if k < 1. NewSpaceSaving runs in O(1).
func NewSpaceSaving[T comparable](k int) *SpaceSaving[T] {
	if k < 1 {
		panic("sketch: k must be at least 1")
	}
	return &SpaceSaving[T]{index: map[T]int{}, k: k}
}

// Len returns the number of monitored values, at most k. Len runs in O(1).
func (s *SpaceSaving[T]) Len() int { return len(s.heap) }

// Total returns the sum of all counts added. Total runs in O(1).
func (s *SpaceSaving[T]) Total() uint64 { return s.total }

// Clear empties the summary. Clear runs in O(k).
func (s *SpaceSaving[T]) Clear() {
	s.heap = nil
	clear(s.index)
	s.total = 0
}

// Add records count occurrences of value; a count of 0 changes nothing. Add
// runs in O(log k).
func (s *SpaceSaving[T]) Add(value T, count uint64) {
	if count == 0 {
		return
	}
	s.total = addTotal(s.total, count)
	if i, ok := s.index[value]; ok {
		s.heap[i].count += count
		s.down(i)
		return
	}
	if len(s.heap) < s.k {
		s.heap = append(s.heap, counter[T]{value: value, count: count})
		s.index[value] = len(s.heap) - 1
		s.up(len(s.heap) - 1)
		return
	}
	least := s.heap[0]
	delete(s.index, least.value)
	s.heap[0] = counter[T]{value: value, count: least.count + count, err: least.count}
	s.index[value] = 0
	s.down(0)
}

// Estimate returns an upper bound on how often value occurred and how much it
// may overestimate: the true count is in [count - maxErr, count]. For a value
// that is not monitored, both are the smallest count (0 while fewer than k
// values are monitored). Estimate runs in O(1).
func (s *SpaceSaving[T]) Estimate(value T) (count, maxErr uint64) {
	if i, ok := s.index[value]; ok {
		return s.heap[i].count, s.heap[i].err
	}
	least := s.least()
	return least, least
}

// Top returns an iterator over the monitored values and their counts, largest
// count first; among equal counts, the smaller maximum overestimation comes
// first. Top sorts the counters in O(k log k) before yielding the first value.
func (s *SpaceSaving[T]) Top() iter.Seq2[T, uint64] {
	return func(yield func(T, uint64) bool) {
		sorted := slices.Clone(s.heap)
		slices.SortStableFunc(sorted, byCountDesc)
		for _, c := range sorted {
			if !yield(c.value, c.count) {
				return
			}
		}
	}
}

// Merge adds every count recorded by other to s. Each value monitored by
// either summary gets the sum of its two counts and of its two maximum
// overestimations, counting a value missing from one summary at that
// summary's smallest count, and the k largest are kept (the parallel
// Space-Saving merge of Cafaro, Pulimeno and Tempesta 2016; Agarwal et al.
// 2012 first showed these summaries are mergeable). The guarantees then
// hold for the combined stream as if one summary had seen it all: with
// N = Total(), every estimate is at most N/k too high and every value that
// occurred more than N/k times is monitored. Merge returns an error wrapping
// ErrIncompatible if the two have different k. Merge runs in O(k log k).
func (s *SpaceSaving[T]) Merge(other *SpaceSaving[T]) error {
	if s.k != other.k {
		return fmt.Errorf("%w: k %d and %d", ErrIncompatible, s.k, other.k)
	}
	total := addTotal(s.total, other.total)
	ls, lo := s.least(), other.least()
	merged := make([]counter[T], 0, len(s.heap)+len(other.heap))
	for _, c := range s.heap {
		oc, oe := lo, lo
		if i, ok := other.index[c.value]; ok {
			oc, oe = other.heap[i].count, other.heap[i].err
		}
		merged = append(merged, counter[T]{c.value, c.count + oc, c.err + oe})
	}
	for _, c := range other.heap {
		if _, ok := s.index[c.value]; !ok {
			merged = append(merged, counter[T]{c.value, c.count + ls, c.err + ls})
		}
	}
	slices.SortStableFunc(merged, byCountDesc)
	merged = merged[:min(len(merged), s.k)]
	slices.Reverse(merged) // ascending counts form a valid min-heap
	s.heap = merged
	clear(s.index)
	for i, c := range s.heap {
		s.index[c.value] = i
	}
	s.total = total
	return nil
}

// String returns the monitored values and counts, largest first, like
// map[apple:3 banana:1]. String runs in O(k log k).
func (s *SpaceSaving[T]) String() string { return container.String2(s.Top()) }

// least returns the smallest count once k values are monitored, else 0: an
// upper bound on the count of any value that is not monitored.
func (s *SpaceSaving[T]) least() uint64 {
	if len(s.heap) < s.k {
		return 0
	}
	return s.heap[0].count
}

// byCountDesc orders counters by count, largest first, then by maximum
// overestimation, smallest first.
func byCountDesc[T comparable](a, b counter[T]) int {
	return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.err, b.err))
}

// up moves the counter at i toward the root while its count is smaller than
// its parent's.
func (s *SpaceSaving[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if s.heap[parent].count <= s.heap[i].count {
			return
		}
		s.swap(i, parent)
		i = parent
	}
}

// down moves the counter at i away from the root while a child has a smaller
// count.
func (s *SpaceSaving[T]) down(i int) {
	for {
		smallest := i
		for _, c := range [2]int{2*i + 1, 2*i + 2} {
			if c < len(s.heap) && s.heap[c].count < s.heap[smallest].count {
				smallest = c
			}
		}
		if smallest == i {
			return
		}
		s.swap(i, smallest)
		i = smallest
	}
}

// swap exchanges the counters at i and j and updates the index.
// ponytail: two map writes per heap level are most of Add's cost; keep heap
// positions in a slice of stable slots if Add shows in profiles.
func (s *SpaceSaving[T]) swap(i, j int) {
	s.heap[i], s.heap[j] = s.heap[j], s.heap[i]
	s.index[s.heap[i].value] = i
	s.index[s.heap[j].value] = j
}
