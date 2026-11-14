package quadtree

import (
	"fmt"
	"slices"
)

func ExampleNewQuadtree() {
	qt := NewQuadtree(0, 0, 100, 100)
	fmt.Println(qt.Insert(Point[int]{10, 20}))
	fmt.Println(qt.Insert(Point[int]{150, 20})) // outside the box
	fmt.Println(qt.Len(), qt)
	// Output:
	// true
	// false
	// 1 [{10 20}]
}

func ExampleQuadtree_Range() {
	qt := NewQuadtree(0.0, 0.0, 10.0, 10.0)
	for _, p := range []Point[float64]{{1, 1}, {2, 8}, {5, 5}, {7, 3}, {9, 9}, {4, 6}} {
		qt.Insert(p)
	}
	for p := range qt.Range(3, 3, 7, 7) {
		fmt.Println(p)
	}
	// Output:
	// {5 5}
	// {7 3}
	// {4 6}
}

func ExampleQuadtree_Nearest() {
	qt := NewQuadtree(0, 0, 10, 10)
	for _, p := range []Point[int]{{1, 1}, {8, 2}, {5, 9}, {9, 9}} {
		qt.Insert(p)
	}
	fmt.Println(qt.Nearest(Point[int]{7, 4}))
	fmt.Println(qt.Nearest(Point[int]{20, 20})) // the query may lie outside the box
	// Output:
	// {8 2} true
	// {9 9} true
}

func ExampleQuadtree_Remove() {
	qt := NewQuadtree(0, 0, 10, 10)
	qt.Insert(Point[int]{3, 4})
	qt.Insert(Point[int]{3, 4}) // duplicates are allowed
	fmt.Println(qt.Remove(Point[int]{3, 4}), qt.Len(), qt.Contains(Point[int]{3, 4}))
	fmt.Println(qt.Remove(Point[int]{3, 4}), qt.Len(), qt.Contains(Point[int]{3, 4}))
	fmt.Println(qt.Remove(Point[int]{3, 4}))
	// Output:
	// true 1 true
	// true 0 false
	// false
}

func ExampleQuadtree_All() {
	qt := NewQuadtree(0, 0, 10, 10)
	for _, p := range []Point[int]{{9, 9}, {1, 1}, {9, 1}, {1, 9}, {5, 5}} {
		qt.Insert(p)
	}
	// The root split into quadrants: SW, SE, NW, then NE.
	fmt.Println(slices.Collect(qt.All()))
	// Output:
	// [{1 1} {5 5} {9 1} {1 9} {9 9}]
}
