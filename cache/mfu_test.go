package cache

import (
	"maps"
	"slices"
	"testing"
)

func (c *MFU[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkBuckets(t, c.items, c.buckets, c.capacity)
	highest := 0
	if len(c.buckets) > 0 {
		highest = slices.Max(slices.Collect(maps.Keys(c.buckets)))
	}
	if c.maxFreq != highest {
		t.Fatalf("maxFreq = %d, highest frequency %d", c.maxFreq, highest)
	}
}

func mfuPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewMFU[int, int](capacity), &naiveFreq{capacity: capacity, mostFrequent: true}
}

func TestMFU(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewMFU[int, int](capacity) }, 1, 2, 3, 10)
}

func TestMFUEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"evicts the most frequently used", NewMFU[int, int](3), []step{
			put(1, 1, ""),
			put(2, 2, ""),
			put(3, 3, "map[3:3 2:2 1:1]"),
			hit(1, 1, "map[1:1 3:3 2:2]"),
			put(4, 4, "map[4:4 3:3 2:2]"), // 1 is the most used
			miss(1, "map[4:4 3:3 2:2]"),
			put(5, 5, "map[5:5 3:3 2:2]"), // all used once, 4 is the most recent
			hit(2, 2, "map[2:2 5:5 3:3]"),
			hit(3, 3, "map[3:3 2:2 5:5]"),
			put(6, 6, "map[2:2 6:6 5:5]"), // 2 and 3 tie, 3 is the most recent
			del(2, true, "map[6:6 5:5]"),
			put(7, 7, "map[7:7 6:6 5:5]"),
			put(8, 8, "map[8:8 6:6 5:5]"),
		}},
		{"update counts as a use", NewMFU[int, int](2), []step{
			put(1, 1, ""),
			put(2, 2, "map[2:2 1:1]"),
			put(1, 10, "map[1:10 2:2]"),
			put(3, 3, "map[3:3 2:2]"),
		}},
	})
}

func TestMFURandom(t *testing.T) {
	testRandom(t, mfuPair, 1, 2, 3, 5, 8, 16)
}

func TestNewMFUPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewMFU", func() { NewMFU[int, int](capacity) })
	}
	if got := NewMFU[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}
