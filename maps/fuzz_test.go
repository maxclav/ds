package maps

import (
	"fmt"
	stdmaps "maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// A fuzzOp is one operation decoded from an (op, key) byte pair.
type fuzzOp struct {
	kind  int
	key   int // 0 to 63, so operations keep hitting the same keys
	value string
}

const (
	opPut    = iota // 100 of 256 op bytes
	opRemove        // 70
	opGet           // 50, also checks Contains
	opExtra         // 30, an operation of the target's own
	opClear         // 6
)

// maxOps caps the operations decoded from one input. Every code path is
// reachable well within the cap, and the fuzzer minimizes each new input in
// time quadratic in its length, so longer inputs would only slow it down.
// The Test*Random tests cover long runs.
const maxOps = 64

func decodeOps(data []byte) []fuzzOp {
	data = data[:min(len(data), 2*maxOps)]
	ops := make([]fuzzOp, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		o := fuzzOp{key: int(data[i+1] % 64), value: strconv.Itoa(i / 2)}
		switch b := data[i]; {
		case b < 100:
			o.kind = opPut
		case b < 170:
			o.kind = opRemove
		case b < 220:
			o.kind = opGet
		case b < 250:
			o.kind = opExtra
		default:
			o.kind = opClear
		}
		ops = append(ops, o)
	}
	return ops
}

// run applies o to m and returns an error if the result disagrees with
// want, the model before o. It does nothing for opExtra.
func (o fuzzOp) run(m Map[int, string], want map[int]string) error {
	w, present := want[o.key]
	switch o.kind {
	case opPut:
		m.Put(o.key, o.value)
	case opRemove:
		if got := m.Remove(o.key); got != present {
			return fmt.Errorf("Remove(%d) = %v, want %v", o.key, got, present)
		}
	case opGet:
		if v, ok := m.Get(o.key); v != w || ok != present {
			return fmt.Errorf("Get(%d) = (%q, %v), want (%q, %v)", o.key, v, ok, w, present)
		}
		if got := m.Contains(o.key); got != present {
			return fmt.Errorf("Contains(%d) = %v, want %v", o.key, got, present)
		}
	case opClear:
		m.Clear()
	}
	return nil
}

// update applies o to the model.
func (o fuzzOp) update(want map[int]string) {
	switch o.kind {
	case opPut:
		want[o.key] = o.value
	case opRemove:
		delete(want, o.key)
	case opClear:
		clear(want)
	}
}

// checkStep returns an error if m breaks an invariant or its length differs
// from want's. It is cheap enough to run after every operation; the values
// are checked by opGet and by sameMap at the end.
func checkStep(m Map[int, string], want map[int]string) error {
	if err := m.(invariantChecker).checkInvariants(); err != nil {
		return err
	}
	if n := m.Len(); n != len(want) {
		return fmt.Errorf("Len() = %d, want %d", n, len(want))
	}
	return nil
}

// verify returns an error if m breaks an invariant or differs from want.
func verify(m Map[int, string], want map[int]string) error {
	if err := checkStep(m, want); err != nil {
		return err
	}
	return sameMap(m, want)
}

// fuzzMaps applies ops to each map in ms and to a Go map, and fails on the
// first difference or broken invariant. check, if not nil, runs after every
// operation with the updated model, for the target's own checks.
func fuzzMaps(t *testing.T, ops []fuzzOp, ms []Map[int, string], check func(o fuzzOp, want map[int]string) error) {
	want := map[int]string{}
	for i, o := range ops {
		for _, m := range ms {
			if err := o.run(m, want); err != nil {
				t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
			}
		}
		o.update(want)
		if check != nil {
			if err := check(o, want); err != nil {
				t.Fatalf("op %d %+v: %v", i, o, err)
			}
		}
		for _, m := range ms {
			if err := checkStep(m, want); err != nil {
				t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
			}
		}
	}
	for _, m := range ms {
		if err := verify(m, want); err != nil {
			t.Fatalf("at the end, %T: %v", m, err)
		}
	}
}

// addSeeds gives every fuzz target the same seed corpus: no operation, a
// short hand-written sequence, ascending puts then removes with clones in
// between, and a pseudo-random sequence.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 5, 0, 3, 0, 8, 220, 4, 100, 3, 170, 3, 0, 3, 220, 9, 0, 5, 100, 8, 170, 5, 250, 0, 0, 1, 221, 1})
	var sorted []byte
	for k := range byte(30) {
		sorted = append(sorted, 0, k)
	}
	sorted = append(sorted, 220, 0, 220, 1)
	for k := range byte(30) {
		sorted = append(sorted, 100, k)
	}
	f.Add(sorted)
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 2*maxOps)
	for i := range random {
		random[i] = byte(rng.IntN(256))
	}
	f.Add(random)
}

// FuzzHashMap runs the operations on a HashMap with the default hasher and
// on one where every key collides.
func FuzzHashMap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		ms := []Map[int, string]{
			NewHashMap[int, string](),
			NewHashMapFunc[int, string](constHasher[int]{}),
		}
		fuzzMaps(t, decodeOps(data), ms, nil)
	})
}

