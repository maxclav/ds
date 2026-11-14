package trie

import "fmt"

func ExampleNewArrayTrie() {
	t := NewArrayTrie("apple", "app", "bat")
	fmt.Println(t.Search("app"), t.Search("ap"), t.StartsWith("ap"))
	fmt.Println(t)
	// Output:
	// true false true
	// [app apple bat]
}

func ExampleArrayTrie_Delete() {
	var t ArrayTrie
	t.Insert("car")
	t.Insert("card")
	fmt.Println(t.Delete("car"), t.Delete("ca"), t.Len())
	fmt.Println(t.StartsWith("car"), t.Search("card"))
	// Output:
	// true false 1
	// true true
}

func ExampleNewRadixTree() {
	t := NewRadixTree("romane", "romanus", "romulus", "rubens")
	fmt.Println(t.Len(), t.StartsWith("rom"))
	// Output: 4 true
}

func ExampleRadixTree_WithPrefix() {
	t := NewRadixTree("romane", "romanus", "romulus", "rubens")
	for w := range t.WithPrefix("roma") {
		fmt.Println(w)
	}
	// Output:
	// romane
	// romanus
}

func ExampleNewTernarySearchTree() {
	t := NewTernarySearchTree("she", "sells", "sea", "shells", "")
	fmt.Println(t)
	// Output: [ sea sells she shells]
}

func ExampleTernarySearchTree_All() {
	var t TernarySearchTree
	for _, w := range []string{"by", "the", "sea", "shore"} {
		t.Insert(w)
	}
	for w := range t.All() {
		fmt.Println(w)
	}
	// Output:
	// by
	// sea
	// shore
	// the
}
