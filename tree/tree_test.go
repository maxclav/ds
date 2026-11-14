package tree

import (
	"fmt"
	"iter"
	"math/rand/v2"
	"runtime/debug"
	"slices"
	"testing"
)

// refNode is the reference model: an ordered tree walked with plain
// recursion, independent of the iterative code under test.
type refNode struct {
	value    int
	children []*refNode
}

// ref is shorthand for building reference trees in tests.
func ref(v int, children ...*refNode) *refNode {
	return &refNode{value: v, children: children}
}

func (r *refNode) preOrder(out []int) []int {
	if r == nil {
		return out
	}
	out = append(out, r.value)
	for _, c := range r.children {
		out = c.preOrder(out)
	}
	return out
}

func (r *refNode) postOrder(out []int) []int {
	if r == nil {
		return out
	}
	for _, c := range r.children {
		out = c.postOrder(out)
	}
	return append(out, r.value)
}

// levels appends the values of the subtree rooted at r, found at the given
// depth, to the levels in out.
func (r *refNode) levels(depth int, out [][]int) [][]int {
	if r == nil {
		return out
	}
	if depth == len(out) {
		out = append(out, nil)
	}
	out[depth] = append(out[depth], r.value)
	for _, c := range r.children {
		out = c.levels(depth+1, out)
	}
	return out
}

// randomRef returns a random reference tree of n nodes with at most
// maxChildren children per node and small values (duplicates included).
func randomRef(r *rand.Rand, n, maxChildren int) *refNode {
	if n == 0 {
		return nil
	}
	root := ref(r.IntN(100))
	open := []*refNode{root} // nodes that can take another child
	for range n - 1 {
		i := r.IntN(len(open))
		p, c := open[i], ref(r.IntN(100))
		p.children = append(p.children, c)
		if len(p.children) == maxChildren {
			open[i] = open[len(open)-1]
			open = open[:len(open)-1]
		}
		open = append(open, c)
	}
	return root
}

// take collects the values of seq, breaking out of the loop once it holds k
// of them (so the iterator sees yield return false when it has more).
func take[T any](seq iter.Seq[T], k int) []T {
	out := []T{}
	for v := range seq {
		if len(out) == k {
			break
		}
		out = append(out, v)
	}
	return out
}

// checkTree compares every Tree method of tr with the reference tree want.
func checkTree(t *testing.T, tr Tree[int], want *refNode) {
	t.Helper()
	pre, post, levels := want.preOrder(nil), want.postOrder(nil), want.levels(0, nil)
	if got := tr.Len(); got != len(pre) {
		t.Fatalf("Len() = %d, want %d", got, len(pre))
	}
	if got := tr.Height(); got != len(levels) {
		t.Fatalf("Height() = %d, want %d", got, len(levels))
	}
	if got := slices.Collect(tr.PreOrder()); !slices.Equal(got, pre) {
		t.Fatalf("PreOrder() = %v, want %v", got, pre)
	}
	if got := slices.Collect(tr.PostOrder()); !slices.Equal(got, post) {
		t.Fatalf("PostOrder() = %v, want %v", got, post)
	}
	if got := slices.Collect(tr.LevelOrder()); !slices.EqualFunc(got, levels, slices.Equal[[]int]) {
		t.Fatalf("LevelOrder() = %v, want %v", got, levels)
	}
	if got, w := tr.String(), fmt.Sprint(levels); got != w {
		t.Fatalf("String() = %q, want %q", got, w)
	}
	n, h := len(pre), len(levels)
	for _, k := range []int{0, 1, n / 2, n - 1} {
		if k < 0 || k > n {
			continue
		}
		if got := take(tr.PreOrder(), k); !slices.Equal(got, pre[:k]) {
			t.Fatalf("PreOrder() broken after %d = %v, want %v", k, got, pre[:k])
		}
		if got := take(tr.PostOrder(), k); !slices.Equal(got, post[:k]) {
			t.Fatalf("PostOrder() broken after %d = %v, want %v", k, got, post[:k])
		}
	}
	for _, k := range []int{0, 1, h - 1} {
		if k < 0 || k > h {
			continue
		}
		if got := take(tr.LevelOrder(), k); !slices.EqualFunc(got, levels[:k], slices.Equal[[]int]) {
			t.Fatalf("LevelOrder() broken after %d = %v, want %v", k, got, levels[:k])
		}
	}
	checkInvariants(t, tr)
}

