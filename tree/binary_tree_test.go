package tree

import (
	"fmt"
	"math/rand/v2"
	"runtime/debug"
	"slices"
	"testing"
)

// bn is shorthand for building binary trees by hand in tests.
func bn(v int, left, right *BinaryTreeNode[int]) *BinaryTreeNode[int] {
	return &BinaryTreeNode[int]{Value: v, Left: left, Right: right}
}

// buildBinary turns a reference tree with at most two children per node into
// a BinaryTree: a first child goes Left, a second one Right. It is iterative
// so it can build a 100000-node chain.
func buildBinary(r *refNode) *BinaryTree[int] {
	if r == nil {
		return NewBinaryTree[int](nil)
	}
	type pair struct {
		ref  *refNode
		node *BinaryTreeNode[int]
	}
	root := bn(r.value, nil, nil)
	todo := []pair{{r, root}}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for i, c := range p.ref.children {
			n := bn(c.value, nil, nil)
			if i == 0 {
				p.node.Left = n
			} else {
				p.node.Right = n
			}
			todo = append(todo, pair{c, n})
		}
	}
	return NewBinaryTree(root)
}

func TestBinaryTree(t *testing.T) {
	testTree(t, 2, func(r *refNode) Tree[int] { return buildBinary(r) })
}

func TestBinaryTreeZeroValue(t *testing.T) {
	var tr BinaryTree[int]
	checkTree(t, &tr, nil)
	if got := take(tr.InOrder(), 10); len(got) != 0 {
		t.Fatalf("InOrder() of the zero value = %v, want nothing", got)
	}
	tr.Root = bn(1, nil, nil)
	checkTree(t, &tr, ref(1))
	checkTree(t, NewBinaryTree[int](nil), nil)
}

func TestBinaryTreeTraversals(t *testing.T) {
	tests := []struct {
		name          string
		root          *BinaryTreeNode[int]
		pre, in, post []int
		levels        [][]int
	}{
		{"Empty", nil, nil, nil, nil, nil},
		{"Leaf", bn(1, nil, nil), []int{1}, []int{1}, []int{1}, [][]int{{1}}},
		{
			"LeftOnly", bn(1, bn(2, nil, nil), nil),
			[]int{1, 2}, []int{2, 1}, []int{2, 1}, [][]int{{1}, {2}},
		},
		{
			"RightOnly", bn(1, nil, bn(2, nil, nil)),
			[]int{1, 2}, []int{1, 2}, []int{2, 1}, [][]int{{1}, {2}},
		},
		{
			"Perfect", bn(1, bn(2, bn(4, nil, nil), bn(5, nil, nil)), bn(3, bn(6, nil, nil), bn(7, nil, nil))),
			[]int{1, 2, 4, 5, 3, 6, 7}, []int{4, 2, 5, 1, 6, 3, 7}, []int{4, 5, 2, 6, 7, 3, 1},
			[][]int{{1}, {2, 3}, {4, 5, 6, 7}},
		},
		{
			// LeetCode 94: root = [1,null,2,3].
			"RightThenLeft", bn(1, nil, bn(2, bn(3, nil, nil), nil)),
			[]int{1, 2, 3}, []int{1, 3, 2}, []int{3, 2, 1}, [][]int{{1}, {2}, {3}},
		},
		{
			"Zigzag", bn(1, bn(2, nil, bn(3, bn(4, nil, nil), nil)), nil),
			[]int{1, 2, 3, 4}, []int{2, 4, 3, 1}, []int{4, 3, 2, 1}, [][]int{{1}, {2}, {3}, {4}},
		},
		{
			"GapsInLevels", bn(1, bn(2, nil, bn(4, nil, nil)), bn(3, bn(5, nil, nil), nil)),
			[]int{1, 2, 4, 3, 5}, []int{2, 4, 1, 5, 3}, []int{4, 2, 5, 3, 1}, [][]int{{1}, {2, 3}, {4, 5}},
		},
		{
			"Duplicates", bn(5, bn(5, nil, nil), bn(5, nil, nil)),
			[]int{5, 5, 5}, []int{5, 5, 5}, []int{5, 5, 5}, [][]int{{5}, {5, 5}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewBinaryTree(tt.root)
			if got := tr.Len(); got != len(tt.pre) {
				t.Errorf("Len() = %d, want %d", got, len(tt.pre))
			}
			if got := tr.Height(); got != len(tt.levels) {
				t.Errorf("Height() = %d, want %d", got, len(tt.levels))
			}
			if got := slices.Collect(tr.PreOrder()); !slices.Equal(got, tt.pre) {
				t.Errorf("PreOrder() = %v, want %v", got, tt.pre)
			}
			if got := slices.Collect(tr.InOrder()); !slices.Equal(got, tt.in) {
				t.Errorf("InOrder() = %v, want %v", got, tt.in)
			}
			if got := slices.Collect(tr.PostOrder()); !slices.Equal(got, tt.post) {
				t.Errorf("PostOrder() = %v, want %v", got, tt.post)
			}
			if got := slices.Collect(tr.LevelOrder()); !slices.EqualFunc(got, tt.levels, slices.Equal[[]int]) {
				t.Errorf("LevelOrder() = %v, want %v", got, tt.levels)
			}
			if got, want := tr.String(), fmt.Sprint(tt.levels); got != want {
				t.Errorf("String() = %q, want %q", got, want)
			}
			for k := range len(tt.in) + 1 {
				if got := take(tr.InOrder(), k); !slices.Equal(got, tt.in[:k]) {
					t.Errorf("InOrder() broken after %d = %v, want %v", k, got, tt.in[:k])
				}
				if got := take(tr.PostOrder(), k); !slices.Equal(got, tt.post[:k]) {
					t.Errorf("PostOrder() broken after %d = %v, want %v", k, got, tt.post[:k])
				}
			}
			checkInvariants(t, tr)
		})
	}
}

