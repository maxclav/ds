package skiplist

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/maxclav/ds/maps"
)

// checkInvariants reports the first broken structural invariant: the head
// and the height, level 0 (sorted, backward pointers, tail, length), and on
// every level the links (in key order, through every node that reaches the
// level) and their spans (each the rank difference it covers, adding up to
// the length).
func (l *SkipList[K, V]) checkInvariants() error {
	if l.head == nil || len(l.head.levels) != maxLevel {
		return errors.New("the head must have maxLevel links")
	}
	if l.height < 1 || l.height > maxLevel {
		return fmt.Errorf("height %d is outside [1, %d]", l.height, maxLevel)
	}
	for i := l.height; i < maxLevel; i++ {
		if l.head.levels[i].next != nil {
			return fmt.Errorf("level %d is above the height %d but not empty", i, l.height)
		}
	}
	if l.height > 1 && l.head.levels[l.height-1].next == nil {
		return fmt.Errorf("the top level %d is empty", l.height-1)
	}

	// Level 0: record each node's rank and how many nodes reach each level.
	rank := map[*node[K, V]]int{l.head: 0}
	var reach [maxLevel]int
	var prev *node[K, V]
	for x := l.head.levels[0].next; x != nil; x = x.levels[0].next {
		if _, seen := rank[x]; seen {
			return fmt.Errorf("level 0 loops back to key %v", x.key)
		}
		if h := len(x.levels); h < 1 || h > l.height {
			return fmt.Errorf("key %v is on %d levels, the height is %d", x.key, h, l.height)
		}
		if prev != nil && l.compare(prev.key, x.key) >= 0 {
			return fmt.Errorf("level 0 is not sorted: %v before %v", prev.key, x.key)
		}
		if x.prev != prev {
			return fmt.Errorf("key %v has a wrong backward pointer", x.key)
		}
		rank[x] = len(rank)
		for i := range x.levels {
			reach[i]++
		}
		prev = x
	}
	if n := len(rank) - 1; n != l.length {
		return fmt.Errorf("level 0 holds %d nodes, the length is %d", n, l.length)
	}
	if l.tail != prev {
		return errors.New("the tail is not the last node of level 0")
	}

	for i := range l.height {
		x, sum, count := l.head, 0, 0
		for {
			next := x.levels[i].next
			want := l.length - rank[x]
			if next != nil {
				r, ok := rank[next]
				switch {
				case !ok:
					return fmt.Errorf("level %d links to key %v, missing from level 0", i, next.key)
				case r <= rank[x]:
					return fmt.Errorf("level %d is not sorted at key %v", i, next.key)
				case len(next.levels) <= i:
					return fmt.Errorf("level %d links to key %v, which is on %d levels", i, next.key, len(next.levels))
				}
				want = r - rank[x]
			}
			if span := x.levels[i].span; span != want {
				return fmt.Errorf("level %d: the link after rank %d spans %d, want %d", i, rank[x], span, want)
			}
			sum += x.levels[i].span
			if next == nil {
				break
			}
			x = next
			count++
		}
		if sum != l.length {
			return fmt.Errorf("the spans of level %d add up to %d, want %d", i, sum, l.length)
		}
		if count != reach[i] {
			return fmt.Errorf("level %d links %d nodes, but %d nodes reach it", i, count, reach[i])
		}
	}
	return nil
}

// mustValid fails t if m is not a SkipList or breaks one of its invariants.
func mustValid(t *testing.T, m maps.Map[int, string]) {
	t.Helper()
	l, ok := m.(*SkipList[int, string])
	if !ok {
		t.Fatalf("%T is not a *SkipList[int, string]", m)
	}
	if err := l.checkInvariants(); err != nil {
		t.Fatal(err)
	}
}

// mustEqual fails t if m does not hold exactly want.
func mustEqual(t *testing.T, m maps.Map[int, string], want map[int]string) {
	t.Helper()
	if n := m.Len(); n != len(want) {
		t.Fatalf("Len() = %d, want %d", n, len(want))
	}
	got := map[int]string{}
	for k, v := range m.All() {
		if _, dup := got[k]; dup {
			t.Fatalf("All yielded key %d twice", k)
		}
		got[k] = v
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("All yielded %v, want %v", got, want)
	}
	for k, v := range want {
		if g, ok := m.Get(k); g != v || !ok {
			t.Fatalf("Get(%d) = (%q, %v), want (%q, true)", k, g, ok, v)
		}
		if !m.Contains(k) {
			t.Fatalf("Contains(%d) = false, want true", k)
		}
	}
}

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != want {
			t.Errorf("panic = %v, want %q", r, want)
		}
	}()
	f()
}

