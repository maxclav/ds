// Package sequence implements ImplicitTreap, a sequence indexed like a slice
// whose Insert and Delete at any index and Reverse of any range run in
// expected O(log n), where a slice takes O(n). Use it when a long sequence is
// edited in the middle again and again, or has ranges reversed: LeetCode 406
// "Queue Reconstruction by Height" and 1670 "Design Front Middle Back Queue"
// insert at arbitrary indexes, and range reversal queries are a staple of
// competitive programming. A slice is faster when the edits are few or at
// the end, and its indexing is O(1) instead of O(log n).
package sequence
