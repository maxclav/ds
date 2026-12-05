package crdt

import (
	"maps"
	"testing"
)

func TestGCounter(t *testing.T) {
	a, b := NewGCounter("A"), NewGCounter("B")
	if got := a.Value(); got != 0 {
		t.Fatalf("new counter: Value() = %d, want 0", got)
	}
	a.Inc(2)
	b.Inc(1)
	b.Inc(4)
	a.Merge(b)
	if got := a.Value(); got != 7 {
		t.Fatalf("A after merging B: Value() = %d, want 7", got)
	}
	if got := b.Value(); got != 5 {
		t.Fatalf("B after A merged it: Value() = %d, want 5 (Merge changed its argument)", got)
	}

	// A stale copy of B's state changes nothing: the larger entry is kept.
	stale := NewGCounter("C")
	stale.Merge(b)
	b.Inc(1)
	a.Merge(b)
	a.Merge(stale)
	a.Merge(b) // and a duplicate neither
	if got := a.Value(); got != 8 {
		t.Fatalf("A after stale and duplicate merges: Value() = %d, want 8", got)
	}
}

func TestGCounterString(t *testing.T) {
	a, b := NewGCounter("A"), NewGCounter("B")
	a.Inc(2)
	b.Inc(1)
	a.Merge(b)
	if got, want := a.String(), "GCounter{id: A, counts: map[A:2 B:1]}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// equalGCounter reports whether a and b hold the same entries.
func equalGCounter(a, b *GCounter) bool { return maps.Equal(a.counts, b.counts) }
