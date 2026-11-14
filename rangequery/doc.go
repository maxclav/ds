// Package rangequery provides the RangeQuery abstract data type, which
// combines the values in a range of positions while they change, and three
// implementations of it: FenwickTree (sums of numbers), SegmentTree (any
// associative combine function) and LazySegmentTree (which also updates a
// whole range at once).
package rangequery
