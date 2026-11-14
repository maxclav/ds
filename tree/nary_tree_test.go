package tree

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// nn is shorthand for building N-ary trees by hand in tests.
func nn(v int, children ...*NaryTreeNode[int]) *NaryTreeNode[int] {
	return &NaryTreeNode[int]{Value: v, Children: children}
}

// buildNary turns a reference tree into a NaryTree. It is iterative so it can
// build a 100000-node chain.
func buildNary(r *refNode) *NaryTree[int] {
	if r == nil {
		return NewNaryTree[int](nil)
	}
	type pair struct {
		ref  *refNode
		node *NaryTreeNode[int]
	}
	root := nn(r.value)
	todo := []pair{{r, root}}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, c := range p.ref.children {
			n := nn(c.value)
			p.node.Children = append(p.node.Children, n)
			todo = append(todo, pair{c, n})
		}
	}
	return NewNaryTree(root)
}

func TestNaryTree(t *testing.T) {
	testTree(t, 5, func(r *refNode) Tree[int] { return buildNary(r) })
}

func TestNaryTreeZeroValue(t *testing.T) {
	var tr NaryTree[int]
	checkTree(t, &tr, nil)
	tr.Root = nn(1)
	checkTree(t, &tr, ref(1))
	checkTree(t, NewNaryTree[int](nil), nil)
}