// checkInvariants checks that the walks of tr agree with each other: each
// visits Len values, the same multiset of them, the root first in pre-order,
// last in post-order and alone on the first level, and LevelOrder yields
// Height non-empty levels. It covers InOrder too when tr has it.
func checkInvariants(t *testing.T, tr Tree[int]) {
	t.Helper()
	n := tr.Len()
	pre := slices.Collect(tr.PreOrder())
	post := slices.Collect(tr.PostOrder())
	var flat []int
	h := 0
	for level := range tr.LevelOrder() {
		if len(level) == 0 {
			t.Fatalf("LevelOrder() yielded an empty level %d", h)
		}
		if h == 0 && len(level) != 1 {
			t.Fatalf("LevelOrder() first level = %v, want just the root", level)
		}
		flat = append(flat, level...)
		h++
	}
	if got := tr.Height(); got != h {
		t.Fatalf("Height() = %d, but LevelOrder() yielded %d levels", got, h)
	}
	if len(pre) != n || len(post) != n || len(flat) != n {
		t.Fatalf("Len() = %d, but the walks visit %d, %d and %d values", n, len(pre), len(post), len(flat))
	}
	if n > 0 && (pre[0] != flat[0] || post[n-1] != flat[0]) {
		t.Fatalf("root mismatch: pre-order starts with %d, post-order ends with %d, level order starts with %d", pre[0], post[n-1], flat[0])
	}
	walks := map[string][]int{"PostOrder": post, "LevelOrder": flat}
	if b, ok := tr.(interface{ InOrder() iter.Seq[int] }); ok {
		walks["InOrder"] = slices.Collect(b.InOrder())
	}
	want := slices.Sorted(slices.Values(pre))
	for name, vs := range walks {
		if got := slices.Sorted(slices.Values(vs)); !slices.Equal(got, want) {
			t.Fatalf("%s() visits %v, PreOrder() visits %v", name, got, want)
		}
	}
}