// FuzzLinkedHashMap also checks the insertion order after every step, and
// opExtra walks Backward with an early break.
func FuzzLinkedHashMap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		m := NewLinkedHashMap[int, string]()
		var order []int // the model's keys in insertion order
		fuzzMaps(t, decodeOps(data), []Map[int, string]{m}, func(o fuzzOp, _ map[int]string) error {
			switch i := slices.Index(order, o.key); {
			case o.kind == opPut && i < 0:
				order = append(order, o.key)
			case o.kind == opRemove && i >= 0:
				order = slices.Delete(order, i, i+1)
			case o.kind == opClear:
				order = nil
			}
			if got := keys(m.All()); !slices.Equal(got, order) {
				return fmt.Errorf("All keys = %v, want %v", got, order)
			}
			if o.kind != opExtra {
				return nil
			}
			n := o.key % (len(order) + 1)
			var got []int
			for k := range m.Backward() {
				if len(got) == n {
					break
				}
				got = append(got, k)
			}
			newest := slices.Clone(order[len(order)-n:])
			slices.Reverse(newest)
			if !slices.Equal(got, newest) {
				return fmt.Errorf("first %d keys of Backward = %v, want %v", n, got, newest)
			}
			return nil
		})
	})
}

// FuzzTreeMap also checks the order queries at the key against a sorted
// slice after every step, and opExtra checks the whole key order.
func FuzzTreeMap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		m := NewTreeMap[int, string]()
		var sorted []int // the model's keys in increasing order
		fuzzMaps(t, decodeOps(data), []Map[int, string]{m}, func(o fuzzOp, want map[int]string) error {
			j, present := slices.BinarySearch(sorted, o.key)
			switch {
			case o.kind == opPut && !present:
				sorted = slices.Insert(sorted, j, o.key)
				present = true
			case o.kind == opRemove && present:
				sorted = slices.Delete(sorted, j, j+1)
				present = false
			case o.kind == opClear:
				sorted, j, present = nil, 0, false
			}
			if o.kind == opExtra {
				if got := keys(m.All()); !slices.Equal(got, sorted) {
					return fmt.Errorf("All keys = %v, want %v", got, sorted)
				}
				backward := slices.Clone(sorted)
				slices.Reverse(backward)
				if got := keys(m.Backward()); !slices.Equal(got, backward) {
					return fmt.Errorf("Backward keys = %v, want %v", got, backward)
				}
			}
			if r := m.Rank(o.key); r != j {
				return fmt.Errorf("Rank(%d) = %d, want %d", o.key, r, j)
			}
			floor, ceiling := j-1, j // indexes into sorted
			if present {
				floor = j
			}
			if err := sameEntry(fmt.Sprintf("Floor(%d)", o.key), sorted, floor, want)(m.Floor(o.key)); err != nil {
				return err
			}
			if err := sameEntry(fmt.Sprintf("Ceiling(%d)", o.key), sorted, ceiling, want)(m.Ceiling(o.key)); err != nil {
				return err
			}
			if err := sameEntry("Min()", sorted, 0, want)(m.Min()); err != nil {
				return err
			}
			if err := sameEntry("Max()", sorted, len(sorted)-1, want)(m.Max()); err != nil {
				return err
			}
			return sameEntry(fmt.Sprintf("Select(%d)", o.key), sorted, o.key, want)(m.Select(o.key))
		})
	})
}

// sameEntry returns a check that the result of call, an order query, is
// the entry at index i of sorted, or absent when i is out of range.
func sameEntry(call string, sorted []int, i int, want map[int]string) func(int, string, bool) error {
	return func(k int, v string, ok bool) error {
		if i < 0 || i >= len(sorted) {
			if ok {
				return fmt.Errorf("%s = (%d, %q, true), want none", call, k, v)
			}
			return nil
		}
		if wk := sorted[i]; k != wk || v != want[wk] || !ok {
			return fmt.Errorf("%s = (%d, %q, %v), want (%d, %q, true)", call, k, v, ok, wk, want[wk])
		}
		return nil
	}
}

// FuzzHAMT runs the operations on a HAMT with its hasher and on one with
// craftedHash. opExtra clones both: with an even key the clones carry on
// and the originals are frozen, with an odd key the other way round. Every
// frozen version must keep its contents to the end; they are checked after
// each clone and once the input is used up.
func FuzzHAMT(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		type frozen struct {
			m    Map[int, string]
			want map[int]string
		}
		var snapshots []frozen
		real, crafted := NewHAMT[int, string](), craftedHAMT{NewHAMT[int, string]()}
		want := map[int]string{}
		for i, o := range decodeOps(data) {
			if o.kind == opExtra && len(snapshots) < 8 {
				realClone, craftedClone := real.Clone(), craftedHAMT{crafted.Clone()}
				if o.key%2 == 0 {
					real, realClone = realClone, real
					crafted, craftedClone = craftedClone, crafted
				}
				snapshots = append(snapshots,
					frozen{realClone, stdmaps.Clone(want)},
					frozen{craftedClone, stdmaps.Clone(want)})
			}
			for _, m := range []Map[int, string]{real, crafted} {
				if err := o.run(m, want); err != nil {
					t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
				}
			}
			o.update(want)
			for _, m := range []Map[int, string]{real, crafted} {
				if err := checkStep(m, want); err != nil {
					t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
				}
			}
			if o.kind == opExtra {
				for j, s := range snapshots {
					if err := verify(s.m, s.want); err != nil {
						t.Fatalf("op %d %+v: snapshot %d changed: %v", i, o, j, err)
					}
				}
			}
		}
		for _, m := range []Map[int, string]{real, crafted} {
			if err := verify(m, want); err != nil {
				t.Fatalf("at the end, %T: %v", m, err)
			}
		}
		for j, s := range snapshots {
			if err := verify(s.m, s.want); err != nil {
				t.Fatalf("snapshot %d changed: %v", j, err)
			}
		}
	})
}
