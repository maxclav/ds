package crdt

import "testing"

func TestPNCounter(t *testing.T) {
	a, b := NewPNCounter("A"), NewPNCounter("B")
	a.Inc(2)
	b.Dec(5)
	b.Inc(1)
	a.Merge(b)
	b.Merge(a)
	for _, c := range []*PNCounter{a, b} {
		if got := c.Value(); got != -2 {
			t.Fatalf("%v: Value() = %d, want -2", c, got)
		}
	}
}

func TestPNCounterString(t *testing.T) {
	a, c := NewPNCounter("A"), NewPNCounter("C")
	a.Inc(2)
	c.Dec(1)
	a.Merge(c)
	if got, want := a.String(), "PNCounter{id: A, inc: map[A:2], dec: map[C:1]}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// equalPNCounter reports whether a and b hold the same entries.
func equalPNCounter(a, b *PNCounter) bool {
	return equalGCounter(a.inc, b.inc) && equalGCounter(a.dec, b.dec)
}
