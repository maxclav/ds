package cache

import (
	"slices"
	"testing"
)

func (c *TwoQueue[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.am, &c.a1in, &c.a1out)
	checkGhosts(t, &c.a1out)
	if c.Len() > c.capacity {
		t.Fatalf("%d entries, capacity %d", c.Len(), c.capacity)
	}
	if c.a1out.len > c.kout {
		t.Fatalf("%d ghost keys, A1out size %d", c.a1out.len, c.kout)
	}
}

// naiveTwoQueue models 2Q with slices, newest first.
type naiveTwoQueue struct {
	capacity, kin, kout int
	a1in, am            []pair
	a1out               []int
}

func (m *naiveTwoQueue) Get(key int) (int, bool) {
	if i := indexOf(m.am, key); i >= 0 {
		p := m.am[i]
		m.am = slices.Insert(slices.Delete(m.am, i, i+1), 0, p)
		return p.value, true
	}
	if i := indexOf(m.a1in, key); i >= 0 {
		return m.a1in[i].value, true
	}
	return 0, false
}

func (m *naiveTwoQueue) Put(key, value int) {
	if i := indexOf(m.am, key); i >= 0 {
		m.am[i].value = value
		m.Get(key)
		return
	}
	if i := indexOf(m.a1in, key); i >= 0 {
		m.a1in[i].value = value
		return
	}
	if i := slices.Index(m.a1out, key); i >= 0 {
		m.a1out = slices.Delete(m.a1out, i, i+1)
		m.reclaim()
		m.am = slices.Insert(m.am, 0, pair{key, value})
		return
	}
	m.reclaim()
	m.a1in = slices.Insert(m.a1in, 0, pair{key, value})
}

func (m *naiveTwoQueue) reclaim() {
	if m.Len() < m.capacity {
		return
	}
	if len(m.a1in) > m.kin || len(m.am) == 0 {
		y := m.a1in[len(m.a1in)-1]
		m.a1in = m.a1in[:len(m.a1in)-1]
		m.a1out = slices.Insert(m.a1out, 0, y.key)
		if len(m.a1out) > m.kout {
			m.a1out = m.a1out[:m.kout]
		}
		return
	}
	m.am = m.am[:len(m.am)-1]
}

func (m *naiveTwoQueue) Remove(key int) bool {
	if i := indexOf(m.am, key); i >= 0 {
		m.am = slices.Delete(m.am, i, i+1)
		return true
	}
	if i := indexOf(m.a1in, key); i >= 0 {
		m.a1in = slices.Delete(m.a1in, i, i+1)
		return true
	}
	if i := slices.Index(m.a1out, key); i >= 0 {
		m.a1out = slices.Delete(m.a1out, i, i+1)
	}
	return false
}

func (m *naiveTwoQueue) Len() int       { return len(m.a1in) + len(m.am) }
func (m *naiveTwoQueue) Clear()         { m.a1in, m.am, m.a1out = nil, nil, nil }
func (m *naiveTwoQueue) String() string { return format(m.am, m.a1in) }

func twoQueuePair(capacity int) (Cache[int, int], Cache[int, int]) {
	c := NewTwoQueue[int, int](capacity)
	return c, &naiveTwoQueue{capacity: capacity, kin: c.kin, kout: c.kout}
}

func TestTwoQueue(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewTwoQueue[int, int](capacity) }, 1, 2, 3, 10)
}

func TestTwoQueueEviction(t *testing.T) {
	// Capacity 4: A1in share 1, A1out holds 2 ghost keys.
	runScenarios(t, []scenario{
		{"A1in, A1out and Am", NewTwoQueue[int, int](4), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, ""),
			put(4, 4, "map[4:4 3:3 2:2 1:1]"),
			hit(1, 1, "map[4:4 3:3 2:2 1:1]"),     // a hit in A1in moves nothing
			put(5, 5, "map[5:5 4:4 3:3 2:2]"),     // 1 goes to A1out
			miss(1, "map[5:5 4:4 3:3 2:2]"),       // a ghost has no value
			put(6, 6, "map[6:6 5:5 4:4 3:3]"),     // A1out = 2 1
			put(1, 10, "map[1:10 6:6 5:5 4:4]"),   // ghost 1 enters Am, A1out = 3 2
			put(7, 7, "map[1:10 7:7 6:6 5:5]"),    // A1out = 4 3, 2 is forgotten
			put(2, 2, "map[1:10 2:2 7:7 6:6]"),    // so 2 enters A1in again
			put(4, 40, "map[4:40 1:10 2:2 7:7]"),  // ghost 4 enters Am, A1out = 6 5
			put(8, 8, "map[4:40 1:10 8:8 2:2]"),   // A1out = 7 6
			put(6, 60, "map[6:60 4:40 1:10 8:8]"), // A1in is down to its share
			put(9, 9, "map[6:60 4:40 9:9 8:8]"),   // so Am loses 1 for good
			miss(1, "map[6:60 4:40 9:9 8:8]"),
			put(1, 1, "map[6:60 4:40 1:1 9:9]"), // 1 was not remembered
			hit(9, 9, "map[6:60 4:40 1:1 9:9]"),
			hit(4, 40, "map[4:40 6:60 1:1 9:9]"),
			del(8, false, "map[4:40 6:60 1:1 9:9]"), // forgets ghost 8
			put(8, 80, "map[4:40 6:60 8:80 1:1]"),   // so 8 enters A1in
			del(6, true, "map[4:40 8:80 1:1]"),
			put(2, 20, "map[2:20 4:40 8:80 1:1]"), // ghost 2, room left: no eviction
		}},
		{"capacity 1", NewTwoQueue[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),   // 1 goes to A1out
			put(1, 10, "map[1:10]"), // ghost 1 enters Am, 2 goes to A1out
			put(3, 3, "map[3:3]"),   // Am loses 1, 3 enters A1in
			put(2, 20, "map[2:20]"), // ghost 2 enters Am
			miss(3, "map[2:20]"),
		}},
	})
}

func TestNewTwoQueueSizes(t *testing.T) {
	tests := []struct{ capacity, kin, kout int }{
		{1, 1, 1}, {2, 1, 1}, {4, 1, 2}, {8, 2, 4}, {100, 25, 50},
	}
	for _, tt := range tests {
		c := NewTwoQueue[int, int](tt.capacity)
		if c.Cap() != tt.capacity || c.kin != tt.kin || c.kout != tt.kout {
			t.Errorf("NewTwoQueue(%d): Cap() = %d, kin %d, kout %d, want %d, %d, %d",
				tt.capacity, c.Cap(), c.kin, c.kout, tt.capacity, tt.kin, tt.kout)
		}
	}
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewTwoQueue", func() { NewTwoQueue[int, int](capacity) })
	}
}

func TestTwoQueueRandom(t *testing.T) {
	testRandom(t, twoQueuePair, 1, 2, 3, 4, 5, 8, 16)
}