func TestBinaryTreeNodesCanChange(t *testing.T) {
	tr := NewBinaryTree(bn(1, nil, nil))
	tr.Root.Left = bn(2, nil, bn(3, nil, nil))
	if tr.Len() != 3 || tr.Height() != 3 {
		t.Fatalf("after growing: Len() = %d, Height() = %d, want 3 and 3", tr.Len(), tr.Height())
	}
	tr.Root.Left.Right = nil
	tr.Root.Value = 9
	if got, want := tr.String(), "[[9] [2]]"; got != want {
		t.Fatalf("after pruning: String() = %q, want %q", got, want)
	}
	tr.Clear()
	if tr.Root != nil || tr.Len() != 0 {
		t.Fatalf("after Clear: Root = %v, Len() = %d", tr.Root, tr.Len())
	}
	tr.Root = bn(4, nil, bn(5, nil, nil))
	if got, want := slices.Collect(tr.InOrder()), []int{4, 5}; !slices.Equal(got, want) {
		t.Fatalf("reused after Clear: InOrder() = %v, want %v", got, want)
	}
}

func TestBinaryTreeDeep(t *testing.T) {
	// A 1MB stack cap makes a recursive walk of these chains crash the test.
	defer debug.SetMaxStack(debug.SetMaxStack(1 << 20))
	const n = 100_000
	up := make([]int, n)
	for i := range up {
		up[i] = i
	}
	down := slices.Clone(up)
	slices.Reverse(down)
	// chain returns the nodes 0 to n-1, each the left (or right) child of the
	// one before.
	chain := func(right bool) *BinaryTreeNode[int] {
		var root *BinaryTreeNode[int]
		for i := n - 1; i >= 0; i-- {
			if right {
				root = bn(i, nil, root)
			} else {
				root = bn(i, root, nil)
			}
		}
		return root
	}
	tests := []struct {
		name          string
		root          *BinaryTreeNode[int]
		pre, in, post []int
	}{
		{"LeftChain", chain(false), up, down, down},
		{"RightChain", chain(true), up, up, down},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewBinaryTree(tt.root)
			if tr.Len() != n || tr.Height() != n {
				t.Fatalf("Len() = %d, Height() = %d, want %d and %d", tr.Len(), tr.Height(), n, n)
			}
			if !slices.Equal(slices.Collect(tr.PreOrder()), tt.pre) {
				t.Error("PreOrder() is wrong")
			}
			if !slices.Equal(slices.Collect(tr.InOrder()), tt.in) {
				t.Error("InOrder() is wrong")
			}
			if !slices.Equal(slices.Collect(tr.PostOrder()), tt.post) {
				t.Error("PostOrder() is wrong")
			}
			if got := take(tr.InOrder(), 2); !slices.Equal(got, tt.in[:2]) {
				t.Errorf("InOrder() broken after 2 = %v, want %v", got, tt.in[:2])
			}
		})
	}
}

// TestBinaryTreeInOrderOfBST builds a binary search tree by hand and checks
// that InOrder yields its keys sorted, against slices.Sorted.
func TestBinaryTreeInOrderOfBST(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var tr BinaryTree[int]
	var keys []int
	for i := range 2000 {
		k := r.IntN(500)
		keys = append(keys, k)
		link := &tr.Root
		for *link != nil {
			if k < (*link).Value {
				link = &(*link).Left
			} else {
				link = &(*link).Right
			}
		}
		*link = bn(k, nil, nil)
		if i%100 == 0 {
			if got, want := slices.Collect(tr.InOrder()), slices.Sorted(slices.Values(keys)); !slices.Equal(got, want) {
				t.Fatalf("after %d inserts: InOrder() = %v, want %v", i+1, got, want)
			}
			checkInvariants(t, &tr)
		}
	}
}

