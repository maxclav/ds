package cache

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/maxclav/ds/container"
)

// testCache checks the contract every policy shares, once per capacity.
func testCache(t *testing.T, newCache func(capacity int) Cache[int, int], capacities ...int) {
	for _, capacity := range capacities {
		t.Run(fmt.Sprintf("capacity=%d", capacity), func(t *testing.T) {
			testContract(t, func() Cache[int, int] { return newCache(capacity) }, capacity)
		})
	}
}

func testContract(t *testing.T, newCache func() Cache[int, int], capacity int) {
	t.Run("Empty", func(t *testing.T) {
		c := newCache()
		if got := c.Len(); got != 0 {
			t.Errorf("Len() = %d, want 0", got)
		}
		if v, ok := c.Get(1); ok || v != 0 {
			t.Errorf("Get(1) = %d, %t, want 0, false", v, ok)
		}
		if c.Remove(1) {
			t.Error("Remove(1) = true, want false")
		}
		if got := c.String(); got != "map[]" {
			t.Errorf("String() = %q, want %q", got, "map[]")
		}
	})

	t.Run("Cap", func(t *testing.T) {
		c, ok := newCache().(interface{ Cap() int })
		if !ok {
			t.Fatal("no Cap method")
		}
		if got := c.Cap(); got != capacity {
			t.Errorf("Cap() = %d, want %d", got, capacity)
		}
	})

	t.Run("Fill", func(t *testing.T) {
		c := newCache()
		want := map[int]int{}
		for k := range capacity {
			c.Put(k, 10*k)
			want[k] = 10 * k
			if got := c.Len(); got != k+1 {
				t.Fatalf("Len() = %d after %d puts, want %d", got, k+1, k+1)
			}
		}
		for k, v := range want {
			if got, ok := c.Get(k); !ok || got != v {
				t.Errorf("Get(%d) = %d, %t, want %d, true", k, got, ok, v)
			}
		}
		checkString(t, c, want)
	})

	t.Run("Update", func(t *testing.T) {
		c := newCache()
		c.Put(1, 10)
		c.Put(1, 11)
		if got, ok := c.Get(1); !ok || got != 11 {
			t.Errorf("Get(1) = %d, %t, want 11, true", got, ok)
		}
		if got := c.Len(); got != 1 {
			t.Errorf("Len() = %d, want 1", got)
		}
		if got := c.String(); got != "map[1:11]" {
			t.Errorf("String() = %q, want %q", got, "map[1:11]")
		}
	})

	t.Run("CapacityRespected", func(t *testing.T) {
		c := newCache()
		for k := range 4 * capacity {
			c.Put(k, -k)
			if got, want := c.Len(), min(k+1, capacity); got != want {
				t.Fatalf("Len() = %d after %d puts, want %d", got, k+1, want)
			}
			if got, ok := c.Get(k); !ok || got != -k {
				t.Fatalf("Get(%d) = %d, %t right after Put, want %d, true", k, got, ok, -k)
			}
		}
		present := 0
		for k := range 4 * capacity {
			if got, ok := c.Get(k); ok {
				present++
				if got != -k {
					t.Errorf("Get(%d) = %d, want %d", k, got, -k)
				}
			}
		}
		if present != capacity {
			t.Errorf("%d keys present, want %d", present, capacity)
		}
	})

	t.Run("Remove", func(t *testing.T) {
		c := newCache()
		for k := range capacity {
			c.Put(k, k)
		}
		for k := range capacity {
			if !c.Remove(k) {
				t.Fatalf("Remove(%d) = false, want true", k)
			}
			if c.Remove(k) {
				t.Fatalf("second Remove(%d) = true, want false", k)
			}
			if _, ok := c.Get(k); ok {
				t.Fatalf("Get(%d) found a removed key", k)
			}
			if got, want := c.Len(), capacity-k-1; got != want {
				t.Fatalf("Len() = %d, want %d", got, want)
			}
		}
		if got := c.String(); got != "map[]" {
			t.Errorf("String() = %q, want %q", got, "map[]")
		}
	})

	t.Run("RemoveMakesRoom", func(t *testing.T) {
		// After a Remove, the next new key must not evict anything.
		c := newCache()
		for k := range 3 * capacity {
			c.Put(k, k)
		}
		want := map[int]int{}
		for k := range 3 * capacity {
			if v, ok := c.Get(k); ok {
				want[k] = v
			}
		}
		victim := slices.Min(slices.Collect(maps.Keys(want)))
		c.Remove(victim)
		delete(want, victim)
		c.Put(-1, -1)
		want[-1] = -1
		checkString(t, c, want)
	})

	t.Run("ClearThenReuse", func(t *testing.T) {
		c := newCache()
		for k := range 3 * capacity {
			c.Put(k, k)
			c.Get(k)
		}
		c.Clear()
		if got := c.Len(); got != 0 {
			t.Errorf("Len() = %d after Clear, want 0", got)
		}
		if got := c.String(); got != "map[]" {
			t.Errorf("String() = %q after Clear, want %q", got, "map[]")
		}
		for k := range 3 * capacity {
			if _, ok := c.Get(k); ok {
				t.Fatalf("Get(%d) found a key after Clear", k)
			}
		}
		want := map[int]int{}
		for k := range capacity {
			c.Put(100+k, k)
			want[100+k] = k
		}
		checkString(t, c, want)
	})

	t.Run("String", func(t *testing.T) {
		c := newCache()
		c.Put(7, 70)
		if got := c.String(); got != "map[7:70]" {
			t.Errorf("String() = %q, want %q", got, "map[7:70]")
		}
		if got := fmt.Sprint(c); got != "map[7:70]" {
			t.Errorf("fmt.Sprint = %q, want %q", got, "map[7:70]")
		}
	})
}

