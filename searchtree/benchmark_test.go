package searchtree

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

var benchTrees = []struct {
	name string
	new  func() SearchTree[int, int]
}{
	{"BST", func() SearchTree[int, int] { return NewBST[int, int]() }},
	{"AVLTree", func() SearchTree[int, int] { return NewAVLTree[int, int]() }},
	{"RedBlackTree", func() SearchTree[int, int] { return NewRedBlackTree[int, int]() }},
	{"SplayTree", func() SearchTree[int, int] { return NewSplayTree[int, int]() }},
	{"Treap", func() SearchTree[int, int] { return NewTreap[int, int]() }},
	{"BTree/t=2", func() SearchTree[int, int] { return NewBTree[int, int](2) }},
	{"BTree/t=32", func() SearchTree[int, int] { return NewBTree[int, int](32) }},
	{"BPlusTree/m=4", func() SearchTree[int, int] { return NewBPlusTree[int, int](4) }},
	{"BPlusTree/m=64", func() SearchTree[int, int] { return NewBPlusTree[int, int](64) }},
}

// benchKeys returns 0 to benchSize-1 in a fixed random order, so the plain
// BST stays shallow and every run sees the same input.
func benchKeys() []int {
	return rand.New(rand.NewPCG(1, 2)).Perm(benchSize)
}

func filled(newTree func() SearchTree[int, int], keys []int) SearchTree[int, int] {
	tree := newTree()
	for _, k := range keys {
		tree.Insert(k, k)
	}
	return tree
}

// BenchmarkInsert measures building a tree of benchSize random keys.
func BenchmarkInsert(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				filled(bt.new, keys)
			}
		})
	}
}

func BenchmarkSearch(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				tree.Search(keys[i%benchSize])
				i++
			}
		})
	}
}

// BenchmarkDeleteInsert deletes a key and puts it back, so the size stays
// at benchSize.
func BenchmarkDeleteInsert(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := keys[i%benchSize]
				tree.Delete(k)
				tree.Insert(k, k)
				i++
			}
		})
	}
}

func BenchmarkFloor(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				tree.Floor(keys[i%benchSize])
				i++
			}
		})
	}
}

func BenchmarkRank(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				tree.Rank(keys[i%benchSize])
				i++
			}
		})
	}
}

func BenchmarkSelect(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				tree.Select(keys[i%benchSize])
				i++
			}
		})
	}
}

// BenchmarkAll walks every entry in key order.
func BenchmarkAll(b *testing.B) {
	keys := benchKeys()
	for _, bt := range benchTrees {
		b.Run(bt.name, func(b *testing.B) {
			tree := filled(bt.new, keys)
			b.ReportAllocs()
			for b.Loop() {
				for range tree.All() {
				}
			}
		})
	}
}
