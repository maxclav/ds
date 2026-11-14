package cache

import (
	"math"
	"slices"
	"testing"
)

func (c *SLRU[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.protected, &c.probation)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
	if c.protected.len > c.protectedCap {
		t.Fatalf("%d protected entries, protected size %d", c.protected.len, c.protectedCap)
	}
}

// naiveSLRU models SLRU with two slices, most recent first.
type naiveSLRU struct {
	capacity, protectedCap int
	probation, protected   []pair
}

func (m *naiveSLRU) Get(key int) (int, bool) {
	var p pair
	if i := indexOf(m.protected, key); i >= 0 {
		p = m.protected[i]
		m.protected = slices.Delete(m.protected, i, i+1)
	} else if i := indexOf(m.probation, key); i >= 0 {
		p = m.probation[i]
		m.probation = slices.Delete(m.probation, i, i+1)
	} else {
		return 0, false
	}
	m.protected = slices.Insert(m.protected, 0, p)
	if last := len(m.protected) - 1; last >= m.protectedCap {
		m.probation = slices.Insert(m.probation, 0, m.protected[last])
		m.protected = m.protected[:last]
	}
	return p.value, true
}

func (m *naiveSLRU) Put(key, value int) {
	for _, s := range [][]pair{m.protected, m.probation} {
		if i := indexOf(s, key); i >= 0 {
			s[i].value = value
			m.Get(key)
			return
		}
	}
	if m.Len() == m.capacity {
		m.probation = m.probation[:len(m.probation)-1]
	}
	m.probation = slices.Insert(m.probation, 0, pair{key, value})
}

func (m *naiveSLRU) Remove(key int) bool {
	if i := indexOf(m.protected, key); i >= 0 {
		m.protected = slices.Delete(m.protected, i, i+1)
		return true
	}
	if i := indexOf(m.probation, key); i >= 0 {
		m.probation = slices.Delete(m.probation, i, i+1)
		return true
	}
	return false
}

func (m *naiveSLRU) Len() int       { return len(m.protected) + len(m.probation) }
func (m *naiveSLRU) Clear()         { m.protected, m.probation = nil, nil }
func (m *naiveSLRU) String() string { return format(m.protected, m.probation) }

func slruPair(capacity int) (Cache[int, int], Cache[int, int]) {
	c := NewSLRU[int, int](capacity)
	return c, &naiveSLRU{capacity: capacity, protectedCap: c.protectedCap}
}

func TestSLRU(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewSLRU[int, int](capacity) }, 2, 3, 10)
}

func TestSLRUEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"probation then protection", NewSLRUSize[int, int](2, 2), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[1:1 3:3 2:2]"),
			hit(2, 2, "map[2:2 1:1 3:3]"),
			hit(3, 3, "map[3:3 2:2 1:1]"), // 1 is demoted to probation
			put(4, 4, "map[3:3 2:2 4:4 1:1]"),
			put(5, 5, "map[3:3 2:2 5:5 4:4]"), // 1 is the oldest on probation
			miss(1, "map[3:3 2:2 5:5 4:4]"),
			hit(2, 2, "map[2:2 3:3 5:5 4:4]"),
			put(4, 40, "map[4:40 2:2 3:3 5:5]"), // 3 is demoted
			del(2, true, "map[4:40 3:3 5:5]"),
			put(6, 6, "map[4:40 6:6 3:3 5:5]"),
			put(7, 7, "map[4:40 7:7 6:6 3:3]"),
		}},
		{"capacity 2", NewSLRU[int, int](2), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			hit(1, 1, "map[1:1 2:2]"),
			put(3, 3, "map[1:1 3:3]"),
			hit(3, 3, "map[3:3 1:1]"),
			put(4, 4, "map[3:3 4:4]"),
		}},
	})
}

func TestNewSLRUSizes(t *testing.T) {
	tests := []struct {
		capacity, protected int
	}{
		{2, 1}, {3, 2}, {5, 4}, {9, 8}, {10, 8}, {100, 80},
	}
	for _, tt := range tests {
		c := NewSLRU[int, int](tt.capacity)
		if c.Cap() != tt.capacity || c.protectedCap != tt.protected {
			t.Errorf("NewSLRU(%d): Cap() = %d, protected %d, want %d, %d",
				tt.capacity, c.Cap(), c.protectedCap, tt.capacity, tt.protected)
		}
	}
	if c := NewSLRUSize[int, int](3, 4); c.Cap() != 7 || c.protectedCap != 4 {
		t.Errorf("NewSLRUSize(3, 4): Cap() = %d, protected %d, want 7, 4", c.Cap(), c.protectedCap)
	}
	for _, capacity := range []int{1, 0, -1} {
		mustPanic(t, "NewSLRU", func() { NewSLRU[int, int](capacity) })
	}
	for _, sizes := range [][2]int{{0, 1}, {1, 0}, {-1, 5}, {math.MaxInt, 1}, {1, math.MaxInt}} {
		mustPanic(t, "NewSLRUSize", func() { NewSLRUSize[int, int](sizes[0], sizes[1]) })
	}
}

func TestSLRURandom(t *testing.T) {
	testRandom(t, slruPair, 2, 3, 5, 8, 16)
}
