package crdt

import "fmt"

// GCounter is a grow-only counter (Shapiro et al. 2011). It keeps one count
// per replica id: Inc adds to this replica's entry only, so each entry is
// written by a single replica and only grows. Of two copies of an entry, the
// larger is the newer, so Merge takes the entry-wise max, and Value sums the
// entries.
//
// The state takes O(R) space for the R replicas that ever incremented. An
// entry is never dropped, even for a retired replica, because its increments
// still count. Counts are uint64: an entry or the total wraps past 2^64-1.
//
// The zero value is not usable: create one with NewGCounter.
type GCounter struct {
	id     string            // this replica; Inc writes only this entry
	counts map[string]uint64 // replica id -> increments made there
}

// NewGCounter returns a counter at zero for the replica id. It panics if id
// is empty. NewGCounter runs in O(1).
func NewGCounter(id string) *GCounter {
	mustID(id)
	return &GCounter{id: id, counts: map[string]uint64{}}
}

// Inc adds n to this replica's entry. Inc runs in O(1) expected time.
func (c *GCounter) Inc(n uint64) { c.counts[c.id] += n }

// Value returns the sum of the entries: every increment this replica has
// seen, its own and the merged ones. Value runs in O(R).
func (c *GCounter) Value() uint64 {
	var sum uint64
	for _, n := range c.counts {
		sum += n
	}
	return sum
}

// Merge joins other's state into c: each entry becomes the larger of its two
// copies. other is not changed. Merge runs in O(R) expected time.
func (c *GCounter) Merge(other *GCounter) {
	for id, n := range other.counts {
		c.counts[id] = max(c.counts[id], n)
	}
}

// String returns the replica id and the entries sorted by id, like
// GCounter{id: A, counts: map[A:2 B:1]}. String runs in O(R log R).
func (c *GCounter) String() string {
	return fmt.Sprintf("GCounter{id: %s, counts: %v}", c.id, c.counts)
}