// testMap runs the maps.Map contract against the lists newMap returns.
func testMap(t *testing.T, newMap func() maps.Map[int, string]) {
	t.Run("Empty", func(t *testing.T) {
		m := newMap()
		mustValid(t, m)
		if n := m.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if v, ok := m.Get(1); v != "" || ok {
			t.Errorf(`Get(1) = (%q, %v), want ("", false)`, v, ok)
		}
		if m.Contains(1) {
			t.Error("Contains(1) = true on an empty map")
		}
		if m.Remove(1) {
			t.Error("Remove(1) = true on an empty map")
		}
		for k := range m.All() {
			t.Errorf("All yielded %d on an empty map", k)
		}
		if s := m.String(); s != "map[]" {
			t.Errorf("String() = %q, want map[]", s)
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]string{})
	})

	t.Run("PutGet", func(t *testing.T) {
		m, want := newMap(), map[int]string{}
		for _, k := range []int{5, -3, 0, 42, 7, 1_000_000, -1} {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
			mustValid(t, m)
			mustEqual(t, m, want)
		}
		for _, k := range []int{1, 6, -2, 999_999, -4, 1_000_001} {
			if v, ok := m.Get(k); v != "" || ok {
				t.Errorf(`Get(%d) = (%q, %v), want ("", false)`, k, v, ok)
			}
			if m.Contains(k) {
				t.Errorf("Contains(%d) = true for an absent key", k)
			}
		}
	})

	t.Run("Replace", func(t *testing.T) {
		m := newMap()
		for i := range 20 {
			m.Put(i%5, "v"+strconv.Itoa(i))
			mustValid(t, m)
		}
		mustEqual(t, m, map[int]string{0: "v15", 1: "v16", 2: "v17", 3: "v18", 4: "v19"})
	})

	t.Run("Remove", func(t *testing.T) {
		m, want := newMap(), map[int]string{}
		for k := range 20 {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
		}
		for _, k := range []int{0, 19, 10, 99, 5, -1, 6, 4} {
			_, present := want[k]
			if got := m.Remove(k); got != present {
				t.Fatalf("Remove(%d) = %v, want %v", k, got, present)
			}
			if m.Remove(k) {
				t.Fatalf("Remove(%d) = true twice", k)
			}
			delete(want, k)
			mustValid(t, m)
			mustEqual(t, m, want)
		}
	})

	t.Run("Many", func(t *testing.T) {
		// Enough keys for several levels.
		m, want := newMap(), map[int]string{}
		perm := rand.New(rand.NewPCG(1, 2)).Perm(1000)
		for _, k := range perm {
			m.Put(k, strconv.Itoa(k))
			want[k] = strconv.Itoa(k)
		}
		mustValid(t, m)
		mustEqual(t, m, want)
		for i, k := range slices.Backward(perm) {
			if !m.Remove(k) {
				t.Fatalf("Remove(%d) = false", k)
			}
			delete(want, k)
			if i%100 == 0 {
				mustValid(t, m)
				mustEqual(t, m, want)
			}
		}
		mustValid(t, m)
		mustEqual(t, m, want)
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		m := newMap()
		for k := range 50 {
			m.Put(k, strconv.Itoa(k))
		}
		n := 0
		for range m.All() {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("All yielded %d pairs before the break, want 3", n)
		}
	})

	t.Run("String", func(t *testing.T) {
		m := newMap()
		m.Put(1, "a")
		if s := m.String(); s != "map[1:a]" {
			t.Errorf("String() = %q, want map[1:a]", s)
		}
		m.Put(2, "b")
		if s := m.String(); s != "map[1:a 2:b]" && s != "map[2:b 1:a]" {
			t.Errorf("String() = %q, want map[1:a 2:b] in key order", s)
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		m := newMap()
		for k := range 100 {
			m.Put(k, strconv.Itoa(k))
		}
		m.Clear()
		mustValid(t, m)
		mustEqual(t, m, map[int]string{})
		if m.Contains(5) {
			t.Error("Contains(5) = true after Clear")
		}
		for _, k := range []int{3, 1, 2} {
			m.Put(k, strconv.Itoa(k))
		}
		mustValid(t, m)
		mustEqual(t, m, map[int]string{1: "1", 2: "2", 3: "3"})
	})
}

