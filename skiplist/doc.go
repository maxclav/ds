// Package skiplist implements SkipList, Pugh's skip list used as an ordered
// map (it satisfies maps.Map). Like the indexable skip list behind Redis
// sorted sets, it keeps span widths and backward pointers, so besides Put,
// Get and Remove in expected O(log n) it answers Min, Max, Floor, Ceiling,
// Rank and Select and walks its entries in both directions.
package skiplist