// checkString checks that c holds exactly want, in any order.
func checkString(t *testing.T, c Cache[int, int], want map[int]int) {
	t.Helper()
	if got := c.Len(); got != len(want) {
		t.Errorf("Len() = %d, want %d", got, len(want))
	}
	got := strings.Fields(strings.TrimSuffix(strings.TrimPrefix(c.String(), "map["), "]"))
	var wantPairs []string
	for k, v := range want {
		wantPairs = append(wantPairs, fmt.Sprintf("%d:%d", k, v))
	}
	slices.Sort(got)
	slices.Sort(wantPairs)
	if !slices.Equal(got, wantPairs) {
		t.Errorf("String() holds %v, want %v", got, wantPairs)
	}
}

// mustPanic checks that f panics with a message prefixed by the package name.
func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "cache: ") {
			t.Errorf("%s: recovered %v, want a panic starting with %q", name, r, "cache: ")
		}
	}()
	f()
}

// step is one operation of a hand-written scenario.
type step struct {
	op    string // "put", "get" or "remove"
	key   int
	value int    // put: the value stored; get: the value expected
	ok    bool   // get and remove: the result expected
	want  string // String() expected after the step, unchecked when empty
}

func put(k, v int, want string) step       { return step{op: "put", key: k, value: v, want: want} }
func hit(k, v int, want string) step       { return step{op: "get", key: k, value: v, ok: true, want: want} }
func miss(k int, want string) step         { return step{op: "get", key: k, want: want} }
func del(k int, ok bool, want string) step { return step{op: "remove", key: k, ok: ok, want: want} }

// scenario is a hand-written sequence of steps on a fresh cache.
type scenario struct {
	name  string
	cache Cache[int, int]
	steps []step
}

// runScenarios plays each scenario and checks every result and every
// expected String, plus the cache invariants after each step.
func runScenarios(t *testing.T, scenarios []scenario) {
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			c := sc.cache
			for i, s := range sc.steps {
				switch s.op {
				case "put":
					c.Put(s.key, s.value)
				case "get":
					if v, ok := c.Get(s.key); v != s.value || ok != s.ok {
						t.Fatalf("step %d: Get(%d) = %d, %t, want %d, %t", i, s.key, v, ok, s.value, s.ok)
					}
				case "remove":
					if ok := c.Remove(s.key); ok != s.ok {
						t.Fatalf("step %d: Remove(%d) = %t, want %t", i, s.key, ok, s.ok)
					}
				}
				if got := c.String(); s.want != "" && got != s.want {
					t.Fatalf("step %d (%s %d): String() = %q, want %q", i, s.op, s.key, got, s.want)
				}
				checkInvariants(t, c)
			}
		})
	}
}

// invariantChecker is implemented, in the test files, by every policy.
type invariantChecker interface {
	checkInvariants(t testing.TB)
}

func checkInvariants(t testing.TB, c Cache[int, int]) {
	t.Helper()
	if ic, ok := c.(invariantChecker); ok {
		ic.checkInvariants(t)
	}
}

