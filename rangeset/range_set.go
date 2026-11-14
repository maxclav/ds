package rangeset

import (
	"cmp"
	"fmt"
	"iter"

	"github.com/maxclav/ds/container"
	"github.com/maxclav/ds/maps"
)

// RangeSet is a set of values stored as disjoint half-open ranges
// [start, end), like LeetCode 715 (Range Module) and 352 (Data Stream as
// Disjoint Intervals). Adding a range merges it with every range it overlaps
// or touches, so [1, 3) and [3, 5) become [1, 5), and removing a range trims
// or splits the ranges it crosses. The set never holds two ranges that
// overlap or touch, nor an empty range.
//
// The ranges live in a sorted map (maps.TreeMap, a red-black tree) from start
// to end. Since they are disjoint, the only range that can hold x is the one
// with the largest start not above x, which Floor finds in O(log n); Ceiling
// then walks the ranges to the right of a point one by one.
//
// The standard library has no equivalent; Guava's TreeRangeSet is the
// classic one.
//
// The zero value is not usable: create a RangeSet with NewRangeSet or
// NewRangeSetFunc.
type RangeSet[T any] struct {
	compare func(a, b T) int
	ranges  *maps.TreeMap[T, T] // start to end
}

var _ container.Container = (*RangeSet[int])(nil)

// NewRangeSet returns an empty RangeSet ordered by cmp.Compare.
func NewRangeSet[T cmp.Ordered]() *RangeSet[T] {
	return NewRangeSetFunc(cmp.Compare[T])
}

// NewRangeSetFunc returns an empty RangeSet ordered by compare, which
// returns a negative number, zero or a positive number like cmp.Compare.
func NewRangeSetFunc[T any](compare func(a, b T) int) *RangeSet[T] {
	if compare == nil {
		panic("rangeset: nil compare function")
	}
	return &RangeSet[T]{compare: compare, ranges: maps.NewTreeMapFunc[T, T](compare)}
}

// Len returns the number of disjoint ranges, not the number of values.
// Len runs in O(1).
func (r *RangeSet[T]) Len() int { return r.ranges.Len() }

// Clear removes every range. Clear runs in O(1).
func (r *RangeSet[T]) Clear() { r.ranges.Clear() }

// checkRange panics if start > end and reports whether [start, end) is
// empty.
func (r *RangeSet[T]) checkRange(start, end T) (empty bool) {
	c := r.compare(start, end)
	if c > 0 {
		panic("rangeset: start greater than end")
	}
	return c == 0
}

// Add adds every value of [start, end), merging the ranges it overlaps or
// touches into one. It does nothing when start == end and panics when
// start > end. Add runs in O((k+1) log n), where k is the number of ranges
// merged: one Floor, then one Ceiling and one Remove per merged range.
// A range is merged away at most once after it is created, so Add and Remove
// run in O(log n) amortized time over any sequence of calls.
func (r *RangeSet[T]) Add(start, end T) {
	if r.checkRange(start, end) {
		return
	}
	// A range starting at or before start that reaches start absorbs it.
	if s, e, ok := r.ranges.Floor(start); ok && r.compare(e, start) >= 0 {
		start = s
		if r.compare(e, end) > 0 {
			end = e
		}
	}
	// Absorb every range that starts inside [start, end], end included so
	// that touching ranges merge.
	for {
		s, e, ok := r.ranges.Ceiling(start)
		if !ok || r.compare(s, end) > 0 {
			break
		}
		if r.compare(e, end) > 0 {
			end = e
		}
		r.ranges.Remove(s)
	}
	r.ranges.Put(start, end)
}

// Remove removes every value of [start, end), trimming the ranges it
// overlaps and splitting the one that strictly contains it. It does nothing
// when start == end and panics when start > end. Remove runs in
// O((k+1) log n), where k is the number of ranges removed, trimmed or split,
// and O(log n) amortized time (see Add).
func (r *RangeSet[T]) Remove(start, end T) {
	if r.checkRange(start, end) {
		return
	}
	// A range that starts before start and reaches past it keeps its left
	// part [s, start), and its right part [end, e) if it also reaches past
	// end.
	if s, e, ok := r.ranges.Floor(start); ok && r.compare(s, start) < 0 && r.compare(e, start) > 0 {
		r.ranges.Put(s, start)
		if r.compare(e, end) > 0 {
			r.ranges.Put(end, e)
			return
		}
	}
	// Every range starting inside [start, end) goes; the last one keeps its
	// right part [end, e) if it reaches past end.
	for {
		s, e, ok := r.ranges.Ceiling(start)
		if !ok || r.compare(s, end) >= 0 {
			break
		}
		r.ranges.Remove(s)
		if r.compare(e, end) > 0 {
			r.ranges.Put(end, e)
			break
		}
	}
}

// Contains reports whether x is in one of the ranges. Contains runs in
// O(log n).
func (r *RangeSet[T]) Contains(x T) bool {
	_, e, ok := r.ranges.Floor(x)
	return ok && r.compare(x, e) < 0
}

// ContainsRange reports whether every value of [start, end) is in the set,
// which means one range covers it whole, since ranges never touch. The
// empty range (start == end) is always contained. ContainsRange panics when
// start > end. It runs in O(log n).
func (r *RangeSet[T]) ContainsRange(start, end T) bool {
	if r.checkRange(start, end) {
		return true
	}
	_, e, ok := r.ranges.Floor(start)
	return ok && r.compare(start, e) < 0 && r.compare(end, e) <= 0
}

// All yields every range as (start, end) in increasing order. Changing the
// set during the loop has unspecified results. A full walk runs in O(n).
func (r *RangeSet[T]) All() iter.Seq2[T, T] { return r.ranges.All() }

// String formats the ranges in increasing order: [[1 3) [5 7)].
// String runs in O(n).
func (r *RangeSet[T]) String() string {
	return container.String(func(yield func(string) bool) {
		for s, e := range r.All() {
			if !yield(fmt.Sprintf("[%v %v)", s, e)) {
				return
			}
		}
	})
}
