package rtree

import (
	"iter"
	"math"
	"slices"

	"github.com/maxclav/ds/container"
)

// Number is the set of coordinate types a Rect accepts.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Rect is an axis-aligned rectangle with inclusive bounds. A point is a Rect
// whose Min and Max coordinates are equal.
type Rect[T Number] struct {
	MinX, MinY, MaxX, MaxY T
}

// Intersects reports whether r and o share at least one point (touching
// edges count). Intersects runs in O(1).
func (r Rect[T]) Intersects(o Rect[T]) bool {
	return r.MinX <= o.MaxX && o.MinX <= r.MaxX && r.MinY <= o.MaxY && o.MinY <= r.MaxY
}

// Contains reports whether o lies entirely inside r. Contains runs in O(1).
func (r Rect[T]) Contains(o Rect[T]) bool {
	return r.MinX <= o.MinX && o.MaxX <= r.MaxX && r.MinY <= o.MinY && o.MaxY <= r.MaxY
}

// Area returns the area of r, computed in float64 so integer coordinates
// cannot overflow. A point or a segment has area 0, even at infinity. Area
// runs in O(1).
func (r Rect[T]) Area() float64 {
	if r.MinX == r.MaxX || r.MinY == r.MaxY {
		return 0 // avoids Inf-Inf and 0*Inf, which are NaN
	}
	return (float64(r.MaxX) - float64(r.MinX)) * (float64(r.MaxY) - float64(r.MinY))
}

// valid reports whether Min <= Max on both axes (false for NaN coordinates).
func (r Rect[T]) valid() bool {
	return r.MinX <= r.MaxX && r.MinY <= r.MaxY
}

// union returns the smallest Rect covering both r and o.
func (r Rect[T]) union(o Rect[T]) Rect[T] {
	return Rect[T]{min(r.MinX, o.MinX), min(r.MinY, o.MinY), max(r.MaxX, o.MaxX), max(r.MaxY, o.MaxY)}
}

// enlargement is how much r's area grows to also cover o.
func (r Rect[T]) enlargement(o Rect[T]) float64 {
	return r.union(o).Area() - r.Area()
}

// Default node bounds used by NewRTree and the zero value.
const (
	defaultMinEntries = 3
	defaultMaxEntries = 8
)

// RTree is a 2D R-tree (Guttman 1984): a balanced tree that indexes
// rectangles, each paired with a value, for fast window queries. Every node
// stores the tight bounding box of its children, holds between min and max
// entries (except the root), and all leaves sit at the same depth. Overflowing
// nodes are divided with Guttman's quadratic split. The standard library has
// no equivalent.
//
// The zero value is an empty tree holding 3 to 8 entries per node.
// Modifying the tree while iterating over it is not supported.
type RTree[T Number, V comparable] struct {
	root       *node[T, V]
	height     int // level of the root; leaves are level 0
	size       int
	minEntries int
	maxEntries int
}

// node is an R-tree node. In a leaf every entry holds a value and a nil
// child; in an inner node every entry holds a child and its bounding box.
type node[T Number, V comparable] struct {
	entries []entry[T, V]
}

type entry[T Number, V comparable] struct {
	rect  Rect[T]
	child *node[T, V] // nil in a leaf
	value V           // used only in a leaf
}

// orphan is an entry of a dissolved node, waiting to be reinserted at level.
type orphan[T Number, V comparable] struct {
	entry entry[T, V]
	level int
}

var _ container.Container = (*RTree[int, int])(nil)

// NewRTree returns an empty R-tree holding 3 to 8 entries per node. NewRTree
// runs in O(1).
func NewRTree[T Number, V comparable]() *RTree[T, V] {
	return NewRTreeSize[T, V](defaultMinEntries, defaultMaxEntries)
}

// NewRTreeSize returns an empty R-tree whose non-root nodes hold between
// minEntries and maxEntries entries. It panics unless
// 2 <= minEntries <= maxEntries/2: with a minimum of 1, inner nodes may have
// a single child and the height is no longer O(log n). NewRTreeSize runs in
// O(1).
func NewRTreeSize[T Number, V comparable](minEntries, maxEntries int) *RTree[T, V] {
	if minEntries < 2 || minEntries > maxEntries/2 {
		panic("rtree: invalid node size, need 2 <= min <= max/2")
	}
	return &RTree[T, V]{minEntries: minEntries, maxEntries: maxEntries}
}

// Len returns the number of entries. Len runs in O(1).
func (t *RTree[T, V]) Len() int { return t.size }

