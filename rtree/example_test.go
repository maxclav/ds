package rtree

import "fmt"

func ExampleNewRTree() {
	t := NewRTree[int, string]()
	t.Insert(Rect[int]{0, 0, 4, 4}, "park")
	t.Insert(Rect[int]{6, 6, 8, 9}, "lake")
	t.Insert(Rect[int]{1, 1, 1, 1}, "bench")
	fmt.Println(t.Len())
	fmt.Println(t)
	// Output:
	// 3
	// map[{0 0 4 4}:park {6 6 8 9}:lake {1 1 1 1}:bench]
}

func ExampleNewRTreeSize() {
	t := NewRTreeSize[float64, int](2, 4)
	for i := range 10 {
		x := float64(i)
		t.Insert(Rect[float64]{x, x, x + 0.5, x + 0.5}, i)
	}
	fmt.Println(t.Len())
	// Output: 10
}

func ExampleRTree_Search() {
	t := NewRTree[int, string]()
	t.Insert(Rect[int]{0, 0, 4, 4}, "park")
	t.Insert(Rect[int]{6, 6, 8, 9}, "lake")
	t.Insert(Rect[int]{1, 1, 1, 1}, "bench")
	for r, name := range t.Search(Rect[int]{1, 0, 2, 2}) {
		fmt.Println(name, r)
	}
	// Output:
	// park {0 0 4 4}
	// bench {1 1 1 1}
}

func ExampleRTree_Delete() {
	t := NewRTree[int, string]()
	t.Insert(Rect[int]{0, 0, 4, 4}, "park")
	fmt.Println(t.Delete(Rect[int]{0, 0, 4, 4}, "lake"))
	fmt.Println(t.Delete(Rect[int]{0, 0, 4, 4}, "park"))
	fmt.Println(t.Len())
	// Output:
	// false
	// true
	// 0
}

func ExampleRTree_All() {
	t := NewRTree[int, string]()
	t.Insert(Rect[int]{0, 0, 1, 1}, "a")
	t.Insert(Rect[int]{2, 2, 3, 3}, "b")
	for r, v := range t.All() {
		fmt.Println(r, v)
	}
	// Output:
	// {0 0 1 1} a
	// {2 2 3 3} b
}

func ExampleRect_Intersects() {
	a := Rect[int]{0, 0, 4, 4}
	fmt.Println(a.Intersects(Rect[int]{4, 4, 6, 6}))
	fmt.Println(a.Intersects(Rect[int]{5, 0, 6, 1}))
	fmt.Println(a.Contains(Rect[int]{1, 1, 2, 2}))
	fmt.Println(a.Area())
	// Output:
	// true
	// false
	// true
	// 16
}
