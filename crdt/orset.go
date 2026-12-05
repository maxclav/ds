package crdt

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// dot tags one Add: the replica that made it and that replica's count of its
// own Adds, so no two Adds anywhere share a dot.
type dot struct {
	replica string
	seq     uint64
}

// ORSet is an observed-remove set (Shapiro et al. 2011), also called an
// add-wins set. Every Add tags the value with a new unique dot, and Remove
// deletes only the dots of the value this replica has observed, keeping them
// as tombstones. An Add concurrent with a Remove brings a dot the Remove never
// saw, so the value survives the merge: an add wins over a concurrent remove.
// A removed value can be added again.
//
// Merge unions the live dots and the tombstones, then drops every live dot
// that is tombstoned. Unions are commutative, associative and idempotent, and
// a tombstoned dot never comes back, so replicas converge.
//
// The cost is metadata. Every Add makes a dot that is kept forever, live or
// as a tombstone, so the state takes O(A) space for the A Adds this replica
// has seen, not O(n) for its n values: adding a value already present adds a
// dot, and removing a value leaves a tombstone per dot. A tombstone could be
// dropped only once every replica has seen the removal, which this type does
// not track.
//
// ponytail: tombstones are kept forever; a causal context (a version vector
// in place of the tombstones, Bieniusa et al. 2012) bounds the state to the
// live dots plus one entry per replica.
//
// The zero value is not usable: create one with NewORSet.
type ORSet[T comparable] struct {
	id    string
	seq   uint64                 // dots made by this replica so far
	adds  map[T]map[dot]struct{} // value -> its live dots; never an empty map
	tombs map[dot]struct{}       // removed dots, kept so no merge revives them
}

// NewORSet returns an empty set for the replica id. It panics if id is
// empty. NewORSet runs in O(1).
func NewORSet[T comparable](id string) *ORSet[T] {
	mustID(id)
	return &ORSet[T]{id: id, adds: map[T]map[dot]struct{}{}, tombs: map[dot]struct{}{}}
}

// Add adds value with a new dot, even if value is already present. Add runs
// in O(1) expected time.
func (s *ORSet[T]) Add(value T) {
	s.seq++
	if s.adds[value] == nil {
		s.adds[value] = map[dot]struct{}{}
	}
	s.adds[value][dot{s.id, s.seq}] = struct{}{}
}

// Remove removes value by tombstoning the k dots of it this replica has
// seen. An Add made elsewhere that this replica has not merged yet is not
// removed. Remove runs in O(k) expected time.
func (s *ORSet[T]) Remove(value T) {
	for d := range s.adds[value] {
		s.tombs[d] = struct{}{}
	}
	delete(s.adds, value)
}

// Contains reports whether value is in the set. Contains runs in O(1)
// expected time.
func (s *ORSet[T]) Contains(value T) bool { return len(s.adds[value]) > 0 }

// Len returns the number of values. Len runs in O(1).
func (s *ORSet[T]) Len() int { return len(s.adds) }

// All yields every value in unspecified order. Changing the set during the
// loop has unspecified results. A full walk runs in O(n).
func (s *ORSet[T]) All() iter.Seq[T] { return maps.Keys(s.adds) }

// Merge joins other's state into s: it unions the live dots and the
// tombstones, then drops the live dots that are tombstoned. other is not
// changed. Merge runs in O(D + T) expected time, for the D live dots of both
// sets and the T tombstones of other.
//
// ponytail: the last loop rescans every live dot; an index from dot to value
// would visit only the dots other tombstoned.
func (s *ORSet[T]) Merge(other *ORSet[T]) {
	maps.Copy(s.tombs, other.tombs)
	for v, dots := range other.adds {
		if s.adds[v] == nil {
			s.adds[v] = map[dot]struct{}{} // a map of our own: never alias other's
		}
		maps.Copy(s.adds[v], dots)
	}
	for v, dots := range s.adds {
		for d := range dots {
			if _, dead := s.tombs[d]; dead {
				delete(dots, d)
			}
		}
		if len(dots) == 0 {
			delete(s.adds, v)
		}
	}
}

// String returns the replica id, the values in unspecified order and the
// number of tombstones, like ORSet{id: A, values: [milk], tombstones: 1}.
// String runs in O(n).
func (s *ORSet[T]) String() string {
	return fmt.Sprintf("ORSet{id: %s, values: %v, tombstones: %d}", s.id, slices.Collect(s.All()), len(s.tombs))
}
