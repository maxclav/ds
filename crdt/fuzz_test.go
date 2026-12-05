package crdt

import (
	"maps"
	"math/rand/v2"
	"testing"
)

// The fuzz targets run a schedule over three replicas of one type, A, B and
// C, that update locally, merge each other's current states, and merge old
// snapshots again, so states arrive stale, out of order and duplicated. The
// harness numbers the updates and tracks the ones each replica has seen: its
// own, and everything a state it merged had seen. Each target keeps a model
// built from those seen updates and checks the replica that changed after
// every step. At the end, the merge laws are checked on the three divergent
// states, then the replicas exchange states and must agree.

// merger is a replica of a state-based CRDT: Merge joins other's state into it.
type merger[S any] interface{ Merge(other S) }

// sim simulates three replicas of the CRDT type S.
type sim[S merger[S]] struct {
	newReplica func(id string) S
	// update applies the update encoded by arg to s and records it as update
	// id. seen holds the updates s had seen before this one.
	update func(s S, seen map[int]bool, id int, arg byte)
	// check compares s with the model built from the updates in seen.
	check func(s S, seen map[int]bool)
	// equal reports whether a and b hold the same state, replica ids aside.
	equal func(a, b S) bool
}

// run decodes data as pairs of bytes: an action byte, whose low two bits
// pick the action and whose other bits pick the replica i, then an argument.
func (sm sim[S]) run(t *testing.T, data []byte) {
	t.Helper()
	ids := []string{"A", "B", "C"}
	replicas := make([]S, len(ids))
	seen := make([]map[int]bool, len(ids))
	for i, id := range ids {
		replicas[i] = sm.newReplica(id)
		seen[i] = map[int]bool{}
	}
	// deliver merges a state into replica i, with the updates it had seen.
	deliver := func(i int, state S, stateSeen map[int]bool) {
		replicas[i].Merge(state)
		maps.Copy(seen[i], stateSeen)
	}

	var snaps []S
	var snapSeen []map[int]bool
	updates := 0
	for ; len(data) >= 2; data = data[2:] {
		i, arg := int(data[0]>>2)%len(ids), data[1]
		switch data[0] % 4 {
		case 0: // a local update at replica i
			sm.update(replicas[i], seen[i], updates, arg)
			seen[i][updates] = true
			updates++
		case 1: // replica i merges another replica's current state
			j := int(arg) % len(ids)
			deliver(i, replicas[j], seen[j])
		case 2: // keep a snapshot of replica i to deliver later
			snaps = append(snaps, sm.copyOf(replicas[i]))
			snapSeen = append(snapSeen, maps.Clone(seen[i]))
		case 3: // replica i merges an old snapshot, maybe again
			if len(snaps) > 0 {
				k := int(arg) % len(snaps)
				deliver(i, snaps[k], snapSeen[k])
			}
		}
		sm.check(replicas[i], seen[i])
	}

	sm.checkLaws(t, replicas[0], replicas[1], replicas[2])

	// A merges B and C, then B and C merge A: every replica sees every update.
	for i := 1; i < len(ids); i++ {
		deliver(0, replicas[i], seen[i])
	}
	for i := 1; i < len(ids); i++ {
		deliver(i, replicas[0], seen[0])
	}
	for i := range ids {
		sm.check(replicas[i], seen[i])
		if !sm.equal(replicas[i], replicas[0]) {
			t.Fatalf("replicas %s and %s did not converge: %v and %v", ids[i], ids[0], replicas[i], replicas[0])
		}
	}
}

// copyOf returns a copy of s's state: merging into an empty replica copies.
// The copy's id is never used for an update.
func (sm sim[S]) copyOf(s S) S {
	c := sm.newReplica("copy")
	c.Merge(s)
	return c
}

// checkLaws checks that Merge is a join on copies of a, b and c: copying,
// commutative, associative, idempotent, safe on itself, and read-only on
// its argument.
func (sm sim[S]) checkLaws(t *testing.T, a, b, c S) {
	t.Helper()
	join := func(x, y S) S {
		z := sm.copyOf(x)
		z.Merge(y)
		return z
	}
	if !sm.equal(sm.copyOf(a), a) {
		t.Fatal("merging into an empty replica does not copy the state")
	}
	if !sm.equal(join(a, b), join(b, a)) {
		t.Fatal("Merge is not commutative")
	}
	if !sm.equal(join(join(a, b), c), join(a, join(b, c))) {
		t.Fatal("Merge is not associative")
	}
	if !sm.equal(join(a, a), a) {
		t.Fatal("Merge is not idempotent")
	}
	self := sm.copyOf(a)
	self.Merge(self)
	if !sm.equal(self, a) {
		t.Fatal("merging a replica into itself changed it")
	}
	before := sm.copyOf(b)
	z := join(a, b)
	z.Merge(c) // change the result: it must not share b's memory
	if !sm.equal(b, before) {
		t.Fatal("Merge changed its argument")
	}
}

// addSeeds gives f a seed corpus: a few hand-written schedules and random ones.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	// A updates, B merges A, A and B update concurrently, then both merge.
	f.Add([]byte{0, 0, 5, 0, 0, 1, 4, 2, 1, 1, 5, 0})
	// Snapshots of A delivered stale and twice to B and C.
	f.Add([]byte{0, 3, 2, 0, 0, 5, 2, 0, 7, 0, 7, 0, 11, 1, 11, 1, 4, 4})
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{16, 64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
}

