// Package rangequery provides the RangeQuery abstract data type, which
// combines the values in a range of positions while they change, and three
// implementations of it: FenwickTree (sums of numbers), SegmentTree (any
// associative combine function) and LazySegmentTree (which also updates a
// whole range at once). Two more types answer range queries outside that
// interface: SparseTable, in O(1) over values that never change, and
// PersistentSegmentTree, which keeps every version of its values.
package rangequery
