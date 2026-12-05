package crdt

import (
	"maps"
	"slices"
	"testing"
)

func TestORSetAddWins(t *testing.T) {
	a, b := NewORSet[string]("A"), NewORSet[string]("B")
	a.Add("milk")
	b.Merge(a) // both replicas hold milk

	a.Remove("milk") // tombstones the only milk dot A has seen
	b.Add("milk")    // a new dot, unseen by A's remove
	a.Merge(b)
	b.Merge(a)
	for _, s := range []*ORSet[string]{a, b} {
		if !s.Contains("milk") || s.Len() != 1 {
			t.Fatalf("%v: want milk kept, the add wins over the concurrent remove", s)
		}
		s.checkInvariants(t)
	}
}

func TestORSetObservedRemove(t *testing.T) {
	a, b := NewORSet[string]("A"), NewORSet[string]("B")
	a.Add("milk")
	a.Add("milk") // a second dot
	b.Merge(a)
	b.Remove("milk") // B has seen both dots
	a.Merge(b)
	if a.Contains("milk") || a.Len() != 0 {
		t.Fatalf("%v: want milk removed everywhere", a)
	}
	if got := len(a.tombs); got != 2 {
		t.Fatalf("%d tombstones, want 2", got)
	}

	a.Add("milk") // a removed value can come back
	b.Merge(a)
	if !b.Contains("milk") {
		t.Fatalf("%v: want milk re-added", b)
	}
	b.Remove("eggs") // removing an absent value changes nothing
	if b.Len() != 1 || len(b.tombs) != 2 {
		t.Fatalf("%v: Remove of an absent value changed the set", b)
	}
	a.checkInvariants(t)
	b.checkInvariants(t)
}

func TestORSetMergeDoesNotAlias(t *testing.T) {
	a, b := NewORSet[string]("A"), NewORSet[string]("B")
	b.Add("milk")
	a.Merge(b)
	a.Add("milk")    // into the inner map a made, not b's
	a.Remove("milk") // and tombstones on a only
	if !b.Contains("milk") || len(b.adds["milk"]) != 1 || len(b.tombs) != 0 {
		t.Fatalf("changing A after A.Merge(B) changed B: %v", b)
	}
}

func TestORSetAll(t *testing.T) {
	s := NewORSet[int]("A")
	for v := range 5 {
		s.Add(v)
	}
	s.Remove(3)
	if got, want := slices.Sorted(s.All()), []int{0, 1, 2, 4}; !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	n := 0
	for range s.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All() yielded %d values after break, want 1", n)
	}
}

func TestORSetString(t *testing.T) {
	s := NewORSet[string]("A")
	s.Add("milk")
	s.Add("eggs")
	s.Remove("eggs")
	if got, want := s.String(), "ORSet{id: A, values: [milk], tombstones: 1}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// equalORSet reports whether a and b hold the same live dots and tombstones.
func equalORSet[T comparable](a, b *ORSet[T]) bool {
	sameDots := func(x, y map[dot]struct{}) bool { return maps.Equal(x, y) }
	return maps.EqualFunc(a.adds, b.adds, sameDots) && maps.Equal(a.tombs, b.tombs)
}

// checkInvariants fails t if s has a value with no dots, a dot both live and
// tombstoned, or a dot of its own above its counter.
func (s *ORSet[T]) checkInvariants(t *testing.T) {
	t.Helper()
	for v, dots := range s.adds {
		if len(dots) == 0 {
			t.Fatalf("value %v has no dots", v)
		}
		for d := range dots {
			if _, dead := s.tombs[d]; dead {
				t.Fatalf("dot %v of %v is both live and tombstoned", d, v)
			}
			if d.replica == s.id && d.seq > s.seq {
				t.Fatalf("live dot %v is above the counter %d", d, s.seq)
			}
		}
	}
	for d := range s.tombs {
		if d.replica == s.id && d.seq > s.seq {
			t.Fatalf("tombstone %v is above the counter %d", d, s.seq)
		}
	}
}
