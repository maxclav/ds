package searchtree

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// testSearchTree runs the SearchTree contract against the trees newTree
// returns. Every implementation test calls it.
func testSearchTree(t *testing.T, newTree func() SearchTree[int, string]) {
	t.Run("Empty", func(t *testing.T) {
		tree := newTree()
		mustValid(t, tree)
		if n := tree.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if v, ok := tree.Search(1); ok {
			t.Errorf("Search(1) = %q, true on an empty tree", v)
		}
		if tree.Delete(1) {
			t.Error("Delete(1) = true on an empty tree")
		}
		for name, f := range map[string]func() (int, string, bool){
			"Min":        tree.Min,
			"Max":        tree.Max,
			"Floor(1)":   func() (int, string, bool) { return tree.Floor(1) },
			"Ceiling(1)": func() (int, string, bool) { return tree.Ceiling(1) },
			"Select(0)":  func() (int, string, bool) { return tree.Select(0) },
		} {
			if k, v, ok := f(); ok || k != 0 || v != "" {
				t.Errorf("%s = (%d, %q, %v), want (0, \"\", false)", name, k, v, ok)
			}
		}
		if r := tree.Rank(1); r != 0 {
			t.Errorf("Rank(1) = %d, want 0", r)
		}
		for k := range tree.All() {
			t.Errorf("All yielded %d on an empty tree", k)
		}
		for k := range tree.Backward() {
			t.Errorf("Backward yielded %d on an empty tree", k)
		}
		if s := tree.String(); s != "map[]" {
			t.Errorf("String() = %q, want map[]", s)
		}
		tree.Clear()
		mustValid(t, tree)
	})

	t.Run("Order", func(t *testing.T) {
		tree := newTree()
		keys := []int{50, 30, 70, 20, 40, 60, 80, 10, 90, 35, 65, 45, 55}
		for _, k := range keys {
			tree.Insert(k, strconv.Itoa(k))
			mustValid(t, tree)
		}
		want := slices.Sorted(slices.Values(keys))
		mustEntries(t, tree, want)
		if got, want := tree.String(), "map[10:10 20:20 30:30 35:35 40:40 45:45 50:50 55:55 60:60 65:65 70:70 80:80 90:90]"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
		if k, v, ok := tree.Min(); k != 10 || v != "10" || !ok {
			t.Errorf("Min() = (%d, %q, %v), want (10, \"10\", true)", k, v, ok)
		}
		if k, v, ok := tree.Max(); k != 90 || v != "90" || !ok {
			t.Errorf("Max() = (%d, %q, %v), want (90, \"90\", true)", k, v, ok)
		}
	})

	t.Run("Replace", func(t *testing.T) {
		tree := newTree()
		for i := range 20 {
			tree.Insert(i%5, "v"+strconv.Itoa(i))
			mustValid(t, tree)
		}
		if n := tree.Len(); n != 5 {
			t.Errorf("Len() = %d after re-inserting 5 keys, want 5", n)
		}
		for k := range 5 {
			want := "v" + strconv.Itoa(15+k)
			if v, ok := tree.Search(k); v != want || !ok {
				t.Errorf("Search(%d) = (%q, %v), want (%q, true)", k, v, ok, want)
			}
		}
	})

	t.Run("Delete", func(t *testing.T) {
		tree := newTree()
		keys := []int{50, 30, 70, 20, 40, 60, 80, 35, 45, 65}
		for _, k := range keys {
			tree.Insert(k, strconv.Itoa(k))
		}
		remaining := slices.Sorted(slices.Values(keys))
		// A leaf, a node with one child, nodes with two children, the root,
		// an absent key, and everything else.
		for _, k := range []int{35, 60, 30, 50, 99, 70, 20, 40, 45, 65, 80} {
			i, present := slices.BinarySearch(remaining, k)
			if got := tree.Delete(k); got != present {
				t.Fatalf("Delete(%d) = %v, want %v", k, got, present)
			}
			if present {
				remaining = slices.Delete(remaining, i, i+1)
			}
			mustValid(t, tree)
			mustEntries(t, tree, remaining)
			if tree.Delete(k) {
				t.Fatalf("Delete(%d) = true twice", k)
			}
		}
	})

	t.Run("OrderQueries", func(t *testing.T) {
		tree := newTree()
		for k := 10; k <= 100; k += 10 {
			tree.Insert(k, strconv.Itoa(k))
		}
		tests := []struct {
			key                int
			floor, ceiling     int // -1 for none
			rank               int
			selectI, selectKey int // selectKey -1 for none
		}{
			{key: 5, floor: -1, ceiling: 10, rank: 0, selectI: -1, selectKey: -1},
			{key: 10, floor: 10, ceiling: 10, rank: 0, selectI: 0, selectKey: 10},
			{key: 15, floor: 10, ceiling: 20, rank: 1, selectI: 1, selectKey: 20},
			{key: 55, floor: 50, ceiling: 60, rank: 5, selectI: 5, selectKey: 60},
			{key: 100, floor: 100, ceiling: 100, rank: 9, selectI: 9, selectKey: 100},
			{key: 101, floor: 100, ceiling: -1, rank: 10, selectI: 10, selectKey: -1},
		}
		for _, tt := range tests {
			k, v, ok := tree.Floor(tt.key)
			mustEntry(t, fmt.Sprintf("Floor(%d)", tt.key), k, v, ok, tt.floor)
			k, v, ok = tree.Ceiling(tt.key)
			mustEntry(t, fmt.Sprintf("Ceiling(%d)", tt.key), k, v, ok, tt.ceiling)
			if r := tree.Rank(tt.key); r != tt.rank {
				t.Errorf("Rank(%d) = %d, want %d", tt.key, r, tt.rank)
			}
			k, v, ok = tree.Select(tt.selectI)
			mustEntry(t, fmt.Sprintf("Select(%d)", tt.selectI), k, v, ok, tt.selectKey)
			mustValid(t, tree)
		}
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		tree := newTree()
		for k := range 50 {
			tree.Insert(k, strconv.Itoa(k))
		}
		var got []int
		for k := range tree.All() {
			if k == 3 {
				break
			}
			got = append(got, k)
		}
		if !slices.Equal(got, []int{0, 1, 2}) {
			t.Errorf("All with break at 3 = %v, want [0 1 2]", got)
		}
		got = got[:0]
		for k := range tree.Backward() {
			if k == 46 {
				break
			}
			got = append(got, k)
		}
		if !slices.Equal(got, []int{49, 48, 47}) {
			t.Errorf("Backward with break at 46 = %v, want [49 48 47]", got)
		}
	})

	t.Run("IterateAfterMutation", func(t *testing.T) {
		// Iterators are lazy: one made before a change sees the tree as it is
		// when the walk starts.
		tree := newTree()
		all, backward := tree.All(), tree.Backward()
		for _, k := range []int{2, 1, 3} {
			tree.Insert(k, strconv.Itoa(k))
		}
		tree.Delete(2)
		var got []int
		for k := range all {
			got = append(got, k)
		}
		for k := range backward {
			got = append(got, k)
		}
		if !slices.Equal(got, []int{1, 3, 3, 1}) {
			t.Errorf("All then Backward made before the changes = %v, want [1 3 3 1]", got)
		}
		tree.Clear()
		for k := range all {
			t.Errorf("All yielded %d after Clear", k)
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		tree := newTree()
		for k := range 100 {
			tree.Insert(k, strconv.Itoa(k))
		}
		tree.Clear()
		mustValid(t, tree)
		mustEntries(t, tree, nil)
		for _, k := range []int{3, 1, 2} {
			tree.Insert(k, strconv.Itoa(k))
		}
		mustValid(t, tree)
		mustEntries(t, tree, []int{1, 2, 3})
	})

	t.Run("Sequential", func(t *testing.T) {
		// Sorted input is the worst case for a plain BST and the classic
		// stress test for rebalancing.
		tree := newTree()
		var want []int
		for k := range 300 {
			tree.Insert(k, strconv.Itoa(k))
			want = append(want, k)
		}
		for k := 299; k >= 0; k -= 2 {
			tree.Delete(k)
			mustValid(t, tree)
		}
		want = slices.DeleteFunc(want, func(k int) bool { return k%2 == 1 })
		mustEntries(t, tree, want)
		for k := 299; k >= 0; k-- {
			tree.Insert(k, strconv.Itoa(k))
		}
		for k := range 300 {
			tree.Delete(k)
		}
		mustValid(t, tree)
		mustEntries(t, tree, nil)
	})

	t.Run("Differential", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		// Two keys keep the tree flipping between empty, a lone root and
		// two entries, where the root special cases live.
		for _, keySpace := range []int{2, 16, 256} {
			runDifferential(t, newTree(), rng, 5000, keySpace)
		}
	})
}

