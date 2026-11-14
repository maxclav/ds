package cache

import (
	"slices"
	"testing"
)

func (c *Sieve[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.queue)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
	if c.hand != nil && c.hand.list != &c.queue {
		t.Fatalf("hand points to key %v, which is not in the queue", c.hand.key)
	}
}

// naiveSieve models SIEVE with a slice, head (newest) first, and the hand
// kept as a key.
type naiveSieve struct {
	capacity int
	s        []sieveEntry
	hand     int
	hasHand  bool
}

type sieveEntry struct {
	pair
	visited bool
}

func (m *naiveSieve) find(key int) int {
	return slices.IndexFunc(m.s, func(e sieveEntry) bool { return e.key == key })
}

// setHand points the hand at m.s[i], or at nothing if i < 0.
func (m *naiveSieve) setHand(i int) {
	m.hasHand = i >= 0
	if m.hasHand {
		m.hand = m.s[i].key
	}
}

func (m *naiveSieve) Get(key int) (int, bool) {
	i := m.find(key)
	if i < 0 {
		return 0, false
	}
	m.s[i].visited = true
	return m.s[i].value, true
}

func (m *naiveSieve) Put(key, value int) {
	if i := m.find(key); i >= 0 {
		m.s[i].value = value
		m.s[i].visited = true
		return
	}
	if len(m.s) == m.capacity {
		i := len(m.s) - 1
		if m.hasHand {
			i = m.find(m.hand)
		}
		for m.s[i].visited {
			m.s[i].visited = false
			if i--; i < 0 {
				i = len(m.s) - 1
			}
		}
		m.setHand(i - 1)
		m.s = slices.Delete(m.s, i, i+1)
	}
	m.s = slices.Insert(m.s, 0, sieveEntry{pair: pair{key, value}})
}

func (m *naiveSieve) Remove(key int) bool {
	i := m.find(key)
	if i < 0 {
		return false
	}
	if m.hasHand && m.hand == key {
		m.setHand(i - 1)
	}
	m.s = slices.Delete(m.s, i, i+1)
	return true
}

func (m *naiveSieve) Len() int { return len(m.s) }

func (m *naiveSieve) Clear() {
	m.s = nil
	m.hasHand = false
}

func (m *naiveSieve) String() string {
	pairs := make([]pair, len(m.s))
	for i, e := range m.s {
		pairs[i] = e.pair
	}
	return format(pairs)
}

func sievePair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewSieve[int, int](capacity), &naiveSieve{capacity: capacity}
}

func TestSieve(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewSieve[int, int](capacity) }, 1, 2, 3, 10)
}

func TestSieveEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"the hand sieves visited entries", NewSieve[int, int](3), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[3:3 2:2 1:1]"),      // a hit moves nothing
			put(4, 4, "map[4:4 3:3 1:1]"),      // 1 is spared, 2 evicted
			miss(2, "map[4:4 3:3 1:1]"),        //
			hit(4, 4, "map[4:4 3:3 1:1]"),      //
			put(5, 5, "map[5:5 4:4 1:1]"),      // the hand resumes at 3
			put(6, 6, "map[6:6 4:4 1:1]"),      // 4 is spared, 5 evicted at the head
			put(7, 7, "map[7:7 6:6 4:4]"),      // the hand restarts at the tail
			hit(6, 6, ""),                      //
			hit(4, 4, ""),                      //
			hit(7, 7, "map[7:7 6:6 4:4]"),      //
			put(8, 8, "map[8:8 7:7 6:6]"),      // a full round, then 4 is evicted
			del(6, true, "map[8:8 7:7]"),       // the hand moves from 6 to 7
			put(7, 70, "map[8:8 7:70]"),        //
			put(9, 9, "map[9:9 8:8 7:70]"),     //
			put(10, 10, "map[10:10 9:9 7:70]"), // 7 is spared, 8 evicted
		}},
		{"capacity 1", NewSieve[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			hit(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
		}},
	})
}

func TestNewSievePanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewSieve", func() { NewSieve[int, int](capacity) })
	}
	if got := NewSieve[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}

func TestSieveRandom(t *testing.T) {
	testRandom(t, sievePair, 1, 2, 3, 5, 8, 16)
}
