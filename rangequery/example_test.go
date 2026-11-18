package rangequery

import (
	"fmt"
	"math"
	"slices"
)

func ExampleNewFenwickTree() {
	f := NewFenwickTree(3, 1, 4, 1, 5)
	fmt.Println(f.Query(1, 4)) // 1 + 4 + 1
	f.Update(2, 10)
	fmt.Println(f.Query(1, 4), f)
	// Output:
	// 6
	// 12 [3 1 10 1 5]
}

func ExampleFenwickTree_Add() {
	// Count events per hour of a day, then ask how many fell in a window.
	f := NewFenwickTree(make([]int, 24)...)
	f.Add(9, 3)
	f.Add(10, 1)
	f.Add(14, 2)
	fmt.Println(f.Query(9, 12), f.Query(0, 24))
	// Output: 4 6
}

func ExampleFenwickTree_PrefixSum() {
	f := NewFenwickTree(2.5, 1.5, 4.0)
	for i := range f.Len() + 1 {
		fmt.Println(i, f.PrefixSum(i))
	}
	// Output:
	// 0 0
	// 1 2.5
	// 2 4
	// 3 8
}

func ExampleNewSegmentTree() {
	// Range minimum: math.MaxInt is the identity of min.
	s := NewSegmentTree([]int{5, 2, 8, 6, 9}, func(a, b int) int { return min(a, b) }, math.MaxInt)
	fmt.Println(s.Query(0, 5), s.Query(2, 5))
	s.Update(3, 1)
	fmt.Println(s.Query(2, 5), s)
	// Output:
	// 2 6
	// 1 [5 2 8 1 9]
}

func ExampleNewSegmentTree_concatenation() {
	// Concatenation is not commutative: Query keeps the order of positions.
	s := NewSegmentTree([]string{"seg", "ment", " ", "tree"}, func(a, b string) string { return a + b }, "")
	fmt.Printf("%q %q\n", s.Query(0, 2), s.Query(1, 4))
	// Output: "segment" "ment tree"
}

func ExampleNewLazySegmentTree() {
	// Range add with range sum. Adding v to every value of a range grows its
	// sum by v times its length, so each value carries the length it covers.
	type segment struct{ sum, length int }
	values := []segment{{3, 1}, {1, 1}, {4, 1}, {1, 1}, {5, 1}}
	s := NewLazySegmentTree(values,
		func(a, b segment) segment { return segment{a.sum + b.sum, a.length + b.length} },
		segment{},
		func(add int, x segment) segment { return segment{x.sum + add*x.length, x.length} },
		func(f, g int) int { return f + g },
		0,
	)
	fmt.Println(s.Query(0, 5).sum)
	s.Apply(1, 4, 10) // add 10 at positions 1, 2 and 3
	fmt.Println(s.Query(0, 5).sum, s.Query(2, 3).sum)
	// Output:
	// 14
	// 44 14
}

func ExampleLazySegmentTree_Apply() {
	// Range assign with range min. The update {v, true} sets every value to v
	// and {0, false} changes nothing. compose(f, g) runs g first and f last,
	// so f wins when it sets a value.
	type assign struct {
		v   int
		set bool
	}
	s := NewLazySegmentTree([]int{5, 2, 8, 6, 9},
		func(a, b int) int { return min(a, b) },
		math.MaxInt,
		func(f assign, x int) int {
			if f.set {
				return f.v
			}
			return x
		},
		func(f, g assign) assign {
			if f.set {
				return f
			}
			return g
		},
		assign{},
	)
	s.Apply(0, 3, assign{7, true})
	fmt.Println(s.Query(0, 5), s)
	s.Apply(2, 5, assign{4, true})
	fmt.Println(s.Query(0, 2), s.Query(0, 5), s)
	// Output:
	// 6 [7 7 7 6 9]
	// 7 4 [7 7 4 4 4]
}

func ExampleNewSparseTable() {
	// Range minimum over values that never change: O(1) per query.
	s := NewSparseTable([]int{5, 2, 8, 6, 9, 3}, func(a, b int) int { return min(a, b) }, math.MaxInt)
	fmt.Println(s.Query(0, 6), s.Query(2, 5), s.Query(4, 6))
	// Output: 2 6 3
}

func ExampleNewPersistentSegmentTree() {
	s := NewPersistentSegmentTree([]int{3, 1, 4, 1, 5}, func(a, b int) int { return a + b }, 0)
	v1 := s.Update(0, 2, 10) // version 1: [3 1 10 1 5]
	v2 := s.Update(v1, 0, 0) // version 2: [0 1 10 1 5]
	fmt.Println(s.Query(0, 0, 5), s.Query(v1, 0, 5), s.Query(v2, 0, 5), s.Versions())
	fmt.Println(s)
	// Output:
	// 14 20 17 3
	// [0 1 10 1 5]
}

func ExampleNewPersistentSegmentTree_countAtMost() {
	// Count the values <= x in a[l:r]. Sort the distinct values: value
	// position p holds how many times sorted[p] occurs. Version i counts the
	// first i values of a, so a[l:r] counts version r minus version l, and the
	// values <= x are the first k positions. Each answer takes O(log n).
	a := []int{5, 1, 4, 1, 3, 9, 2}
	sorted := slices.Compact(slices.Sorted(slices.Values(a))) // [1 2 3 4 5 9]
	counts := NewPersistentSegmentTree(make([]int, len(sorted)), func(a, b int) int { return a + b }, 0)
	for i, v := range a {
		p, _ := slices.BinarySearch(sorted, v)
		counts.Update(i, p, counts.Query(i, p, p+1)+1) // returns version i+1
	}
	countAtMost := func(l, r, x int) int {
		k, found := slices.BinarySearch(sorted, x)
		if found {
			k++
		}
		return counts.Query(r, 0, k) - counts.Query(l, 0, k)
	}
	fmt.Println(countAtMost(0, 7, 3)) // 1 1 3 2
	fmt.Println(countAtMost(2, 6, 3)) // 1 3 of 4 1 3 9
	fmt.Println(countAtMost(0, 7, 6)) // 6 is not in a: all but 9
	fmt.Println(countAtMost(3, 3, 9)) // an empty range
	// Output:
	// 4
	// 2
	// 6
	// 0
}