// testReverseOrder checks a tree built with a Func constructor that orders
// keys from largest to smallest.
func testReverseOrder(t *testing.T, tree SearchTree[int, string]) {
	t.Helper()
	for _, k := range []int{5, 1, 4, 2, 3} {
		tree.Insert(k, strconv.Itoa(k))
	}
	mustValid(t, tree)
	if got, want := tree.String(), "map[5:5 4:4 3:3 2:2 1:1]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if k, _, _ := tree.Min(); k != 5 {
		t.Errorf("Min() key = %d, want 5", k)
	}
	if k, _, _ := tree.Floor(0); k != 1 {
		t.Errorf("Floor(0) key = %d, want 1 (the first key after 0 in reverse order)", k)
	}
	if r := tree.Rank(3); r != 2 {
		t.Errorf("Rank(3) = %d, want 2", r)
	}
}

// mustPanic checks that f panics with a message starting with "searchtree: ".
func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "searchtree: ") {
			t.Errorf("%s: recovered %v, want a panic message starting with \"searchtree: \"", name, r)
		}
	}()
	f()
}

func TestNilComparePanics(t *testing.T) {
	tests := []struct {
		name string
		f    func()
	}{
		{"NewBSTFunc", func() { NewBSTFunc[int, int](nil) }},
		{"NewAVLTreeFunc", func() { NewAVLTreeFunc[int, int](nil) }},
		{"NewRedBlackTreeFunc", func() { NewRedBlackTreeFunc[int, int](nil) }},
		{"NewSplayTreeFunc", func() { NewSplayTreeFunc[int, int](nil) }},
		{"NewTreapFunc", func() { NewTreapFunc[int, int](nil) }},
		{"NewBTreeFunc", func() { NewBTreeFunc[int, int](2, nil) }},
		{"NewBPlusTreeFunc", func() { NewBPlusTreeFunc[int, int](3, nil) }},
	}
	for _, tt := range tests {
		mustPanic(t, tt.name, tt.f)
	}
}