// reverse orders ints from the largest to the smallest.
func reverse(a, b int) int { return cmp.Compare(b, a) }

func TestSkipList(t *testing.T) {
	tests := []struct {
		name string
		new  func() maps.Map[int, string]
	}{
		{"NewSkipList", func() maps.Map[int, string] { return NewSkipList[int, string]() }},
		{"NewSkipListFunc", func() maps.Map[int, string] { return NewSkipListFunc[int, string](cmp.Compare[int]) }},
		{"Reverse", func() maps.Map[int, string] { return NewSkipListFunc[int, string](reverse) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { testMap(t, tt.new) })
	}
}

func TestNewSkipListFuncNil(t *testing.T) {
	mustPanic(t, "skiplist: nil compare function", func() { NewSkipListFunc[int, int](nil) })
}

// ordered returns a list holding 10, 20, 30, 40 and 50, each mapped to its
// decimal string.
func ordered() *SkipList[int, string] {
	l := NewSkipList[int, string]()
	for _, k := range []int{30, 10, 50, 20, 40} {
		l.Put(k, strconv.Itoa(k))
	}
	return l
}

// result is what an order query returns.
type result struct {
	key   int
	value string
	ok    bool
}

func res(k int, v string, ok bool) result { return result{k, v, ok} }

// none is the result of a query with no answer.
var none = result{}

// some is the result of a query that finds key.
func some(key int) result { return result{key, strconv.Itoa(key), true} }

func TestSkipListFloorCeilingRank(t *testing.T) {
	l := ordered()
	tests := []struct {
		key            int
		floor, ceiling result
		rank           int
	}{
		{5, none, some(10), 0},
		{10, some(10), some(10), 0},
		{11, some(10), some(20), 1},
		{29, some(20), some(30), 2},
		{30, some(30), some(30), 2},
		{45, some(40), some(50), 4},
		{50, some(50), some(50), 4},
		{51, some(50), none, 5},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.key), func(t *testing.T) {
			if got := res(l.Floor(tt.key)); got != tt.floor {
				t.Errorf("Floor(%d) = %v, want %v", tt.key, got, tt.floor)
			}
			if got := res(l.Ceiling(tt.key)); got != tt.ceiling {
				t.Errorf("Ceiling(%d) = %v, want %v", tt.key, got, tt.ceiling)
			}
			if got := l.Rank(tt.key); got != tt.rank {
				t.Errorf("Rank(%d) = %d, want %d", tt.key, got, tt.rank)
			}
		})
	}
}

func TestSkipListSelect(t *testing.T) {
	l := ordered()
	tests := []struct {
		i    int
		want result
	}{
		{-1, none},
		{0, some(10)},
		{1, some(20)},
		{2, some(30)},
		{4, some(50)},
		{5, none},
		{100, none},
	}
	for _, tt := range tests {
		if got := res(l.Select(tt.i)); got != tt.want {
			t.Errorf("Select(%d) = %v, want %v", tt.i, got, tt.want)
		}
	}
}

func TestSkipListMinMax(t *testing.T) {
	tests := []struct {
		name     string
		keys     []int
		min, max result
	}{
		{"Empty", nil, none, none},
		{"One", []int{7}, some(7), some(7)},
		{"Several", []int{30, 10, 50, 20, 40}, some(10), some(50)},
		{"Negative", []int{-5, 3, -9}, some(-9), some(3)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewSkipList[int, string]()
			for _, k := range tt.keys {
				l.Put(k, strconv.Itoa(k))
			}
			if got := res(l.Min()); got != tt.min {
				t.Errorf("Min() = %v, want %v", got, tt.min)
			}
			if got := res(l.Max()); got != tt.max {
				t.Errorf("Max() = %v, want %v", got, tt.max)
			}
		})
	}
}

