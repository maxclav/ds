package cache

import "testing"

func (c *LRU[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.order)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
}

func lruPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewLRU[int, int](capacity), &naiveList{capacity: capacity, recency: true}
}

func TestLRU(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewLRU[int, int](capacity) }, 1, 2, 3, 10)
}

func TestLRUEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"LeetCode 146", NewLRU[int, int](2), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			hit(1, 1, "map[1:1 2:2]"),
			put(3, 3, "map[3:3 1:1]"), // evicts 2
			miss(2, "map[3:3 1:1]"),
			put(4, 4, "map[4:4 3:3]"), // evicts 1
			miss(1, "map[4:4 3:3]"),
			hit(3, 3, "map[3:3 4:4]"),
			hit(4, 4, "map[4:4 3:3]"),
		}},
		{"update is a use, remove is not", NewLRU[int, int](3), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			put(1, 10, "map[1:10 3:3 2:2]"),
			put(4, 4, "map[4:4 1:10 3:3]"),
			miss(2, "map[4:4 1:10 3:3]"),
			del(1, true, "map[4:4 3:3]"),
			put(5, 5, "map[5:5 4:4 3:3]"),
			put(6, 6, "map[6:6 5:5 4:4]"),
		}},
		{"capacity 1", NewLRU[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			hit(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
		}},
	})
}

func TestLRURandom(t *testing.T) {
	testRandom(t, lruPair, 1, 2, 3, 5, 8, 16)
}

func TestNewLRUPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewLRU", func() { NewLRU[int, int](capacity) })
	}
	if got := NewLRU[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
