package rangeset

import (
	"fmt"
	"net/netip"
)

// ExampleNewRangeSet is LeetCode 715 (Range Module): track ranges and ask
// whether a range is fully tracked.
func ExampleNewRangeSet() {
	r := NewRangeSet[int]()
	r.Add(10, 20)
	r.Remove(14, 16)
	fmt.Println(r)
	fmt.Println(r.ContainsRange(10, 14))
	fmt.Println(r.ContainsRange(13, 15))
	fmt.Println(r.ContainsRange(16, 17))
	// Output:
	// [[10 14) [16 20)]
	// true
	// false
	// true
}

// ExampleNewRangeSetFunc keeps a block list of IP addresses, ordered by
// netip.Addr.Compare.
func ExampleNewRangeSetFunc() {
	blocked := NewRangeSetFunc(netip.Addr.Compare)
	blocked.Add(netip.MustParseAddr("10.0.0.0"), netip.MustParseAddr("10.0.1.0"))
	blocked.Add(netip.MustParseAddr("10.0.1.0"), netip.MustParseAddr("10.0.2.0"))
	fmt.Println(blocked)
	fmt.Println(blocked.Contains(netip.MustParseAddr("10.0.1.7")))
	fmt.Println(blocked.Contains(netip.MustParseAddr("10.0.2.0")))
	// Output:
	// [[10.0.0.0 10.0.2.0)]
	// true
	// false
}

// ExampleRangeSet_Add is LeetCode 352 (Data Stream as Disjoint Intervals):
// the number v is the range [v, v+1), and neighbours merge as they arrive.
func ExampleRangeSet_Add() {
	r := NewRangeSet[int]()
	for _, v := range []int{1, 3, 7, 2, 6} {
		r.Add(v, v+1)
		fmt.Println(r)
	}
	// Output:
	// [[1 2)]
	// [[1 2) [3 4)]
	// [[1 2) [3 4) [7 8)]
	// [[1 4) [7 8)]
	// [[1 4) [6 8)]
}

func ExampleRangeSet_Remove() {
	r := NewRangeSet[int]()
	r.Add(0, 10)
	r.Remove(3, 5) // splits [0 10)
	fmt.Println(r, r.Len())
	r.Remove(4, 20) // trims [5 10) away
	fmt.Println(r, r.Len())
	// Output:
	// [[0 3) [5 10)] 2
	// [[0 3)] 1
}

func ExampleRangeSet_Contains() {
	r := NewRangeSet[int]()
	r.Add(1, 3)
	fmt.Println(r.Contains(1), r.Contains(2), r.Contains(3))
	// Output:
	// true true false
}

func ExampleRangeSet_ContainsRange() {
	r := NewRangeSet[int]()
	r.Add(1, 5)
	r.Add(6, 9)
	fmt.Println(r.ContainsRange(2, 5))
	fmt.Println(r.ContainsRange(2, 7)) // 5 is missing
	// Output:
	// true
	// false
}

func ExampleRangeSet_All() {
	r := NewRangeSet[float64]()
	r.Add(0, 1.5)
	r.Add(4, 4.25)
	r.Add(2, 3)
	total := 0.0
	for start, end := range r.All() {
		fmt.Printf("[%v, %v)\n", start, end)
		total += end - start
	}
	fmt.Println("covered:", total)
	// Output:
	// [0, 1.5)
	// [2, 3)
	// [4, 4.25)
	// covered: 2.75
}