func TestNaryTreeTraversals(t *testing.T) {
	tests := []struct {
		name      string
		root      *NaryTreeNode[int]
		pre, post []int
		levels    [][]int
	}{
		{"Empty", nil, nil, nil, nil},
		{"Leaf", nn(1), []int{1}, []int{1}, [][]int{{1}}},
		{"EmptyChildren", &NaryTreeNode[int]{Value: 1, Children: []*NaryTreeNode[int]{}}, []int{1}, []int{1}, [][]int{{1}}},
		{"OnlyNilChildren", nn(1, nil, nil), []int{1}, []int{1}, [][]int{{1}}},
		{
			"NilChildrenSkipped", nn(1, nil, nn(2), nil, nn(3, nil), nil),
			[]int{1, 2, 3}, []int{2, 3, 1}, [][]int{{1}, {2, 3}},
		},
		{
			// LeetCode 429: root = [1,null,3,2,4,null,5,6].
			"LeetCode", nn(1, nn(3, nn(5), nn(6)), nn(2), nn(4)),
			[]int{1, 3, 5, 6, 2, 4}, []int{5, 6, 3, 2, 4, 1}, [][]int{{1}, {3, 2, 4}, {5, 6}},
		},
		{
			"Uneven", nn(1, nn(2), nn(3, nn(6, nn(9))), nn(4, nn(7), nn(8)), nn(5)),
			[]int{1, 2, 3, 6, 9, 4, 7, 8, 5}, []int{2, 9, 6, 3, 7, 8, 4, 5, 1},
			[][]int{{1}, {2, 3, 4, 5}, {6, 7, 8}, {9}},
		},
		{
			"Duplicates", nn(5, nn(5), nn(5, nn(5))),
			[]int{5, 5, 5, 5}, []int{5, 5, 5, 5}, [][]int{{5}, {5, 5}, {5}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewNaryTree(tt.root)
			if got := tr.Len(); got != len(tt.pre) {
				t.Errorf("Len() = %d, want %d", got, len(tt.pre))
			}
			if got := tr.Height(); got != len(tt.levels) {
				t.Errorf("Height() = %d, want %d", got, len(tt.levels))
			}
			if got := slices.Collect(tr.PreOrder()); !slices.Equal(got, tt.pre) {
				t.Errorf("PreOrder() = %v, want %v", got, tt.pre)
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
			for k := range len(tt.pre) + 1 {
				if got := take(tr.PreOrder(), k); !slices.Equal(got, tt.pre[:k]) {
					t.Errorf("PreOrder() broken after %d = %v, want %v", k, got, tt.pre[:k])
				}
				if got := take(tr.PostOrder(), k); !slices.Equal(got, tt.post[:k]) {
					t.Errorf("PostOrder() broken after %d = %v, want %v", k, got, tt.post[:k])
				}
			}
			checkInvariants(t, tr)
		})
	}
}

func TestNaryTreeNodesCanChange(t *testing.T) {
	tr := NewNaryTree(nn(1))
	tr.Root.Children = append(tr.Root.Children, nn(2, nn(4)), nn(3))
	if tr.Len() != 4 || tr.Height() != 3 {
		t.Fatalf("after growing: Len() = %d, Height() = %d, want 4 and 3", tr.Len(), tr.Height())
	}
	tr.Root.Children[0] = nil
	tr.Root.Value = 9
	if got, want := tr.String(), "[[9] [3]]"; got != want {
		t.Fatalf("after pruning: String() = %q, want %q", got, want)
	}
	tr.Clear()
	if tr.Root != nil || tr.Len() != 0 {
		t.Fatalf("after Clear: Root = %v, Len() = %d", tr.Root, tr.Len())
	}
	tr.Root = nn(4, nn(5))
	if got, want := slices.Collect(tr.PostOrder()), []int{5, 4}; !slices.Equal(got, want) {
		t.Fatalf("reused after Clear: PostOrder() = %v, want %v", got, want)
	}
}

func TestNaryTreeWide(t *testing.T) {
	const n = 100_000
	root := nn(-1)
	children := make([]int, n)
	for i := range n {
		root.Children = append(root.Children, nn(i))
		children[i] = i
	}
	tr := NewNaryTree(root)
	if tr.Len() != n+1 || tr.Height() != 2 {
		t.Fatalf("Len() = %d, Height() = %d, want %d and 2", tr.Len(), tr.Height(), n+1)
	}
	if got := slices.Collect(tr.PreOrder()); got[0] != -1 || !slices.Equal(got[1:], children) {
		t.Fatal("PreOrder() is not the root then its children")
	}
	if got := slices.Collect(tr.PostOrder()); got[n] != -1 || !slices.Equal(got[:n], children) {
		t.Fatal("PostOrder() is not the children then the root")
	}
	if got := slices.Collect(tr.LevelOrder()); len(got) != 2 || !slices.Equal(got[1], children) {
		t.Fatal("LevelOrder() is not the root then its children")
	}
}

// The operations of naryHarness.step.
const (
	naryAddChild    = iota // add a fresh node as the root, or as a last child
	naryAddNil             // append a nil child, which the walks skip
	naryRemoveChild        // remove a child entry, nil or not
	narySetValue           // change a node's value in place
	naryClear              // Clear the tree
	naryOps
)

// naryHarness applies the same operations to a NaryTree built by hand and to
// a reference model that keeps the shape in plain slices: node i has value[i]
// and the children children[i], mirroring Children with -1 for nil.
type naryHarness struct {
	tree     NaryTree[int]
	nodes    []*NaryTreeNode[int] // every node made, attached or not
	root     int
	value    []int
	children [][]int
}

func newNaryHarness() *naryHarness {
	return &naryHarness{root: -1}
}

// step applies operation op to node p, picked by a among the nodes in the
// tree (p is -1 when the tree is empty); b is a value or a child index.
func (h *naryHarness) step(op, a, b int) {
	live := h.live(h.root, nil)
	p := -1
	if len(live) > 0 {
		p = live[a%len(live)]
	}
	switch op % naryOps {
	case naryAddChild:
		i := len(h.nodes)
		h.nodes = append(h.nodes, nn(b))
		h.value = append(h.value, b)
		h.children = append(h.children, nil)
		if p < 0 {
			h.root, h.tree.Root = i, h.nodes[i]
			return
		}
		h.nodes[p].Children = append(h.nodes[p].Children, h.nodes[i])
		h.children[p] = append(h.children[p], i)
	case naryAddNil:
		if p >= 0 {
			h.nodes[p].Children = append(h.nodes[p].Children, nil)
			h.children[p] = append(h.children[p], -1)
		}
	case naryRemoveChild:
		if p >= 0 && len(h.children[p]) > 0 {
			j := b % len(h.children[p])
			h.nodes[p].Children = slices.Delete(h.nodes[p].Children, j, j+1)
			h.children[p] = slices.Delete(h.children[p], j, j+1)
		}
	case narySetValue:
		if p >= 0 {
			h.nodes[p].Value, h.value[p] = b, b
		}
	case naryClear:
		h.tree.Clear()
		h.root = -1
	}
}

// live appends the model nodes of the subtree rooted at i, in pre-order.
func (h *naryHarness) live(i int, out []int) []int {
	if i < 0 {
		return out
	}
	out = append(out, i)
	for _, c := range h.children[i] {
		out = h.live(c, out)
	}
	return out
}

// ref returns the model subtree rooted at node i as a reference tree.
func (h *naryHarness) ref(i int) *refNode {
	if i < 0 {
		return nil
	}
	r := ref(h.value[i])
	for _, c := range h.children[i] {
		if c >= 0 {
			r.children = append(r.children, h.ref(c))
		}
	}
	return r
}

// check compares the tree with the model.
func (h *naryHarness) check(t *testing.T) {
	t.Helper()
	checkTree(t, &h.tree, h.ref(h.root))
}

func TestNaryTreeRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	h := newNaryHarness()
	// Adds outweigh removals and Clear is rare, so the tree grows.
	mix := []int{naryAddChild, naryAddChild, naryAddChild, naryAddNil, naryRemoveChild, narySetValue}
	largest := 0
	for range 2000 {
		op := mix[r.IntN(len(mix))]
		if r.IntN(500) == 0 {
			op = naryClear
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
