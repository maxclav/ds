// Package rangeset implements RangeSet, a set of values kept as disjoint
// half-open ranges [start, end) in a sorted map, merging ranges when they
// overlap or touch and splitting them on removal (LeetCode 715 Range Module
// and 352 Data Stream as Disjoint Intervals).
package rangeset