// checkList checks the links of l and returns its nodes from front to back.
func checkList[K comparable, V any](t testing.TB, name string, l *list[K, V]) []*node[K, V] {
	t.Helper()
	if l.root.next == nil {
		if l.len != 0 {
			t.Fatalf("%s: uninitialized list with len %d", name, l.len)
		}
		return nil
	}
	var nodes []*node[K, V]
	prev := &l.root
	for n := l.root.next; n != &l.root; n = n.next {
		if n.prev != prev {
			t.Fatalf("%s: broken prev link at key %v", name, n.key)
		}
		if n.list != l {
			t.Fatalf("%s: key %v points to the wrong list", name, n.key)
		}
		nodes = append(nodes, n)
		if len(nodes) > l.len {
			t.Fatalf("%s: more nodes than len %d", name, l.len)
		}
		prev = n
	}
	if l.root.prev != prev {
		t.Fatalf("%s: root.prev is not the last node", name)
	}
	if len(nodes) != l.len {
		t.Fatalf("%s: %d nodes, len %d", name, len(nodes), l.len)
	}
	return nodes
}

// checkIndex checks that items indexes exactly the nodes of lists.
func checkIndex[K comparable, V any](t testing.TB, items map[K]*node[K, V], lists ...*list[K, V]) {
	t.Helper()
	count := 0
	for i, l := range lists {
		for _, n := range checkList(t, fmt.Sprintf("list %d", i), l) {
			if items[n.key] != n {
				t.Fatalf("key %v of list %d is not indexed", n.key, i)
			}
			count++
		}
	}
	if count != len(items) {
		t.Fatalf("index holds %d keys, lists hold %d", len(items), count)
	}
}

// checkGhosts checks that ghost nodes hold no value.
func checkGhosts[K comparable, V any](t testing.TB, ghosts ...*list[K, V]) {
	t.Helper()
	var zero V
	for _, l := range ghosts {
		for n := l.front(); n != nil && n != &l.root; n = n.next {
			if any(n.value) != any(zero) {
				t.Fatalf("ghost key %v holds value %v", n.key, n.value)
			}
		}
	}
}

// Differential testing: the same operations go to a policy and to a naive
// model of it built on slices, and every result must match.

const (
	opPut = iota
	opGet
	opRemove
	opClear
)

type op struct {
	kind       int
	key, value int
}

func (o op) String() string {
	return [...]string{"Put", "Get", "Remove", "Clear"}[o.kind] + fmt.Sprintf("(%d)", o.key)
}

// pairFunc returns a fresh policy and a fresh naive model of it.
type pairFunc func(capacity int) (got, want Cache[int, int])

// diff applies ops to got and want and fails at the first difference in a
// result, Len or String, checking got's invariants after every operation.
func diff(t testing.TB, got, want Cache[int, int], ops []op) {
	t.Helper()
	for i, o := range ops {
		switch o.kind {
		case opPut:
			got.Put(o.key, o.value)
			want.Put(o.key, o.value)
		case opGet:
			gv, gok := got.Get(o.key)
			wv, wok := want.Get(o.key)
			if gv != wv || gok != wok {
				t.Fatalf("op %d %v: got %d, %t, want %d, %t", i, o, gv, gok, wv, wok)
			}
		case opRemove:
			if gok, wok := got.Remove(o.key), want.Remove(o.key); gok != wok {
				t.Fatalf("op %d %v: got %t, want %t", i, o, gok, wok)
			}
		case opClear:
			got.Clear()
			want.Clear()
		}
		if g, w := got.Len(), want.Len(); g != w {
			t.Fatalf("op %d %v: Len() = %d, want %d", i, o, g, w)
		}
		if g, w := got.String(), want.String(); g != w {
			t.Fatalf("op %d %v: String() = %s, want %s", i, o, g, w)
		}
		checkInvariants(t, got)
	}
}

// testRandom runs random operations on small key ranges, so that hits,
// evictions and ghost hits are all frequent.
func testRandom(t *testing.T, newPair pairFunc, capacities ...int) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, capacity := range capacities {
		t.Run(fmt.Sprintf("capacity=%d", capacity), func(t *testing.T) {
			got, want := newPair(capacity)
			ops := make([]op, 3000)
			for i := range ops {
				o := op{key: r.IntN(3*capacity + 2), value: i}
				switch x := r.IntN(100); {
				case x < 45:
					o.kind = opPut
				case x < 85:
					o.kind = opGet
				case x < 99:
					o.kind = opRemove
				default:
					o.kind = opClear
				}
				ops[i] = o
			}
			diff(t, got, want, ops)
		})
	}
}

// pair is one entry of a naive model.
type pair struct{ key, value int }

