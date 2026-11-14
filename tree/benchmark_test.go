package tree

import "testing"

const benchNodes = 1 << 12

// benchBinaryTree returns a complete binary tree of benchNodes nodes, laid
// out like a binary heap: node i has children 2i+1 and 2i+2.
func benchBinaryTree() *BinaryTree[int] {
	nodes := make([]*BinaryTreeNode[int], benchNodes)
	for i := range nodes {
		nodes[i] = &BinaryTreeNode[int]{Value: i}
		if i == 0 {
			continue
		}
		if p := nodes[(i-1)/2]; i%2 == 1 {
			p.Left = nodes[i]
		} else {
			p.Right = nodes[i]
		}
	}
	return NewBinaryTree(nodes[0])
}

// benchNaryTree returns a complete 4-ary tree of benchNodes nodes: node i has
// children 4i+1 to 4i+4.
func benchNaryTree() *NaryTree[int] {
	nodes := make([]*NaryTreeNode[int], benchNodes)
	for i := range nodes {
		nodes[i] = &NaryTreeNode[int]{Value: i}
		if i > 0 {
			p := nodes[(i-1)/4]
			p.Children = append(p.Children, nodes[i])
		}
	}
	return NewNaryTree(nodes[0])
}

// benchTree benchmarks the Tree methods of tr.
func benchTree(b *testing.B, tr Tree[int]) {
	b.Run("Len", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			tr.Len()
		}
	})
	b.Run("Height", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			tr.Height()
		}
	})
	b.Run("PreOrder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for range tr.PreOrder() {
			}
		}
	})
	b.Run("PostOrder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for range tr.PostOrder() {
			}
		}
	})
	b.Run("LevelOrder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for range tr.LevelOrder() {
			}
		}
	})
	b.Run("String", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = tr.String()
		}
	})
}

func BenchmarkBinaryTree(b *testing.B) {
	tr := benchBinaryTree()
	benchTree(b, tr)
	b.Run("InOrder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for range tr.InOrder() {
			}
		}
	})
}

func BenchmarkNaryTree(b *testing.B) {
	benchTree(b, benchNaryTree())
}