func TestSkipListEmptyQueries(t *testing.T) {
	l := NewSkipList[int, string]()
	for _, q := range []struct {
		name string
		got  result
	}{
		{"Floor(0)", res(l.Floor(0))},
		{"Ceiling(0)", res(l.Ceiling(0))},
		{"Select(0)", res(l.Select(0))},
	} {
		if q.got != none {
			t.Errorf("%s = %v on an empty list, want none", q.name, q.got)
		}
	}
	if r := l.Rank(0); r != 0 {
		t.Errorf("Rank(0) = %d on an empty list, want 0", r)
	}
	for k := range l.Backward() {
		t.Errorf("Backward yielded %d on an empty list", k)
	}
}

func TestSkipListBackward(t *testing.T) {
	l := ordered()
	if got := keys(l.Backward()); !slices.Equal(got, []int{50, 40, 30, 20, 10}) {
		t.Errorf("Backward keys = %v, want [50 40 30 20 10]", got)
	}
	var got []int
	for k := range l.Backward() {
		if len(got) == 2 {
			break
		}
		got = append(got, k)
	}
	if !slices.Equal(got, []int{50, 40}) {
		t.Errorf("Backward with a break after 2 keys = %v, want [50 40]", got)
	}
}

func TestSkipListReverseOrder(t *testing.T) {
	l := NewSkipListFunc[int, string](reverse)
	for _, k := range []int{2, 5, 1, 4, 3} {
		l.Put(k, strconv.Itoa(k))
	}
	if err := l.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	if got := keys(l.All()); !slices.Equal(got, []int{5, 4, 3, 2, 1}) {
		t.Errorf("All keys = %v, want [5 4 3 2 1]", got)
	}
	if s := l.String(); s != "map[5:5 4:4 3:3 2:2 1:1]" {
		t.Errorf("String() = %q, want map[5:5 4:4 3:3 2:2 1:1]", s)
	}
	if got := res(l.Min()); got != some(5) {
		t.Errorf("Min() = %v, want %v", got, some(5))
	}
	if got := res(l.Floor(0)); got != some(1) {
		t.Errorf("Floor(0) = %v, want %v", got, some(1))
	}
	if r := l.Rank(2); r != 3 {
		t.Errorf("Rank(2) = %d, want 3", r)
	}
}

