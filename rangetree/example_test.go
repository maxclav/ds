package rangetree

import (
	"cmp"
	"fmt"
	"slices"
)

func ExampleNewRangeTree() {
	tree := NewRangeTree(
		Point[int]{X: 4, Y: 1},
		Point[int]{X: 1, Y: 5},
		Point[int]{X: 1, Y: 2},
		Point[int]{X: 4, Y: 1},
	)
	fmt.Println(tree.Len(), tree)
	// Output: 4 [{1 2} {1 5} {4 1} {4 1}]
}

func ExampleRangeTree_Query() {
	tree := NewRangeTree(
		Point[int]{X: 1, Y: 1}, Point[int]{X: 2, Y: 6}, Point[int]{X: 3, Y: 3},
		Point[int]{X: 5, Y: 2}, Point[int]{X: 6, Y: 6}, Point[int]{X: 8, Y: 4},
	)
	// Query yields points in no particular order, so sort them.
	inside := slices.SortedFunc(tree.Query(2, 2, 6, 6), func(a, b Point[int]) int {
		return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
	})
	fmt.Println(inside)
	// Output: [{2 6} {3 3} {5 2} {6 6}]
}

func ExampleRangeTree_Count() {
	tree := NewRangeTree(
		Point[int]{X: 1, Y: 1}, Point[int]{X: 2, Y: 6}, Point[int]{X: 3, Y: 3},
		Point[int]{X: 5, Y: 2}, Point[int]{X: 6, Y: 6}, Point[int]{X: 8, Y: 4},
	)
	fmt.Println(tree.Count(2, 2, 6, 6))
	fmt.Println(tree.Count(3, 0, 3, 9)) // a vertical line
	fmt.Println(tree.Count(6, 0, 2, 9)) // minX > maxX: empty
	// Output:
	// 4
	// 1
	// 0
}

func ExampleRangeTree_All() {
	tree := NewRangeTree(Point[string]{"b", "y"}, Point[string]{"a", "z"}, Point[string]{"b", "x"})
	for p := range tree.All() {
		fmt.Println(p.X, p.Y)
	}
	// Output:
	// a z
	// b x
	// b y
}