// invariantChecker is implemented, in the _test.go files, by every tree
// with structural invariants worth checking after each operation.
type invariantChecker interface {
	checkInvariants() error
}

func mustValid(t *testing.T, tree SearchTree[int, string]) {
	t.Helper()
	if c, ok := tree.(invariantChecker); ok {
		if err := c.checkInvariants(); err != nil {
			t.Fatalf("invariant broken: %v\ntree: %v", err, tree)
		}
	}
}

// mustEntries checks that tree holds exactly keys, each with the value
// strconv.Itoa(key), in both directions.
func mustEntries(t *testing.T, tree SearchTree[int, string], keys []int) {
	t.Helper()
	m := &model{}
	for _, k := range keys {
		m.insert(k, strconv.Itoa(k))
	}
	if err := sameContents(tree, m); err != nil {
		t.Fatal(err)
	}
}

// mustEntry checks a (key, value, ok) result against wantKey, where -1
// means no answer and otherwise the value is strconv.Itoa(wantKey).
func mustEntry(t *testing.T, name string, k int, v string, ok bool, wantKey int) {
	t.Helper()
	if wantKey < 0 {
		if ok || k != 0 || v != "" {
			t.Errorf("%s = (%d, %q, %v), want (0, \"\", false)", name, k, v, ok)
		}
		return
	}
	if k != wantKey || v != strconv.Itoa(wantKey) || !ok {
		t.Errorf("%s = (%d, %q, %v), want (%d, %q, true)", name, k, v, ok, wantKey, strconv.Itoa(wantKey))
	}
}

// model is the reference implementation: a slice of entries sorted by key.
type model struct {
	entries []modelEntry
}

type modelEntry struct {
	key   int
	value string
}

func (m *model) find(key int) (int, bool) {
	return slices.BinarySearchFunc(m.entries, key, func(e modelEntry, k int) int { return cmp.Compare(e.key, k) })
}

func (m *model) insert(key int, value string) {
	i, found := m.find(key)
	if found {
		m.entries[i].value = value
		return
	}
	m.entries = slices.Insert(m.entries, i, modelEntry{key, value})
}

