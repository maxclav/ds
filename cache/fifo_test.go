package cache

import "testing"

func (c *FIFO[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.queue)
	if len(c.items) > c.capacity {
		t.Fatalf("%d entries, capacity %d", len(c.items), c.capacity)
	}
}

func fifoPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewFIFO[int, int](capacity), &naiveList{capacity: capacity}
}

func TestFIFO(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewFIFO[int, int](capacity) }, 1, 2, 3, 10)
}

func TestFIFOEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"evicts the oldest inserted", NewFIFO[int, int](3), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[3:3 2:2 1:1]"),
			put(1, 10, "map[3:3 2:2 1:10]"),
			put(4, 4, "map[4:4 3:3 2:2]"),
			miss(1, "map[4:4 3:3 2:2]"),
			del(3, true, "map[4:4 2:2]"),
			del(3, false, "map[4:4 2:2]"),
			put(5, 5, "map[5:5 4:4 2:2]"),
			put(6, 6, "map[6:6 5:5 4:4]"),
		}},
		{"capacity 1", NewFIFO[int, int](1), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2]"),
			miss(1, "map[2:2]"),
			put(2, 20, "map[2:20]"),
		}},
	})
}

func TestFIFORandom(t *testing.T) {
	testRandom(t, fifoPair, 1, 2, 3, 5, 8, 16)
}

func TestNewFIFOPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewFIFO", func() { NewFIFO[int, int](capacity) })
	}
	if got := NewFIFO[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
