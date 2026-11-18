package sequence

import (
	"cmp"
	"fmt"
	"slices"
)

func ExampleNewImplicitTreap() {
	s := NewImplicitTreap(1, 2, 3, 4, 5)
	s.Insert(2, 10)
	fmt.Println(s)
	fmt.Println(s.Delete(0), s.At(1))
	s.Reverse(1, 4)
	fmt.Println(s, s.Len())
	// Output:
	// [1 2 10 3 4 5]
	// 1 10
	// [2 4 3 10 5] 5
}

// The zero value is an empty sequence.
func ExampleImplicitTreap_Append() {
	var s ImplicitTreap[string]
	s.Append("a", "b", "c")
	s.Set(1, "B")
	fmt.Println(s.String())
	// Output: [a B c]
}

// reconstructQueue solves LeetCode 406 "Queue Reconstruction by Height": each
// person is [height, number of people in front at least as tall]. Placing
// the tallest first, each person goes at index k, since everyone already
// placed is at least as tall; with a slice each insert costs O(n).
func reconstructQueue(people [][2]int) [][2]int {
	slices.SortFunc(people, func(a, b [2]int) int {
		return cmp.Or(cmp.Compare(b[0], a[0]), cmp.Compare(a[1], b[1]))
	})
	var queue ImplicitTreap[[2]int]
	for _, p := range people {
		queue.Insert(p[1], p)
	}
	return slices.Collect(queue.All())
}

func ExampleImplicitTreap_Insert() {
	fmt.Println(reconstructQueue([][2]int{{7, 0}, {4, 4}, {7, 1}, {5, 0}, {6, 1}, {5, 2}}))
	// Output: [[5 0] [7 0] [5 2] [6 1] [4 4] [7 1]]
}

// Reversing a prefix is a pancake flip.
func ExampleImplicitTreap_Reverse() {
	s := NewImplicitTreap(3, 2, 4, 1)
	s.Reverse(0, 3)
	fmt.Println(s)
	s.Reverse(0, 4)
	fmt.Println(s)
	// Output:
	// [4 2 3 1]
	// [1 3 2 4]
}