// Clear removes every entry and keeps the node bounds. Clear runs in O(1).
func (t *RTree[T, V]) Clear() {
	t.root, t.height, t.size = nil, 0, 0
}

// Insert adds value with bounding rectangle r. Equal pairs may be inserted
// more than once. It panics if r has Min > Max on either axis (or a NaN
// coordinate). Insert runs in O(log n) for a fixed node size M (a split
// costs O(M²)).
func (t *RTree[T, V]) Insert(r Rect[T], value V) {
	if !r.valid() {
		panic("rtree: invalid rect, Min > Max")
	}
	if t.root == nil {
		if t.maxEntries == 0 {
			t.minEntries, t.maxEntries = defaultMinEntries, defaultMaxEntries
		}
		t.root = &node[T, V]{}
	}
	t.insert(entry[T, V]{rect: r, value: value}, 0)
	t.size++
}

// insert adds e to a node at level (0 for a value), growing a new root when
// the old one splits.
func (t *RTree[T, V]) insert(e entry[T, V], level int) {
	sibling := t.insertAt(t.root, t.height, e, level)
	if sibling == nil {
		return
	}
	old := t.root
	t.root = &node[T, V]{entries: []entry[T, V]{
		{rect: old.bounds(), child: old},
		{rect: sibling.bounds(), child: sibling},
	}}
	t.height++
}

// insertAt descends from n, which sits at nodeLevel, to a node at level and
// appends e there (ChooseLeaf), then recomputes the bounding boxes on the way
// back up (AdjustTree). It returns the new sibling of n when n overflowed and
// was split, nil otherwise.
func (t *RTree[T, V]) insertAt(n *node[T, V], nodeLevel int, e entry[T, V], level int) *node[T, V] {
	if nodeLevel == level {
		n.entries = append(n.entries, e)
	} else {
		i := n.chooseSubtree(e.rect)
		child := n.entries[i].child
		sibling := t.insertAt(child, nodeLevel-1, e, level)
		n.entries[i].rect = child.bounds()
		if sibling != nil {
			n.entries = append(n.entries, entry[T, V]{rect: sibling.bounds(), child: sibling})
		}
	}
	if len(n.entries) > t.maxEntries {
		return t.split(n)
	}
	return nil
}

// chooseSubtree returns the index of the entry needing the least enlargement
// to cover r, breaking ties by the smallest area.
func (n *node[T, V]) chooseSubtree(r Rect[T]) int {
	best, bestGrow, bestArea := 0, math.Inf(1), math.Inf(1)
	for i, e := range n.entries {
		area := e.rect.Area()
		grow := e.rect.union(r).Area() - area
		if grow < bestGrow || grow == bestGrow && area < bestArea {
			best, bestGrow, bestArea = i, grow, area
		}
	}
	return best
}

// split divides the overfull node n with Guttman's quadratic split: n keeps
// the first group and the second group is returned as a new node.
func (t *RTree[T, V]) split(n *node[T, V]) *node[T, V] {
	rest := n.entries
	s1, s2 := pickSeeds(rest)
	g1 := append(make([]entry[T, V], 0, t.maxEntries+1), rest[s1])
	g2 := append(make([]entry[T, V], 0, t.maxEntries+1), rest[s2])
	b1, b2 := rest[s1].rect, rest[s2].rect
	rest = slices.Delete(rest, s2, s2+1) // s1 < s2, so delete s2 first
	rest = slices.Delete(rest, s1, s1+1)
	for len(rest) > 0 {
		// A group that needs every remaining entry to reach the minimum takes them all.
		if len(g1)+len(rest) <= t.minEntries {
			g1 = append(g1, rest...)
			break
		}
		if len(g2)+len(rest) <= t.minEntries {
			g2 = append(g2, rest...)
			break
		}
		i, d1, d2 := pickNext(rest, b1, b2)
		e := rest[i]
		rest = slices.Delete(rest, i, i+1)
		a1, a2 := b1.Area(), b2.Area()
		if d1 < d2 || d1 == d2 && (a1 < a2 || a1 == a2 && len(g1) <= len(g2)) {
			g1, b1 = append(g1, e), b1.union(e.rect)
		} else {
			g2, b2 = append(g2, e), b2.union(e.rect)
		}
	}
	n.entries = g1
	return &node[T, V]{entries: g2}
}

