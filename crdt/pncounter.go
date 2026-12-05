package crdt

import "fmt"

// PNCounter is a counter that goes up and down (Shapiro et al. 2011): two
// GCounters, one for the increments (P) and one for the decrements (N), with
// value P - N. A decrement cannot lower a GCounter entry, since the higher
// copy a peer holds would win every merge, so it counts up in N instead.
//
// The state takes O(R) space, two entries per replica. Value is exact while
// both totals stay below 2^63. Value can go below zero even if every replica
// checks its own value before Dec, since two replicas can both pass the check:
// a floor needs coordination.
//
// The zero value is not usable: create one with NewPNCounter.
type PNCounter struct {
	inc, dec *GCounter
}

// NewPNCounter returns a counter at zero for the replica id. It panics if id
// is empty. NewPNCounter runs in O(1).
func NewPNCounter(id string) *PNCounter {
	return &PNCounter{inc: NewGCounter(id), dec: NewGCounter(id)}
}

// Inc adds n. Inc runs in O(1) expected time.
func (c *PNCounter) Inc(n uint64) { c.inc.Inc(n) }

// Dec subtracts n. Dec runs in O(1) expected time.
func (c *PNCounter) Dec(n uint64) { c.dec.Inc(n) }

// Value returns P - N over every update this replica has seen. Value runs in
// O(R).
func (c *PNCounter) Value() int64 {
	return int64(c.inc.Value()) - int64(c.dec.Value())
}

// Merge joins other's state into c, merging P with P and N with N. other is
// not changed. Merge runs in O(R) expected time.
func (c *PNCounter) Merge(other *PNCounter) {
	c.inc.Merge(other.inc)
	c.dec.Merge(other.dec)
}

// String returns the replica id and both sets of entries sorted by id, like
// PNCounter{id: A, inc: map[A:2 B:1], dec: map[C:1]}. String runs in
// O(R log R).
func (c *PNCounter) String() string {
	return fmt.Sprintf("PNCounter{id: %s, inc: %v, dec: %v}", c.inc.id, c.inc.counts, c.dec.counts)
}