// The operations of binaryHarness.step.
const (
	binaryAddLeft  = iota // add a fresh node as the root, or as a left child
	binaryAddRight        // add a fresh node as the root, or as a right child
	binaryDetach          // drop a child subtree
	binarySetValue        // change a node's value in place
	binaryClear           // Clear the tree
	binaryOps
)

// binaryHarness applies the same operations to a BinaryTree built by hand
// and to a reference model that keeps the shape in plain slices: node i has
// value[i] and children left[i] and right[i], -1 meaning none.
type binaryHarness struct {
	tree               BinaryTree[int]
	nodes              []*BinaryTreeNode[int] // every node made, attached or not
	root               int
	value, left, right []int
}

func newBinaryHarness() *binaryHarness {
	return &binaryHarness{root: -1}
}

// step applies operation op to node p, picked by a among the nodes in the
// tree (p is -1 when the tree is empty); b is a value or a side.
func (h *binaryHarness) step(op, a, b int) {
	live := h.live(h.root, nil)
	p := -1
	if len(live) > 0 {
		p = live[a%len(live)]
	}
	switch op % binaryOps {
	case binaryAddLeft, binaryAddRight:
		i := len(h.nodes)
		h.nodes = append(h.nodes, bn(b, nil, nil))
		h.value = append(h.value, b)
		h.left = append(h.left, -1)
		h.right = append(h.right, -1)
		// Walk down that side to a free slot, so an add never drops nodes.
		switch {
		case p < 0:
			h.root, h.tree.Root = i, h.nodes[i]
		case op%binaryOps == binaryAddLeft:
			for h.left[p] >= 0 {
				p = h.left[p]
			}
			h.nodes[p].Left, h.left[p] = h.nodes[i], i
		default:
			for h.right[p] >= 0 {
				p = h.right[p]
			}
			h.nodes[p].Right, h.right[p] = h.nodes[i], i
		}
	case binaryDetach:
		switch {
		case p < 0:
		case b%2 == 0:
			h.nodes[p].Left, h.left[p] = nil, -1
		default:
			h.nodes[p].Right, h.right[p] = nil, -1
		}
	case binarySetValue:
		if p >= 0 {
			h.nodes[p].Value, h.value[p] = b, b
		}
	case binaryClear:
		h.tree.Clear()
		h.root = -1
	}
}

// live appends the model nodes of the subtree rooted at i, in pre-order.
func (h *binaryHarness) live(i int, out []int) []int {
	if i < 0 {
		return out
	}
	out = append(out, i)
	out = h.live(h.left[i], out)
	return h.live(h.right[i], out)
}

// ref returns the model subtree rooted at node i as a reference tree.
func (h *binaryHarness) ref(i int) *refNode {
	if i < 0 {
		return nil
	}
	r := ref(h.value[i])
	for _, c := range []int{h.left[i], h.right[i]} {
		if c >= 0 {
			r.children = append(r.children, h.ref(c))
		}
	}
	return r
}

// inOrder appends the in-order values of the model subtree rooted at i.
func (h *binaryHarness) inOrder(i int, out []int) []int {
	if i < 0 {
		return out
	}
	out = h.inOrder(h.left[i], out)
	out = append(out, h.value[i])
	return h.inOrder(h.right[i], out)
}

// check compares the tree with the model.
func (h *binaryHarness) check(t *testing.T) {
	t.Helper()
	checkTree(t, &h.tree, h.ref(h.root))
	in := h.inOrder(h.root, nil)
	if got := slices.Collect(h.tree.InOrder()); !slices.Equal(got, in) {
		t.Fatalf("InOrder() = %v, want %v", got, in)
	}
	if k := len(in) / 2; k < len(in) {
		if got := take(h.tree.InOrder(), k); !slices.Equal(got, in[:k]) {
			t.Fatalf("InOrder() broken after %d = %v, want %v", k, got, in[:k])
		}
	}
}

func TestBinaryTreeRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	h := newBinaryHarness()
	// Adds outweigh detaches and Clear is rare, so the tree grows.
	mix := []int{binaryAddLeft, binaryAddLeft, binaryAddRight, binaryAddRight, binaryDetach, binarySetValue}
	largest := 0
	for range 2000 {
		op := mix[r.IntN(len(mix))]
		if r.IntN(500) == 0 {
			op = binaryClear
		}
		h.step(op, r.IntN(1<<20), r.IntN(100))
		h.check(t)
		largest = max(largest, h.tree.Len())
	}
	t.Logf("largest tree: %d nodes", largest)
	if largest < 100 {
		t.Fatalf("largest tree has %d nodes: the operation mix no longer grows trees", largest)
	}
}