func (m *model) delete(key int) bool {
	i, found := m.find(key)
	if found {
		m.entries = slices.Delete(m.entries, i, i+1)
	}
	return found
}

func (m *model) search(key int) (string, bool) {
	if i, found := m.find(key); found {
		return m.entries[i].value, true
	}
	return "", false
}

// at returns entry i, or the zero result when i is out of range.
func (m *model) at(i int) (int, string, bool) {
	if i < 0 || i >= len(m.entries) {
		return 0, "", false
	}
	return m.entries[i].key, m.entries[i].value, true
}

func (m *model) floor(key int) (int, string, bool) {
	i, found := m.find(key)
	if found {
		return m.at(i)
	}
	return m.at(i - 1)
}

func (m *model) ceiling(key int) (int, string, bool) {
	i, _ := m.find(key)
	return m.at(i)
}

// String formats the model the way the trees print themselves.
func (m *model) String() string {
	var b strings.Builder
	b.WriteString("map[")
	for i, e := range m.entries {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%d:%s", e.key, e.value)
	}
	b.WriteByte(']')
	return b.String()
}

func (m *model) rank(key int) int {
	i, _ := m.find(key)
	return i
}

// The operations of the differential and fuzz tests.
const (
	opInsert = iota
	opDelete
	opSearch
	opMin
	opMax
	opFloor
	opCeiling
	opRank
	opSelect
	opLen
	opAll
	opBackward
	opClear
)

// decodeOp maps a byte to an operation, weighted toward Insert and Delete so
// the trees grow and shrink. Only 255 means Clear.
func decodeOp(b byte) int {
	switch {
	case b < 80:
		return opInsert
	case b < 135:
		return opDelete
	case b < 150:
		return opSearch
	case b < 160:
		return opMin
	case b < 170:
		return opMax
	case b < 185:
		return opFloor
	case b < 200:
		return opCeiling
	case b < 215:
		return opRank
	case b < 230:
		return opSelect
	case b < 235:
		return opLen // also checks String
	case b < 245:
		return opAll
	case b < 255:
		return opBackward
	}
	return opClear
}

// applyOp runs op on both tree and m and reports any difference. key is the
// argument of the keyed operations; Select uses it to pick an index from -1
// to Len.
func applyOp(tree SearchTree[int, string], m *model, op, key int, value string) error {
	type result struct {
		k  int
		v  string
		ok bool
	}
	compare := func(name string, gotK int, gotV string, gotOK bool, wantK int, wantV string, wantOK bool) error {
		if (result{gotK, gotV, gotOK}) != (result{wantK, wantV, wantOK}) {
			return fmt.Errorf("%s = (%d, %q, %v), want (%d, %q, %v)", name, gotK, gotV, gotOK, wantK, wantV, wantOK)
		}
		return nil
	}
	switch op {
	case opInsert:
		tree.Insert(key, value)
		m.insert(key, value)
	case opDelete:
		if got, want := tree.Delete(key), m.delete(key); got != want {
			return fmt.Errorf("Delete(%d) = %v, want %v", key, got, want)
		}
	case opSearch:
		v, ok := tree.Search(key)
		wv, wok := m.search(key)
		return compare(fmt.Sprintf("Search(%d)", key), key, v, ok, key, wv, wok)
	case opMin:
		k, v, ok := tree.Min()
		wk, wv, wok := m.at(0)
		return compare("Min()", k, v, ok, wk, wv, wok)
	case opMax:
		k, v, ok := tree.Max()
		wk, wv, wok := m.at(len(m.entries) - 1)
		return compare("Max()", k, v, ok, wk, wv, wok)
	case opFloor:
		k, v, ok := tree.Floor(key)
		wk, wv, wok := m.floor(key)
		return compare(fmt.Sprintf("Floor(%d)", key), k, v, ok, wk, wv, wok)
	case opCeiling:
		k, v, ok := tree.Ceiling(key)
		wk, wv, wok := m.ceiling(key)
		return compare(fmt.Sprintf("Ceiling(%d)", key), k, v, ok, wk, wv, wok)
	case opRank:
		if got, want := tree.Rank(key), m.rank(key); got != want {
			return fmt.Errorf("Rank(%d) = %d, want %d", key, got, want)
		}
	case opSelect:
		i := key%(len(m.entries)+2) - 1
		k, v, ok := tree.Select(i)
		wk, wv, wok := m.at(i)
		return compare(fmt.Sprintf("Select(%d)", i), k, v, ok, wk, wv, wok)
	case opLen:
		if got, want := tree.Len(), len(m.entries); got != want {
			return fmt.Errorf("Len() = %d, want %d", got, want)
		}
		if got, want := tree.String(), m.String(); got != want {
			return fmt.Errorf("String() = %q, want %q", got, want)
		}
	case opAll:
		var got []modelEntry
		for k, v := range tree.All() {
			got = append(got, modelEntry{k, v})
		}
		if !slices.Equal(got, m.entries) {
			return fmt.Errorf("All() = %v, want %v", got, m.entries)
		}
	case opBackward:
		var got []modelEntry
		for k, v := range tree.Backward() {
			got = append(got, modelEntry{k, v})
		}
		slices.Reverse(got)
		if !slices.Equal(got, m.entries) {
			return fmt.Errorf("Backward() reversed = %v, want %v", got, m.entries)
		}
	case opClear:
		tree.Clear()
		m.entries = nil
	}
	return nil
}