func FuzzGCounter(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		added := map[int]uint64{} // update id -> amount
		sim[*GCounter]{
			newReplica: NewGCounter,
			update: func(c *GCounter, _ map[int]bool, id int, arg byte) {
				added[id] = uint64(arg % 4)
				c.Inc(added[id])
			},
			check: func(c *GCounter, seen map[int]bool) {
				var want uint64
				for id := range seen {
					want += added[id]
				}
				if got := c.Value(); got != want {
					t.Fatalf("%v: Value() = %d, want %d", c, got, want)
				}
			},
			equal: equalGCounter,
		}.run(t, data)
	})
}

func FuzzPNCounter(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		added := map[int]int64{} // update id -> amount, negative for Dec
		sim[*PNCounter]{
			newReplica: NewPNCounter,
			update: func(c *PNCounter, _ map[int]bool, id int, arg byte) {
				n := uint64(arg>>1) % 4
				if arg&1 == 0 {
					c.Inc(n)
					added[id] = int64(n)
				} else {
					c.Dec(n)
					added[id] = -int64(n)
				}
			},
			check: func(c *PNCounter, seen map[int]bool) {
				var want int64
				for id := range seen {
					want += added[id]
				}
				if got := c.Value(); got != want {
					t.Fatalf("%v: Value() = %d, want %d", c, got, want)
				}
			},
			equal: equalPNCounter,
		}.run(t, data)
	})
}

// lwwWrite is a write to an LWWRegister in the model.
type lwwWrite struct {
	value  int
	ts     uint64
	writer string
}

// after reports whether w wins over v: a larger timestamp, or the same one
// from a larger replica id.
func (w lwwWrite) after(v lwwWrite) bool {
	return w.ts > v.ts || (w.ts == v.ts && w.writer > v.writer)
}

func FuzzLWWRegister(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		writes := map[int]lwwWrite{} // update id -> write, for writes Set kept
		// latest returns the winning write among those in seen, or the zero
		// write, which every real write is after.
		latest := func(seen map[int]bool) lwwWrite {
			var w lwwWrite
			for id := range seen {
				if v, ok := writes[id]; ok && v.after(w) {
					w = v
				}
			}
			return w
		}
		sim[*LWWRegister[int]]{
			newReplica: NewLWWRegister[int],
			update: func(r *LWWRegister[int], seen map[int]bool, id int, arg byte) {
				// Timestamps 0 to 3 make ties and stale writes common.
				w := lwwWrite{value: int(arg), ts: uint64(arg % 4), writer: r.id}
				wins := w.after(latest(seen))
				if got := r.Set(w.value, w.ts); got != wins {
					t.Fatalf("%v: Set(%d, %d) = %v, want %v", r, w.value, w.ts, got, wins)
				}
				if wins {
					writes[id] = w
				}
			},
			check: func(r *LWWRegister[int], seen map[int]bool) {
				want := latest(seen)
				v, ok := r.Get()
				if v != want.value || ok != (want.writer != "") || r.Timestamp() != want.ts || r.writer != want.writer {
					t.Fatalf("%v, want %+v", r, want)
				}
			},
			equal: equalLWWRegister[int],
		}.run(t, data)
	})
}

// orUpdate is an Add or a Remove in the ORSet model.
type orUpdate struct {
	add      bool
	value    int
	observed []int // for a Remove, the Adds it saw live
}

func FuzzORSet(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		updates := map[int]orUpdate{}
		// live returns the Adds in seen that no Remove in seen observed.
		live := func(seen map[int]bool) map[int]bool {
			removed := map[int]bool{}
			for id := range seen {
				for _, add := range updates[id].observed {
					removed[add] = true
				}
			}
			out := map[int]bool{}
			for id := range seen {
				if updates[id].add && !removed[id] {
					out[id] = true
				}
			}
			return out
		}
		sim[*ORSet[int]]{
			newReplica: NewORSet[int],
			update: func(s *ORSet[int], seen map[int]bool, id int, arg byte) {
				u := orUpdate{add: arg&1 == 0, value: int(arg>>1) % 4} // 4 values collide often
				if u.add {
					s.Add(u.value)
				} else {
					for add := range live(seen) {
						if updates[add].value == u.value {
							u.observed = append(u.observed, add)
						}
					}
					s.Remove(u.value)
				}
				updates[id] = u
			},
			check: func(s *ORSet[int], seen map[int]bool) {
				want := map[int]bool{}
				for add := range live(seen) {
					want[updates[add].value] = true
				}
				got := map[int]bool{}
				for v := range s.All() {
					got[v] = true
				}
				if !maps.Equal(got, want) || s.Len() != len(want) {
					t.Fatalf("%v, want values %v", s, want)
				}
				for v := range 4 {
					if s.Contains(v) != want[v] {
						t.Fatalf("%v: Contains(%d) = %v, want %v", s, v, s.Contains(v), want[v])
					}
				}
				s.checkInvariants(t)
			},
			equal: equalORSet[int],
		}.run(t, data)
	})
}
