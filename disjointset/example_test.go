package disjointset

import (
	"cmp"
	"fmt"
	"slices"
)

func ExampleNewQuickFind() {
	ds := NewQuickFind(5)
	ds.Union(0, 3)
	ds.Union(4, 2)
	fmt.Println(ds, ds.Count())
	fmt.Println(ds.Connected(2, 4), ds.Connected(0, 1))
	// Output:
	// [[0 3] [1] [2 4]] 3
	// true false
}

func ExampleNewQuickUnion() {
	ds := NewQuickUnion(4)
	ds.Union(0, 1) // 0 goes under 1
	ds.Union(1, 2) // 1 goes under 2
	fmt.Println(ds.Find(0), ds.Find(3))
	// Output:
	// 2 3
}

// Counting the connected components of a graph: every edge merges the groups
// of its two ends, and the groups left are the components.
func ExampleNewWeightedQuickUnion() {
	edges := [][2]int{{0, 1}, {1, 2}, {3, 4}, {5, 6}, {6, 7}, {7, 5}}
	ds := NewWeightedQuickUnion(9)
	for _, e := range edges {
		ds.Union(e[0], e[1])
	}
	fmt.Println(ds.Count(), "components")
	fmt.Println(ds)
	// Output:
	// 4 components
	// [[0 1 2] [3 4] [5 6 7] [8]]
}

// Kruskal's minimum spanning tree: take the edges from the lightest to the
// heaviest and keep each one that joins two different groups.
func ExampleWeightedQuickUnion_Union() {
	type edge struct{ u, v, weight int }
	edges := []edge{{0, 1, 4}, {0, 2, 1}, {1, 2, 2}, {1, 3, 5}, {2, 3, 8}, {3, 4, 3}}
	slices.SortFunc(edges, func(a, b edge) int { return cmp.Compare(a.weight, b.weight) })

	ds := NewWeightedQuickUnion(5)
	total := 0
	for _, e := range edges {
		if ds.Union(e.u, e.v) {
			fmt.Printf("%d-%d (%d)\n", e.u, e.v, e.weight)
			total += e.weight
		}
	}
	fmt.Println("total:", total)
	// Output:
	// 0-2 (1)
	// 1-2 (2)
	// 3-4 (3)
	// 1-3 (5)
	// total: 11
}

// The zero value is an empty set: Add creates the elements one at a time.
func ExampleWeightedQuickUnion_Add() {
	var ds WeightedQuickUnion
	a, b, c := ds.Add(), ds.Add(), ds.Add()
	ds.Union(a, c)
	fmt.Println(b, ds.Len(), ds.Count(), ds.String())
	// Output:
	// 1 3 2 [[0 2] [1]]
}
