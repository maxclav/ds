package cache

import "testing"

func (c *MRU[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.order)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
}

func mruPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewMRU[int, int](capacity), &naiveList{capacity: capacity, recency: true, evictNewest: true}
}

func TestMRU(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewMRU[int, int](capacity) }, 1, 2, 3, 10)
}

func TestMRUEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"evicts the most recently used", NewMRU[int, int](3), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[1:1 3:3 2:2]"),
			put(4, 4, "map[4:4 3:3 2:2]"), // evicts 1
			miss(1, "map[4:4 3:3 2:2]"),
			put(2, 20, "map[2:20 4:4 3:3]"),
			put(5, 5, "map[5:5 4:4 3:3]"), // evicts 2
			del(4, true, "map[5:5 3:3]"),
			put(6, 6, "map[6:6 5:5 3:3]"),
			put(7, 7, "map[7:7 5:5 3:3]"), // evicts 6
		}},
		{"capacity 1", NewMRU[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
		}},
	})
}

func TestMRURandom(t *testing.T) {
	testRandom(t, mruPair, 1, 2, 3, 5, 8, 16)
}

func TestNewMRUPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewMRU", func() { NewMRU[int, int](capacity) })
	}
	if got := NewMRU[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
