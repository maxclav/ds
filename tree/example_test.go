package tree

import (
	"fmt"
	"slices"
)

func ExampleNewBinaryTree() {
	//     1
	//    / \
	//   2   3
	//  /
	// 4
	t := NewBinaryTree(&BinaryTreeNode[int]{
		Value: 1,
		Left:  &BinaryTreeNode[int]{Value: 2, Left: &BinaryTreeNode[int]{Value: 4}},
		Right: &BinaryTreeNode[int]{Value: 3},
	})
	fmt.Println(t, t.Len(), t.Height())
	// Output: [[1] [2 3] [4]] 4 3
}

func ExampleBinaryTree() {
	var t BinaryTree[string] // the zero value is an empty tree
	fmt.Println(t.Len(), t.String())

	t.Root = &BinaryTreeNode[string]{Value: "root"}
	t.Root.Right = &BinaryTreeNode[string]{Value: "right"}
	fmt.Println(t.Len(), t.String())
	// Output:
	// 0 []
	// 2 [[root] [right]]
}

func ExampleBinaryTree_InOrder() {
	// A binary search tree:
	//     4
	//    / \
	//   2   6
	//  / \
	// 1   3
	t := NewBinaryTree(&BinaryTreeNode[int]{
		Value: 4,
		Left: &BinaryTreeNode[int]{
			Value: 2,
			Left:  &BinaryTreeNode[int]{Value: 1},
			Right: &BinaryTreeNode[int]{Value: 3},
		},
		Right: &BinaryTreeNode[int]{Value: 6},
	})
	fmt.Println(slices.Collect(t.InOrder()))
	// Output: [1 2 3 4 6]
}

func ExampleBinaryTree_PreOrder() {
	t := NewBinaryTree(&BinaryTreeNode[int]{
		Value: 1,
		Left:  &BinaryTreeNode[int]{Value: 2, Right: &BinaryTreeNode[int]{Value: 4}},
		Right: &BinaryTreeNode[int]{Value: 3},
	})
	fmt.Println(slices.Collect(t.PreOrder()))
	// Output: [1 2 4 3]
}

func ExampleBinaryTree_PostOrder() {
	t := NewBinaryTree(&BinaryTreeNode[int]{
		Value: 1,
		Left:  &BinaryTreeNode[int]{Value: 2, Right: &BinaryTreeNode[int]{Value: 4}},
		Right: &BinaryTreeNode[int]{Value: 3},
	})
	fmt.Println(slices.Collect(t.PostOrder()))
	// Output: [4 2 3 1]
}

func ExampleBinaryTree_LevelOrder() {
	t := NewBinaryTree(&BinaryTreeNode[int]{
		Value: 1,
		Left:  &BinaryTreeNode[int]{Value: 2, Right: &BinaryTreeNode[int]{Value: 4}},
		Right: &BinaryTreeNode[int]{Value: 3},
	})
	for level := range t.LevelOrder() {
		fmt.Println(level)
	}
	// Output:
	// [1]
	// [2 3]
	// [4]
}

func ExampleBinaryTree_Height() {
	t := NewBinaryTree(&BinaryTreeNode[int]{Value: 1})
	fmt.Println(t.Height())
	t.Root.Left = &BinaryTreeNode[int]{Value: 2} // nodes can change at any time
	fmt.Println(t.Height())
	t.Clear()
	fmt.Println(t.Height())
	// Output:
	// 1
	// 2
	// 0
}

func ExampleNewNaryTree() {
	//      1
	//    / | \
	//   3  2  4
	//  / \
	// 5   6
	t := NewNaryTree(&NaryTreeNode[int]{Value: 1, Children: []*NaryTreeNode[int]{
		{Value: 3, Children: []*NaryTreeNode[int]{{Value: 5}, {Value: 6}}},
		{Value: 2},
		{Value: 4},
	}})
	fmt.Println(t, t.Len(), t.Height())
	// Output: [[1] [3 2 4] [5 6]] 6 3
}

func ExampleNaryTree_PreOrder() {
	t := NewNaryTree(&NaryTreeNode[string]{Value: "a", Children: []*NaryTreeNode[string]{
		{Value: "b", Children: []*NaryTreeNode[string]{{Value: "d"}}},
		{Value: "c"},
	}})
	fmt.Println(slices.Collect(t.PreOrder()))
	// Output: [a b d c]
}

func ExampleNaryTree_PostOrder() {
	t := NewNaryTree(&NaryTreeNode[string]{Value: "a", Children: []*NaryTreeNode[string]{
		{Value: "b", Children: []*NaryTreeNode[string]{{Value: "d"}}},
		{Value: "c"},
	}})
	fmt.Println(slices.Collect(t.PostOrder()))
	// Output: [d b c a]
}

func ExampleNaryTree_LevelOrder() {
	t := NewNaryTree(&NaryTreeNode[string]{Value: "a", Children: []*NaryTreeNode[string]{
		{Value: "b", Children: []*NaryTreeNode[string]{{Value: "d"}}},
		{Value: "c"},
	}})
	for level := range t.LevelOrder() {
		fmt.Println(level)
		break // walks stop cleanly
	}
	// Output: [a]
}

func ExampleNaryTree_Len() {
	var t NaryTree[int]
	t.Root = &NaryTreeNode[int]{Value: 1}
	t.Root.Children = append(t.Root.Children, &NaryTreeNode[int]{Value: 2}, nil, &NaryTreeNode[int]{Value: 3})
	fmt.Println(t.Len(), t.String()) // nil children are skipped
	// Output: 3 [[1] [2 3]]
}