func indexOf(s []pair, key int) int {
	return slices.IndexFunc(s, func(p pair) bool { return p.key == key })
}

// format prints the pairs of the slices in order, like the policies' String.
func format(lists ...[]pair) string {
	return container.String2(func(yield func(int, int) bool) {
		for _, s := range lists {
			for _, p := range s {
				if !yield(p.key, p.value) {
					return
				}
			}
		}
	})
}

// naiveList models FIFO, LIFO, LRU and MRU with a slice kept newest first.
type naiveList struct {
	capacity    int
	recency     bool // a use moves the entry to the front (LRU, MRU)
	evictNewest bool // evict the front rather than the back (LIFO, MRU)
	s           []pair
}

func (m *naiveList) Get(key int) (int, bool) {
	i := indexOf(m.s, key)
	if i < 0 {
		return 0, false
	}
	p := m.s[i]
	if m.recency {
		m.s = slices.Insert(slices.Delete(m.s, i, i+1), 0, p)
	}
	return p.value, true
}

func (m *naiveList) Put(key, value int) {
	if i := indexOf(m.s, key); i >= 0 {
		m.s[i].value = value
		m.Get(key)
		return
	}
	if len(m.s) == m.capacity {
		if m.evictNewest {
			m.s = m.s[1:]
		} else {
			m.s = m.s[:len(m.s)-1]
		}
	}
	m.s = slices.Insert(m.s, 0, pair{key, value})
}

func (m *naiveList) Remove(key int) bool {
	i := indexOf(m.s, key)
	if i >= 0 {
		m.s = slices.Delete(m.s, i, i+1)
	}
	return i >= 0
}

func (m *naiveList) Len() int       { return len(m.s) }
func (m *naiveList) Clear()         { m.s = nil }
func (m *naiveList) String() string { return format(m.s) }

func TestList(t *testing.T) {
	var l list[int, string]
	if l.front() != nil || l.back() != nil {
		t.Fatal("zero list is not empty")
	}
	nodes := make([]*node[int, string], 3)
	for i := range nodes {
		nodes[i] = &node[int, string]{key: i}
		l.pushFront(nodes[i]) // l = 2 1 0
	}
	if l.front() != nodes[2] || l.back() != nodes[0] {
		t.Fatal("front or back is wrong")
	}
	if l.before(nodes[0]) != nodes[1] || l.before(nodes[2]) != nil {
		t.Fatal("before is wrong")
	}
	l.moveToFront(nodes[0]) // l = 0 2 1
	var other list[int, string]
	other.moveToFront(nodes[2]) // l = 0 1, other = 2
	if got := container.String2(entries(&l, &other)); got != "map[0: 1: 2:]" {
		t.Fatalf("entries = %q, want %q", got, "map[0: 1: 2:]")
	}
	for range entries(&l, &other) {
		break // stops cleanly
	}
	checkList(t, "l", &l)
	checkList(t, "other", &other)
	l.remove(nodes[1])
	l.remove(nodes[0])
	if l.len != 0 || l.front() != nil || nodes[0].list != nil {
		t.Fatal("list not empty after removing every node")
	}
	checkList(t, "l", &l)
}

// A capacity is a bound, not a size: building a cache must not allocate room
// for every entry up front, or a huge capacity would exhaust memory.
func TestConstructorsAllocateLazily(t *testing.T) {
	for _, p := range policies {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		p.new(1 << 20)
		runtime.ReadMemStats(&after)
		if got := after.TotalAlloc - before.TotalAlloc; got > 1<<16 {
			t.Errorf("%s: building a cache of capacity 1<<20 allocated %d bytes", p.name, got)
		}
	}
}

// The zero value has no capacity: a Put must panic with a clear message
// rather than dereference a nil pointer.
func TestZeroValuePanics(t *testing.T) {
	zeros := map[string]Cache[int, int]{
		"FIFO":     new(FIFO[int, int]),
		"LIFO":     new(LIFO[int, int]),
		"LRU":      new(LRU[int, int]),
		"MRU":      new(MRU[int, int]),
		"LFU":      new(LFU[int, int]),
		"MFU":      new(MFU[int, int]),
		"SLRU":     new(SLRU[int, int]),
		"TwoQueue": new(TwoQueue[int, int]),
		"ARC":      new(ARC[int, int]),
		"Sieve":    new(Sieve[int, int]),
	}
	for name, c := range zeros {
		mustPanic(t, name+".Put", func() { c.Put(1, 1) })
	}
}
