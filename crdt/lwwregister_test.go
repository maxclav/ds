package crdt

import "testing"

func TestLWWRegisterEmpty(t *testing.T) {
	r := NewLWWRegister[string]("A")
	if v, ok := r.Get(); ok || v != "" || r.Timestamp() != 0 {
		t.Fatalf("new register: Get() = %q, %v and Timestamp() = %d, want \"\", false and 0", v, ok, r.Timestamp())
	}
	r.Merge(NewLWWRegister[string]("B"))
	if _, ok := r.Get(); ok {
		t.Fatal("merging two empty registers made a value")
	}
}

func TestLWWRegisterSet(t *testing.T) {
	r := NewLWWRegister[string]("A")
	steps := []struct {
		value string
		ts    uint64
		won   bool
		want  string
	}{
		{"a", 0, true, "a"},  // timestamp 0 beats the empty register
		{"b", 0, false, "a"}, // same timestamp, same replica: dropped
		{"c", 5, true, "c"},
		{"d", 3, false, "c"}, // older timestamp: dropped
		{"e", 6, true, "e"},
	}
	for _, s := range steps {
		if won := r.Set(s.value, s.ts); won != s.won {
			t.Fatalf("Set(%q, %d) = %v, want %v", s.value, s.ts, won, s.won)
		}
		if v, ok := r.Get(); !ok || v != s.want {
			t.Fatalf("after Set(%q, %d): Get() = %q, %v, want %q, true", s.value, s.ts, v, ok, s.want)
		}
	}
	if got := r.Timestamp(); got != 6 {
		t.Fatalf("Timestamp() = %d, want 6", got)
	}
}

func TestLWWRegisterTieBreak(t *testing.T) {
	// Two writes at the same timestamp: the larger replica id wins, whichever
	// side merges first.
	for _, aFirst := range []bool{true, false} {
		a, b := NewLWWRegister[string]("A"), NewLWWRegister[string]("B")
		a.Set("from A", 7)
		b.Set("from B", 7)
		if aFirst {
			a.Merge(b)
			b.Merge(a)
		} else {
			b.Merge(a)
			a.Merge(b)
		}
		for _, r := range []*LWWRegister[string]{a, b} {
			if v, _ := r.Get(); v != "from B" {
				t.Fatalf("aFirst %v: %v holds %q, want %q", aFirst, r, v, "from B")
			}
		}
	}
}

func TestLWWRegisterLamportClock(t *testing.T) {
	a, b := NewLWWRegister[string]("A"), NewLWWRegister[string]("B")
	b.Set("old", 9)
	a.Merge(b)
	// A write stamped one past everything A has seen beats it, even from the
	// smaller id.
	if !a.Set("new", a.Timestamp()+1) {
		t.Fatal("Set(v, Timestamp()+1) lost")
	}
	b.Merge(a)
	if v, _ := b.Get(); v != "new" {
		t.Fatalf("B holds %q, want %q", v, "new")
	}
}

func TestLWWRegisterString(t *testing.T) {
	a, b := NewLWWRegister[string]("A"), NewLWWRegister[string]("B")
	if got, want := a.String(), "LWWRegister{id: A}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	b.Set("x", 5)
	a.Merge(b)
	if got, want := a.String(), "LWWRegister{id: A, value: x, timestamp: 5, writer: B}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// equalLWWRegister reports whether a and b hold the same write.
func equalLWWRegister[T comparable](a, b *LWWRegister[T]) bool {
	return a.value == b.value && a.ts == b.ts && a.writer == b.writer
}