// sameContents compares Len, String, All and Backward with the model.
func sameContents(tree SearchTree[int, string], m *model) error {
	for _, op := range []int{opLen, opAll, opBackward} {
		if err := applyOp(tree, m, op, 0, ""); err != nil {
			return err
		}
	}
	return nil
}

// checkStep verifies the tree's invariants (when it has a checker) and Len
// after every operation.
func checkStep(tree SearchTree[int, string], m *model) error {
	if c, ok := tree.(invariantChecker); ok {
		if err := c.checkInvariants(); err != nil {
			return fmt.Errorf("invariant broken: %w", err)
		}
	}
	if got, want := tree.Len(), len(m.entries); got != want {
		return fmt.Errorf("Len() = %d, want %d", got, want)
	}
	return nil
}

// runDifferential applies steps random operations on keys in [0, keySpace)
// to tree and to a sorted slice model, checking every result and the tree's
// invariants after each step.
func runDifferential(t *testing.T, tree SearchTree[int, string], rng *rand.Rand, steps, keySpace int) {
	t.Helper()
	m := &model{}
	for step := range steps {
		op := decodeOp(byte(rng.IntN(255))) // 255 (Clear) is drawn below
		if rng.IntN(3000) == 0 {
			op = opClear
		}
		key := rng.IntN(keySpace)
		if err := applyOp(tree, m, op, key, strconv.Itoa(step)); err != nil {
			t.Fatalf("keySpace %d, step %d: %v", keySpace, step, err)
		}
		if err := checkStep(tree, m); err != nil {
			t.Fatalf("keySpace %d, step %d (op %d, key %d): %v", keySpace, step, op, key, err)
		}
	}
	if err := sameContents(tree, m); err != nil {
		t.Fatalf("keySpace %d, end: %v", keySpace, err)
	}
}

// checkBinaryTree verifies, for the binary trees, that an in-order walk
// sees strictly increasing keys (the BST property) and that every node's
// size is one more than the sizes of its subtrees.
func checkBinaryTree[K, V any, N binaryNode[K, V, N]](root N, compare func(a, b K) int) error {
	var (
		none N
		prev K
		seen bool
		walk func(n N) (int, error)
	)
	walk = func(n N) (int, error) {
		if n == none {
			return 0, nil
		}
		left, right := n.children()
		leftSize, err := walk(left)
		if err != nil {
			return 0, err
		}
		k, _ := n.entry()
		if seen && compare(prev, k) >= 0 {
			return 0, fmt.Errorf("BST order: key %v after %v", k, prev)
		}
		prev, seen = k, true
		rightSize, err := walk(right)
		if err != nil {
			return 0, err
		}
		size := 1 + leftSize + rightSize
		if n.count() != size {
			return 0, fmt.Errorf("node %v: size %d, want %d", k, n.count(), size)
		}
		return size, nil
	}
	_, err := walk(root)
	return err
}

// height returns the number of nodes on the longest root-to-leaf path.
func height[K, V any, N binaryNode[K, V, N]](n N) int {
	var none N
	if n == none {
		return 0
	}
	left, right := n.children()
	return 1 + max(height(left), height(right))
}