func TestSkipListKeepsFirstKey(t *testing.T) {
	l := NewSkipListFunc[string, int](func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	l.Put("Go", 1)
	l.Put("rust", 2)
	l.Put("GO", 3) // the same key as "Go"
	if err := l.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	if s := l.String(); s != "map[Go:3 rust:2]" {
		t.Errorf("String() = %q, want map[Go:3 rust:2]", s)
	}
	if v, ok := l.Get("gO"); v != 3 || !ok {
		t.Errorf(`Get("gO") = (%d, %v), want (3, true)`, v, ok)
	}
}

func TestSkipListRemoveWhileWalking(t *testing.T) {
	for _, tt := range []struct {
		name string
		walk func(*SkipList[int, string]) iter.Seq2[int, string]
	}{
		{"All", (*SkipList[int, string]).All},
		{"Backward", (*SkipList[int, string]).Backward},
	} {
		t.Run(tt.name, func(t *testing.T) {
			l := NewSkipList[int, string]()
			for k := range 200 {
				l.Put(k, strconv.Itoa(k))
			}
			n := 0
			for k := range tt.walk(l) {
				if !l.Remove(k) {
					t.Fatalf("Remove(%d) = false", k)
				}
				n++
			}
			if n != 200 || l.Len() != 0 {
				t.Errorf("removed %d keys, %d left, want 200 and 0", n, l.Len())
			}
			if err := l.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSkipListClearDropsReferences(t *testing.T) {
	l := ordered()
	l.Clear()
	for i, ln := range l.head.levels {
		if ln.next != nil {
			t.Fatalf("head link %d still points to a node after Clear", i)
		}
	}
	if l.tail != nil {
		t.Fatal("tail still points to a node after Clear")
	}
}

func TestRandomLevel(t *testing.T) {
	// Each level should hold about a quarter of the nodes of the one below.
	l := NewSkipList[int, int]()
	const draws = 1 << 20
	var atLeast [maxLevel + 1]int // atLeast[h] counts levels >= h
	for range draws {
		h := l.randomLevel()
		if h < 1 || h > maxLevel {
			t.Fatalf("randomLevel() = %d, want 1 to %d", h, maxLevel)
		}
		for i := 1; i <= h; i++ {
			atLeast[i]++
		}
	}
	for h := 2; h <= 6; h++ {
		ratio := float64(atLeast[h]) / float64(atLeast[h-1])
		if ratio < 0.23 || ratio > 0.27 {
			t.Errorf("levels >= %d / levels >= %d = %.3f, want about 0.25", h, h-1, ratio)
		}
	}
}

// keys returns the keys seq yields, in order.
func keys[K, V any](seq iter.Seq2[K, V]) []K {
	var ks []K
	for k := range seq {
		ks = append(ks, k)
	}
	return ks
}

// entry is one key-value pair of the model.
type entry struct {
	key   int
	value string
}

// model is the reference a SkipList is compared against: its entries in a
// slice sorted by key.
type model []entry

// search returns the index of key in m, or where it would be inserted, and
// whether it is present.
func (m model) search(key int) (int, bool) {
	return slices.BinarySearchFunc(m, key, func(e entry, k int) int { return cmp.Compare(e.key, k) })
}

// at returns the entry at index i as a query result, or none when i is out
// of range.
func (m model) at(i int) result {
	if i < 0 || i >= len(m) {
		return none
	}
	return result{m[i].key, m[i].value, true}
}

// opKind is an operation of the differential tests.
type opKind int

const (
	opPut opKind = iota
	opRemove
	opGet // also checks Contains
	opFloor
	opCeiling
	opRank
	opSelect // the index comes from the key, from -1 to Len()
	opMinMax
	opAll      // stops after key % (Len()+1) entries
	opBackward // likewise
	opClear
)

// kindOf maps a byte to an operation. Put and Remove are the most likely,
// so the list grows and shrinks; Clear is rare.
func kindOf(b byte) opKind {
	switch {
	case b < 90:
		return opPut
	case b < 140:
		return opRemove
	case b < 165:
		return opGet
	case b < 180:
		return opFloor
	case b < 195:
		return opCeiling
	case b < 210:
		return opRank
	case b < 225:
		return opSelect
	case b < 235:
		return opMinMax
	case b < 245:
		return opAll
	case b < 254:
		return opBackward
	default:
		return opClear
	}
}

// apply runs one operation on l and on the model m, and returns an error
// if a result differs or if l then breaks an invariant.
func apply(l *SkipList[int, string], m *model, kind opKind, key int, value string) error {
	i, found := m.search(key)
	switch kind {
	case opPut:
		l.Put(key, value)
		if found {
			(*m)[i].value = value
		} else {
			*m = slices.Insert(*m, i, entry{key, value})
		}
	case opRemove:
		if got := l.Remove(key); got != found {
			return fmt.Errorf("Remove(%d) = %v, want %v", key, got, found)
		}
		if found {
			*m = slices.Delete(*m, i, i+1)
		}
	case opGet:
		want := m.at(-1)
		if found {
			want = m.at(i)
		}
		if v, ok := l.Get(key); v != want.value || ok != want.ok {
			return fmt.Errorf("Get(%d) = (%q, %v), want (%q, %v)", key, v, ok, want.value, want.ok)
		}
		if got := l.Contains(key); got != found {
			return fmt.Errorf("Contains(%d) = %v, want %v", key, got, found)
		}
	case opFloor:
		j := i - 1
		if found {
			j = i
		}
		if got, want := res(l.Floor(key)), m.at(j); got != want {
			return fmt.Errorf("Floor(%d) = %v, want %v", key, got, want)
		}
	case opCeiling:
		if got, want := res(l.Ceiling(key)), m.at(i); got != want {
			return fmt.Errorf("Ceiling(%d) = %v, want %v", key, got, want)
		}
	case opRank:
		if got := l.Rank(key); got != i {
			return fmt.Errorf("Rank(%d) = %d, want %d", key, got, i)
		}
	case opSelect:
		j := key%(len(*m)+2) - 1
		if got, want := res(l.Select(j)), m.at(j); got != want {
			return fmt.Errorf("Select(%d) = %v, want %v", j, got, want)
		}
	case opMinMax:
		if got, want := res(l.Min()), m.at(0); got != want {
			return fmt.Errorf("Min() = %v, want %v", got, want)
		}
		if got, want := res(l.Max()), m.at(len(*m)-1); got != want {
			return fmt.Errorf("Max() = %v, want %v", got, want)
		}
	case opAll:
		n := key % (len(*m) + 1)
		if got, want := firstN(l.All(), n), (*m)[:n]; !slices.Equal(got, want) {
			return fmt.Errorf("the first %d entries of All = %v, want %v", n, got, want)
		}
	case opBackward:
		n := key % (len(*m) + 1)
		want := slices.Clone((*m)[len(*m)-n:])
		slices.Reverse(want)
		if got := firstN(l.Backward(), n); !slices.Equal(got, want) {
			return fmt.Errorf("the first %d entries of Backward = %v, want %v", n, got, want)
		}
	case opClear:
		l.Clear()
		*m = nil
	}
	if n := l.Len(); n != len(*m) {
		return fmt.Errorf("Len() = %d, want %d", n, len(*m))
	}
	return l.checkInvariants()
}

// firstN returns the first n entries seq yields, breaking out of the loop
// right after them.
func firstN(seq iter.Seq2[int, string], n int) []entry {
	got := []entry{}
	for k, v := range seq {
		if len(got) == n {
			break
		}
		got = append(got, entry{k, v})
	}
	return got
}

// sameContents returns an error if a full walk either way or String
// disagrees with m.
func sameContents(l *SkipList[int, string], m model) error {
	if got := firstN(l.All(), len(m)+1); !slices.Equal(got, m) {
		return fmt.Errorf("All = %v, want %v", got, m)
	}
	want := slices.Clone(m)
	slices.Reverse(want)
	if got := firstN(l.Backward(), len(m)+1); !slices.Equal(got, want) {
		return fmt.Errorf("Backward = %v, want %v", got, want)
	}
	asMap := map[int]string{}
	for _, e := range m {
		asMap[e.key] = e.value
	}
	if got, want := l.String(), fmt.Sprint(asMap); got != want {
		return fmt.Errorf("String() = %q, want %q", got, want)
	}
	return nil
}

func TestSkipListRandom(t *testing.T) {
	// A differential test against a sorted slice, covering every method.
	// The list grows to about 300 keys, is cleared halfway and grows again.
	rng := rand.New(rand.NewPCG(1, 2))
	l, m := NewSkipList[int, string](), &model{}
	const steps = 6000
	for step := range steps {
		kind := kindOf(byte(rng.IntN(254))) // anything but Clear
		if step == steps/2 {
			kind = opClear
		}
		if err := apply(l, m, kind, rng.IntN(500), strconv.Itoa(step)); err != nil {
			t.Fatalf("step %d, op %d: %v", step, kind, err)
		}
		if step%500 == 0 {
			if err := sameContents(l, *m); err != nil {
				t.Fatalf("step %d: %v", step, err)
			}
		}
	}
	if err := sameContents(l, *m); err != nil {
		t.Fatal(err)
	}
	if l.height < 3 {
		t.Errorf("height %d after %d steps, too flat to test the upper levels", l.height, steps)
	}
}

func TestSkipListRandomLevels(t *testing.T) {
	// TestSkipListRandom sees only the levels of the fixed seed. This test
	// reseeds the levels of many small lists, so tall nodes land first,
	// last, in a run, or several levels above the height at once.
	rng := rand.New(rand.NewPCG(1, 2))
	for seed := range uint64(300) {
		l, m := NewSkipList[int, string](), &model{}
		l.rng.Seed(1, seed)
		for step := range 200 {
			kind := kindOf(byte(rng.IntN(256)))
			if err := apply(l, m, kind, rng.IntN(40), strconv.Itoa(step)); err != nil {
				t.Fatalf("seed %d, step %d, op %d: %v", seed, step, kind, err)
			}
		}
		if err := sameContents(l, *m); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}
