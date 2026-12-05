package crdt

import (
	"strconv"
	"testing"
)

const (
	benchReplicas = 16
	benchSize     = 1 << 12
)

func BenchmarkGCounterInc(b *testing.B) {
	c := NewGCounter("A")
	b.ReportAllocs()
	for b.Loop() {
		c.Inc(1)
	}
}

func BenchmarkGCounterMerge(b *testing.B) {
	// Two counters that have both heard from every replica: the steady cost
	// of gossip, one max per entry.
	x, y := NewGCounter("x"), NewGCounter("y")
	for i := range benchReplicas {
		r := NewGCounter(strconv.Itoa(i))
		r.Inc(uint64(i + 1))
		x.Merge(r)
		y.Merge(r)
	}
	b.ReportAllocs()
	for b.Loop() {
		x.Merge(y)
	}
}

func BenchmarkPNCounterValue(b *testing.B) {
	c := NewPNCounter("x")
	for i := range benchReplicas {
		r := NewPNCounter(strconv.Itoa(i))
		r.Inc(2)
		r.Dec(1)
		c.Merge(r)
	}
	b.ReportAllocs()
	for b.Loop() {
		c.Value()
	}
}

func BenchmarkLWWRegisterSet(b *testing.B) {
	r := NewLWWRegister[int]("A")
	b.ReportAllocs()
	var ts uint64
	for b.Loop() {
		ts++
		r.Set(int(ts), ts)
	}
}

func BenchmarkLWWRegisterMerge(b *testing.B) {
	x, y := NewLWWRegister[int]("A"), NewLWWRegister[int]("B")
	x.Set(1, 1)
	y.Set(2, 1)
	b.ReportAllocs()
	for b.Loop() {
		x.Merge(y)
	}
}

// filledORSet returns a set holding 0 to n-1, one dot each.
func filledORSet(id string, n int) *ORSet[int] {
	s := NewORSet[int](id)
	for v := range n {
		s.Add(v)
	}
	return s
}

func BenchmarkORSetAdd(b *testing.B) {
	s := NewORSet[int]("A")
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Add(i) // a new value: a dot and its own dot map
		i++
		if i == benchSize { // start over, or the set grows without bound
			s, i = NewORSet[int]("A"), 0
		}
	}
}

func BenchmarkORSetContains(b *testing.B) {
	s := filledORSet("A", benchSize)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Contains(i) // half present, half absent
		i = (i + 1) % (2 * benchSize)
	}
}

func BenchmarkORSetRemove(b *testing.B) {
	s := filledORSet("A", benchSize)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Remove(i) // then add it back: a tombstone and a new dot
		s.Add(i)
		i++
		if i == benchSize { // start over, or the tombstones grow without bound
			s, i = filledORSet("A", benchSize), 0
		}
	}
}

func BenchmarkORSetMerge(b *testing.B) {
	// Two replicas that have exchanged states, then removed and added on one
	// side: after the first round, each Merge is the steady cost of gossip.
	x := filledORSet("A", benchSize)
	y := NewORSet[int]("B")
	y.Merge(x)
	for v := range benchSize / 2 {
		y.Remove(v)
		y.Add(benchSize + v)
	}
	b.ReportAllocs()
	for b.Loop() {
		x.Merge(y)
	}
}
