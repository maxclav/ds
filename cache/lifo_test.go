package cache

import "testing"

func (c *LIFO[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.stack)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
}

func lifoPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewLIFO[int, int](capacity), &naiveList{capacity: capacity, evictNewest: true}
}

func TestLIFO(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewLIFO[int, int](capacity) }, 1, 2, 3, 10)
}

func TestLIFOEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"evicts the newest inserted", NewLIFO[int, int](3), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[3:3 2:2 1:1]"),
			put(3, 30, "map[3:30 2:2 1:1]"),
			put(4, 4, "map[4:4 2:2 1:1]"),
			put(5, 5, "map[5:5 2:2 1:1]"),
			miss(4, "map[5:5 2:2 1:1]"),
			del(2, true, "map[5:5 1:1]"),
			put(6, 6, "map[6:6 5:5 1:1]"),
			put(7, 7, "map[7:7 5:5 1:1]"),
		}},
		{"capacity 1", NewLIFO[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
		}},
	})
}

func TestLIFORandom(t *testing.T) {
	testRandom(t, lifoPair, 1, 2, 3, 5, 8, 16)
}

func TestNewLIFOPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewLIFO", func() { NewLIFO[int, int](capacity) })
	}
	if got := NewLIFO[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
