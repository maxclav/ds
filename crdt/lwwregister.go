package crdt

import "fmt"

// LWWRegister is a last-writer-wins register (Shapiro et al. 2011): it holds
// one value, and of two writes the one with the larger (timestamp, writer)
// pair wins, comparing timestamps first and breaking a tie with the larger
// replica id. Merge keeps the larger pair of the two registers, a max over a
// total order, so it is commutative, associative and idempotent.
//
// The caller supplies the timestamps. A Lamport clock, Set(v,
// Timestamp()+1), makes a write that follows another always win. A wall
// clock makes "last" follow real time, but a replica whose clock runs ahead
// beats later writes, which vanish silently. Of two concurrent writes one is
// always lost; keeping both needs a multi-value register.
//
// The state takes O(1) space: the value, its timestamp and its writer's id.
//
// The zero value is not usable: create one with NewLWWRegister.
type LWWRegister[T any] struct {
	id     string // this replica
	value  T
	ts     uint64 // timestamp of value's write
	writer string // replica that wrote value; "" before any write
}

// NewLWWRegister returns an empty register for the replica id. It panics if
// id is empty. NewLWWRegister runs in O(1).
func NewLWWRegister[T any](id string) *LWWRegister[T] {
	mustID(id)
	return &LWWRegister[T]{id: id}
}

// Set writes value stamped (timestamp, this replica's id) and reports whether
// it became the register's value. A write whose pair is not above the
// current one is dropped, as if it had arrived by Merge: an older timestamp
// loses, and so does a second write from this replica at the same timestamp,
// which keeps each pair naming a single write. Set runs in O(1).
func (r *LWWRegister[T]) Set(value T, timestamp uint64) bool {
	return r.write(value, timestamp, r.id)
}

// Get returns the value and true, or the zero value and false if no write
// has reached this replica. Get runs in O(1).
func (r *LWWRegister[T]) Get() (T, bool) { return r.value, r.writer != "" }

// Timestamp returns the timestamp of the current value, or 0 if there is
// none. Set(v, Timestamp()+1) wins over every write this replica has seen.
// Timestamp runs in O(1).
func (r *LWWRegister[T]) Timestamp() uint64 { return r.ts }

// Merge joins other's state into r: r keeps whichever of the two writes has
// the larger (timestamp, writer) pair. other is not changed. Merge runs in
// O(1).
func (r *LWWRegister[T]) Merge(other *LWWRegister[T]) {
	r.write(other.value, other.ts, other.writer)
}

// String returns the replica id and the current write, like
// LWWRegister{id: A, value: x, timestamp: 5, writer: B}, or LWWRegister{id: A}
// before any write. String runs in O(1) plus the cost of formatting the value.
func (r *LWWRegister[T]) String() string {
	if r.writer == "" {
		return fmt.Sprintf("LWWRegister{id: %s}", r.id)
	}
	return fmt.Sprintf("LWWRegister{id: %s, value: %v, timestamp: %d, writer: %s}", r.id, r.value, r.ts, r.writer)
}

// write keeps the write (value, ts, writer) if its pair is above the current
// one and reports whether it did. An empty register has the pair (0, ""),
// below every real write, since ids are never empty.
func (r *LWWRegister[T]) write(value T, ts uint64, writer string) bool {
	if ts < r.ts || (ts == r.ts && writer <= r.writer) {
		return false
	}
	r.value, r.ts, r.writer = value, ts, writer
	return true
}
