package kdtree

import "fmt"

// cities is a small 2D data set shared by the examples.
func cities() *KDTree[int] {
	return NewKDTree(2, []int{2, 3}, []int{5, 4}, []int{9, 6}, []int{4, 7}, []int{8, 1}, []int{7, 2})
}

func ExampleNewKDTree() {
	t := NewKDTree(2, []int{2, 3}, []int{5, 4}, []int{9, 6}, []int{4, 7}, []int{8, 1}, []int{7, 2})
	fmt.Println(t.Len(), t) // preorder: the root splits on x at the median 7
	// Output: 6 [[7 2] [5 4] [2 3] [4 7] [9 6] [8 1]]
}

func ExampleKDTree_Insert() {
	t := NewKDTree[float64](3)
	t.Insert([]float64{1.5, 0, -2})
	t.Insert([]float64{1.5, 0, -2}) // duplicates are kept
	t.Insert([]float64{0.5, 1, 1})
	fmt.Println(t.Len(), t)
	// Output: 3 [[1.5 0 -2] [0.5 1 1] [1.5 0 -2]]
}

func ExampleKDTree_Contains() {
	t := cities()
	fmt.Println(t.Contains([]int{4, 7}), t.Contains([]int{7, 4}))
	// Output: true false
}

func ExampleKDTree_Delete() {
	t := cities()
	fmt.Println(t.Delete([]int{7, 2}), t.Delete([]int{7, 2}))
	fmt.Println(t.Len(), t.Contains([]int{7, 2}))
	// Output:
	// true false
	// 5 false
}

func ExampleKDTree_Nearest() {
	t := cities()
	fmt.Println(t.Nearest([]int{9, 2}))
	// Output: [8 1] true
}

func ExampleKDTree_KNearest() {
	t := cities()
	fmt.Println(t.KNearest([]int{9, 2}, 3))
	// Output: [[8 1] [7 2] [9 6]]
}

func ExampleKDTree_Range() {
	t := cities()
	for p := range t.Range([]int{2, 1}, []int{8, 4}) {
		fmt.Println(p)
	}
	// Output:
	// [7 2]
	// [5 4]
	// [2 3]
	// [8 1]
}

func ExampleKDTree_All() {
	t := NewKDTree(1, []int{3}, []int{1}, []int{2})
	for p := range t.All() {
		fmt.Print(p, " ")
	}
	fmt.Println()
	// Output: [2] [1] [3]
}
