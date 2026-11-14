package searchtree

import (
	"cmp"
	"fmt"
	"strings"
)

func ExampleNewBST() {
	tree := NewBST[int, string]()
	tree.Insert(2, "two")
	tree.Insert(1, "one")
	tree.Insert(3, "three")
	fmt.Println(tree)
	fmt.Println(tree.Search(2))
	fmt.Println(tree.Search(4))
	// Output:
	// map[1:one 2:two 3:three]
	// two true
	//  false
}

func ExampleNewAVLTree() {
	tree := NewAVLTree[int, int]()
	for k := 1; k <= 7; k++ {
		tree.Insert(k, k*k) // sorted input stays balanced
	}
	fmt.Println(tree.Len(), tree)
	// Output: 7 map[1:1 2:4 3:9 4:16 5:25 6:36 7:49]
}

func ExampleNewAVLTreeFunc() {
	// Order strings without regard to case.
	tree := NewAVLTreeFunc[string, int](func(a, b string) int {
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	tree.Insert("banana", 1)
	tree.Insert("Apple", 2)
	tree.Insert("cherry", 3)
	tree.Insert("BANANA", 4) // same key as "banana": replaces its value
	fmt.Println(tree)
	// Output: map[Apple:2 banana:4 cherry:3]
}

func ExampleNewRedBlackTree() {
	tree := NewRedBlackTree[string, int]()
	tree.Insert("b", 2)
	tree.Insert("a", 1)
	tree.Insert("c", 3)
	tree.Delete("b")
	fmt.Println(tree)
	// Output: map[a:1 c:3]
}

func ExampleRedBlackTree_Floor() {
	tree := NewRedBlackTree[int, string]()
	for _, k := range []int{10, 20, 30} {
		tree.Insert(k, fmt.Sprint("v", k))
	}
	fmt.Println(tree.Floor(25))
	fmt.Println(tree.Ceiling(25))
	fmt.Println(tree.Floor(5))
	// Output:
	// 20 v20 true
	// 30 v30 true
	// 0  false
}

func ExampleRedBlackTree_Rank() {
	tree := NewRedBlackTree[int, string]()
	for _, k := range []int{10, 20, 30, 40} {
		tree.Insert(k, "")
	}
	fmt.Println(tree.Rank(10), tree.Rank(25), tree.Rank(99))
	// Output: 0 2 4
}

func ExampleRedBlackTree_Select() {
	tree := NewRedBlackTree[string, int]()
	for i, k := range []string{"d", "a", "c", "b"} {
		tree.Insert(k, i)
	}
	k, _, _ := tree.Select(2) // the third smallest key
	fmt.Println(k)
	// Output: c
}

func ExampleNewSplayTree() {
	tree := NewSplayTree[int, string]()
	for k := range 5 {
		tree.Insert(k, fmt.Sprint(k))
	}
	// Reads splay the key they reach to the root, so repeated lookups of
	// the same key are cheap.
	for range 3 {
		tree.Search(1)
	}
	fmt.Println(tree.Min())
	fmt.Println(tree)
	// Output:
	// 0 0 true
	// map[0:0 1:1 2:2 3:3 4:4]
}

func ExampleNewTreap() {
	tree := NewTreap[int, string]()
	for k := range 10 {
		tree.Insert(k, fmt.Sprint(k))
	}
	for k := 0; k < 10; k += 3 {
		tree.Delete(k)
	}
	fmt.Println(tree.Len(), tree)
	// Output: 6 map[1:1 2:2 4:4 5:5 7:7 8:8]
}

func ExampleNewBTree() {
	tree := NewBTree[int, string](2) // a 2-3-4 tree
	for k := 1; k <= 10; k++ {
		tree.Insert(k, fmt.Sprint(k))
	}
	for k, v := range tree.All() {
		if k > 4 {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Output: 1 2 3 4
}

func ExampleNewBPlusTree() {
	tree := NewBPlusTree[int, string](4)
	for k := 10; k <= 100; k += 10 {
		tree.Insert(k, fmt.Sprint("v", k))
	}
	// A range scan over [35, 70]: All walks the linked leaves in key order,
	// so skip to the start of the range and stop after its end.
	for k, v := range tree.All() {
		if k < 35 {
			continue
		}
		if k > 70 {
			break
		}
		fmt.Println(k, v)
	}
	// Output:
	// 40 v40
	// 50 v50
	// 60 v60
	// 70 v70
}

func ExampleBPlusTree_Backward() {
	tree := NewBPlusTree[string, int](3)
	for i, k := range []string{"a", "b", "c", "d"} {
		tree.Insert(k, i)
	}
	for k, v := range tree.Backward() {
		fmt.Print(k, v, " ")
	}
	fmt.Println()
	// Output: d3 c2 b1 a0
}