// testTree runs the Tree contract against trees made by build, which turns a
// reference tree into the implementation under test. maxChildren is the most
// children per node the implementation holds.
func testTree(t *testing.T, maxChildren int, build func(root *refNode) Tree[int]) {
	//     1
	//    / \
	//   2   3
	//  / \  |
	// 4   5 6
	sample := ref(1, ref(2, ref(4), ref(5)), ref(3, ref(6)))

	t.Run("Empty", func(t *testing.T) {
		tr := build(nil)
		checkTree(t, tr, nil)
		if tr.Len() != 0 || tr.Height() != 0 || tr.String() != "[]" {
			t.Fatalf("empty tree: Len() = %d, Height() = %d, String() = %q", tr.Len(), tr.Height(), tr.String())
		}
	})

	t.Run("Single", func(t *testing.T) {
		tr := build(ref(7))
		checkTree(t, tr, ref(7))
		if got := tr.String(); got != "[[7]]" {
			t.Fatalf("String() = %q, want %q", got, "[[7]]")
		}
	})

	t.Run("Sample", func(t *testing.T) {
		tr := build(sample)
		checkTree(t, tr, sample)
		// Spelled out, so the reference model is checked too.
		if got := tr.Len(); got != 6 {
			t.Errorf("Len() = %d, want 6", got)
		}
		if got := tr.Height(); got != 3 {
			t.Errorf("Height() = %d, want 3", got)
		}
		if got, want := slices.Collect(tr.PreOrder()), []int{1, 2, 4, 5, 3, 6}; !slices.Equal(got, want) {
			t.Errorf("PreOrder() = %v, want %v", got, want)
		}
		if got, want := slices.Collect(tr.PostOrder()), []int{4, 5, 2, 6, 3, 1}; !slices.Equal(got, want) {
			t.Errorf("PostOrder() = %v, want %v", got, want)
		}
		if got, want := tr.String(), "[[1] [2 3] [4 5 6]]"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		tr := build(sample)
		pre, post, levels := sample.preOrder(nil), sample.postOrder(nil), sample.levels(0, nil)
		for k := range len(pre) + 1 {
			if got := take(tr.PreOrder(), k); !slices.Equal(got, pre[:k]) {
				t.Errorf("PreOrder() broken after %d = %v, want %v", k, got, pre[:k])
			}
			if got := take(tr.PostOrder(), k); !slices.Equal(got, post[:k]) {
				t.Errorf("PostOrder() broken after %d = %v, want %v", k, got, post[:k])
			}
		}
		for k := range len(levels) + 1 {
			if got := take(tr.LevelOrder(), k); !slices.EqualFunc(got, levels[:k], slices.Equal[[]int]) {
				t.Errorf("LevelOrder() broken after %d = %v, want %v", k, got, levels[:k])
			}
		}
	})

	t.Run("LevelsAreFresh", func(t *testing.T) {
		tr := build(sample)
		first := slices.Collect(tr.LevelOrder())
		for _, level := range first {
			for i := range level {
				level[i] = -1
			}
		}
		checkTree(t, tr, sample)
		if second := slices.Collect(tr.LevelOrder()); &second[0][0] == &first[0][0] {
			t.Fatal("LevelOrder() reuses its slices between walks")
		}
	})

	t.Run("Clear", func(t *testing.T) {
		tr := build(sample)
		tr.Clear()
		checkTree(t, tr, nil)
		tr.Clear()
		checkTree(t, tr, nil)
	})

	t.Run("DeepChain", func(t *testing.T) {
		// Go stacks grow to 1GB, so cap them at 1MB: a recursive walk of this
		// chain overflows it and crashes the test, an iterative one does not.
		defer debug.SetMaxStack(debug.SetMaxStack(1 << 20))
		const n = 100_000
		root := ref(0)
		for i, last := 1, root; i < n; i++ {
			c := ref(i)
			last.children = []*refNode{c}
			last = c
		}
		tr := build(root)
		pre := make([]int, n)
		for i := range pre {
			pre[i] = i
		}
		post := slices.Clone(pre)
		slices.Reverse(post)
		if got := tr.Len(); got != n {
			t.Fatalf("Len() = %d, want %d", got, n)
		}
		if got := tr.Height(); got != n {
			t.Fatalf("Height() = %d, want %d", got, n)
		}
		if got := slices.Collect(tr.PreOrder()); !slices.Equal(got, pre) {
			t.Fatal("PreOrder() of a chain is not 0..n-1")
		}
		if got := slices.Collect(tr.PostOrder()); !slices.Equal(got, post) {
			t.Fatal("PostOrder() of a chain is not n-1..0")
		}
		i := 0
		for level := range tr.LevelOrder() {
			if len(level) != 1 || level[0] != i {
				t.Fatalf("level %d = %v, want [%d]", i, level, i)
			}
			i++
		}
		if got := take(tr.PostOrder(), 3); !slices.Equal(got, post[:3]) {
			t.Fatalf("PostOrder() broken after 3 = %v, want %v", got, post[:3])
		}
	})

	t.Run("Random", func(t *testing.T) {
		r := rand.New(rand.NewPCG(1, 2))
		for range 300 {
			root := randomRef(r, r.IntN(40), maxChildren)
			checkTree(t, build(root), root)
		}
	})
}
