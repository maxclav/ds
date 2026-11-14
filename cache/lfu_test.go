package cache

import (
	"cmp"
	"maps"
	"slices"
	"testing"
)

func (c *LFU[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkBuckets(t, c.items, c.buckets, c.capacity)
	if len(c.items) == 0 {
		return
	}
	lowest := slices.Min(slices.Collect(maps.Keys(c.buckets)))
	if c.minFreq > lowest || len(c.items) == c.capacity && c.minFreq != lowest {
		t.Fatalf("minFreq = %d, lowest frequency %d, %d of %d entries", c.minFreq, lowest, len(c.items), c.capacity)
	}
}

// checkBuckets checks what LFU and MFU share: the index, the capacity and
// that each non-empty bucket holds the entries used that many times.
func checkBuckets[K comparable, V any](t testing.TB, items map[K]*node[K, V], b buckets[K, V], capacity int) {
	t.Helper()
	checkIndex(t, items, b.byFreq()...)
	if len(items) > capacity {
		t.Fatalf("%d entries, capacity %d", len(items), capacity)
	}
	for f, l := range b {
		if l.len == 0 {
			t.Fatalf("bucket %d is empty", f)
		}
		for _, n := range checkList(t, "bucket", l) {
			if n.freq != f {
				t.Fatalf("key %v used %d times sits in bucket %d", n.key, n.freq, f)
			}
		}
	}
}

// naiveFreq models LFU and MFU by stamping each use with a clock tick.
type naiveFreq struct {
	capacity     int
	mostFrequent bool // MFU: evict the most used, ties the most recent
	tick         int
	s            []freqEntry
}

type freqEntry struct {
	pair
	freq, used int
}

// hotter orders entries the way String prints them: most used first, ties
// most recently used first.
func hotter(a, b freqEntry) int {
	return cmp.Or(cmp.Compare(b.freq, a.freq), cmp.Compare(b.used, a.used))
}

func (m *naiveFreq) find(key int) int {
	return slices.IndexFunc(m.s, func(e freqEntry) bool { return e.key == key })
}

func (m *naiveFreq) Get(key int) (int, bool) {
	i := m.find(key)
	if i < 0 {
		return 0, false
	}
	m.tick++
	m.s[i].freq++
	m.s[i].used = m.tick
	return m.s[i].value, true
}

func (m *naiveFreq) Put(key, value int) {
	if i := m.find(key); i >= 0 {
		m.s[i].value = value
		m.Get(key)
		return
	}
	if len(m.s) == m.capacity {
		victim := slices.MaxFunc(m.s, hotter) // coldest
		if m.mostFrequent {
			victim = slices.MinFunc(m.s, hotter)
		}
		m.Remove(victim.key)
	}
	m.tick++
	m.s = append(m.s, freqEntry{pair{key, value}, 1, m.tick})
}

func (m *naiveFreq) Remove(key int) bool {
	i := m.find(key)
	if i >= 0 {
		m.s = slices.Delete(m.s, i, i+1)
	}
	return i >= 0
}

func (m *naiveFreq) Len() int { return len(m.s) }
func (m *naiveFreq) Clear()   { m.s = nil }

func (m *naiveFreq) String() string {
	sorted := slices.SortedFunc(slices.Values(m.s), hotter)
	pairs := make([]pair, len(sorted))
	for i, e := range sorted {
		pairs[i] = e.pair
	}
	return format(pairs)
}

func lfuPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewLFU[int, int](capacity), &naiveFreq{capacity: capacity}
}

func TestLFU(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewLFU[int, int](capacity) }, 1, 2, 3, 10)
}

func TestLFUEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"LeetCode 460", NewLFU[int, int](2), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			hit(1, 1, "map[1:1 2:2]"),
			put(3, 3, "map[1:1 3:3]"), // 2 is the least used
			miss(2, "map[1:1 3:3]"),
			hit(3, 3, "map[3:3 1:1]"),
			put(4, 4, "map[3:3 4:4]"), // 1 and 3 tie, 1 is the least recent
			miss(1, "map[3:3 4:4]"),
			hit(3, 3, "map[3:3 4:4]"),
			hit(4, 4, "map[3:3 4:4]"),
		}},
		{"update counts, remove does not", NewLFU[int, int](3), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			put(1, 10, "map[1:10 3:3 2:2]"),
			hit(2, 2, "map[2:2 1:10 3:3]"),
			del(3, true, "map[2:2 1:10]"),
			put(4, 4, "map[2:2 1:10 4:4]"),
			put(5, 5, "map[2:2 1:10 5:5]"), // 4 is the only one used once
			hit(5, 5, "map[5:5 2:2 1:10]"),
			put(6, 6, "map[5:5 2:2 6:6]"), // all used twice, 1 is the least recent
			miss(1, "map[5:5 2:2 6:6]"),
		}},
		{"capacity 1", NewLFU[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			hit(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
		}},
	})
}

func TestLFURandom(t *testing.T) {
	testRandom(t, lfuPair, 1, 2, 3, 5, 8, 16)
}

func TestNewLFUPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewLFU", func() { NewLFU[int, int](capacity) })
	}
	if got := NewLFU[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
