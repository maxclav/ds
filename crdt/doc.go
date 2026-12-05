// Package crdt implements state-based conflict-free replicated data types
// (CRDTs, Shapiro, Preguiça, Baquero and Zawirski 2011): GCounter and
// PNCounter count, LWWRegister holds one value where the last write wins, and
// ORSet is a set where an add wins over a concurrent remove.
//
// Each replica has an id, given at construction, and accepts updates locally
// with no coordination. Replicas exchange whole states, and Merge joins
// another replica's state into this one. The states of each type form a
// join-semilattice: updates only move a state up, and Merge returns the
// smallest state above both, so it is commutative (arrival order does not
// matter), associative (states may be batched and relayed along any path) and
// idempotent (a duplicate changes nothing). Replicas that have received the
// same updates, in any order and any number of times, hold the same state.
//
// Convergence is not consistency: a replica answers from what it has received
// so far, and no type enforces an invariant such as a counter that never goes
// below zero. Metadata, not the value, drives the size: an entry per replica
// for the counters, and a dot per Add, kept forever, for ORSet.
//
// A replica id must name one replica in one incarnation. Two live replicas
// that share an id, or a replica that restarts with lost state under its old
// id, silently lose updates, and Merge cannot detect it: give a restarted
// replica a new id.
//
// The types are not safe for concurrent use: guard each replica with a mutex.
// They have no wire format, so replicas live in one process.
package crdt