// pickSeeds returns the pair of entries that would waste the most area if
// grouped together: the largest area(J) - area(E1) - area(E2), where J covers
// both.
func pickSeeds[T Number, V comparable](entries []entry[T, V]) (int, int) {
	s1, s2, worst := 0, 1, math.Inf(-1)
	for i := range entries {
		for j := i + 1; j < len(entries); j++ {
			a, b := entries[i].rect, entries[j].rect
			if d := a.union(b).Area() - a.Area() - b.Area(); d > worst {
				s1, s2, worst = i, j, d
			}
		}
	}
	return s1, s2
}

// pickNext returns the entry with the strongest preference for one group,
// the largest |d1 - d2|, along with its enlargements d1 and d2 of b1 and b2.
func pickNext[T Number, V comparable](rest []entry[T, V], b1, b2 Rect[T]) (i int, d1, d2 float64) {
	best := -1.0
	for j, e := range rest {
		e1, e2 := b1.enlargement(e.rect), b2.enlargement(e.rect)
		if diff := math.Abs(e1 - e2); diff > best {
			i, d1, d2, best = j, e1, e2, diff
		}
	}
	return i, d1, d2
}

// bounds returns the tight bounding box of a non-empty node.
func (n *node[T, V]) bounds() Rect[T] {
	r := n.entries[0].rect
	for _, e := range n.entries[1:] {
		r = r.union(e.rect)
	}
	return r
}

// Delete removes one entry equal to (r, value) and reports whether it was
// present. Nodes left underfull are dissolved and their entries reinserted
// (CondenseTree). Delete runs in O(log n) typically; finding the leaf may
// visit every node whose rect contains r, so O(n) in the worst case.
func (t *RTree[T, V]) Delete(r Rect[T], value V) bool {
	if t.root == nil {
		return false
	}
	var orphans []orphan[T, V]
	if !t.remove(t.root, t.height, r, value, &orphans) {
		return false
	}
	t.size--
	for _, o := range orphans {
		t.insert(o.entry, o.level)
	}
	for t.height > 0 && len(t.root.entries) == 1 {
		t.root = t.root.entries[0].child
		t.height--
	}
	return true
}

// remove deletes (r, value) from the subtree of n, which sits at level, and
// reports whether it was found. On the way back up it dissolves underfull
// children into orphans and tightens the bounding boxes of the others.
func (t *RTree[T, V]) remove(n *node[T, V], level int, r Rect[T], value V, orphans *[]orphan[T, V]) bool {
	if level == 0 {
		for i, e := range n.entries {
			if e.rect == r && e.value == value {
				n.entries = slices.Delete(n.entries, i, i+1)
				return true
			}
		}
		return false
	}
	for i := range n.entries {
		e := &n.entries[i]
		if !e.rect.Contains(r) || !t.remove(e.child, level-1, r, value, orphans) {
			continue
		}
		if child := e.child; len(child.entries) < t.minEntries {
			for _, ce := range child.entries {
				*orphans = append(*orphans, orphan[T, V]{ce, level - 1})
			}
			n.entries = slices.Delete(n.entries, i, i+1)
		} else {
			e.rect = child.bounds()
		}
		return true
	}
	return false
}

// Search yields every entry whose rect intersects r (touching edges count).
// It panics if r has Min > Max on either axis (or a NaN coordinate) when
// called, not when iterated. Search runs in O(log n + k)
// for a small window over well-spread data, where k is the number of
// results; overlapping nodes make it O(n) in the worst case.
func (t *RTree[T, V]) Search(r Rect[T]) iter.Seq2[Rect[T], V] {
	if !r.valid() {
		panic("rtree: invalid rect, Min > Max")
	}
	return t.walk(r.Intersects)
}

// All yields every entry in tree order. All runs in O(n).
func (t *RTree[T, V]) All() iter.Seq2[Rect[T], V] {
	return t.walk(func(Rect[T]) bool { return true })
}

// walk yields the entries of every subtree whose rect satisfies match.
func (t *RTree[T, V]) walk(match func(Rect[T]) bool) iter.Seq2[Rect[T], V] {
	return func(yield func(Rect[T], V) bool) {
		if t.root != nil {
			t.root.walk(match, yield)
		}
	}
}

func (n *node[T, V]) walk(match func(Rect[T]) bool, yield func(Rect[T], V) bool) bool {
	for _, e := range n.entries {
		switch {
		case !match(e.rect):
		case e.child == nil:
			if !yield(e.rect, e.value) {
				return false
			}
		default:
			if !e.child.walk(match, yield) {
				return false
			}
		}
	}
	return true
}

// String prints the entries like a map, in tree order:
// map[{0 0 1 1}:a {2 2 3 3}:b]. String runs in O(n).
func (t *RTree[T, V]) String() string {
	return container.String2(t.All())
}
