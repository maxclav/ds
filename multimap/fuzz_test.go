package multimap

import (
	"fmt"
	stdmaps "maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// A fuzzOp is one operation decoded from an (op, operand) byte pair.
type fuzzOp struct {
	kind  int
	key   int // 0 to 15, so operations keep hitting the same keys
	value int // 0 to 3, so keys gather duplicates and Remove finds them
}

const (
	opPut       = iota // 100 of 256 op bytes
	opRemove           // 70
	opRemoveAll        // 20
	opGet              // 60
	opClear            // 6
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
		b := data[i+1]
		o := fuzzOp{key: int(b % 16), value: int(b / 16 % 4)}
		switch op := data[i]; {
		case op < 100:
			o.kind = opPut
		case op < 170:
			o.kind = opRemove
		case op < 190:
			o.kind = opRemoveAll
		case op < 250:
			o.kind = opGet
		default:
			o.kind = opClear
		}
		ops = append(ops, o)
	}
	return ops
}

// run applies o to m and returns an error if the result disagrees with
// want, the model before o.
func (o fuzzOp) run(m Multimap[int, int], want model) error {
	switch o.kind {
	case opPut:
		m.Put(o.key, o.value)
	case opRemove:
		if got, w := m.Remove(o.key, o.value), slices.Contains(want[o.key], o.value); got != w {
			return fmt.Errorf("Remove(%d, %d) = %v, want %v", o.key, o.value, got, w)
		}
	case opRemoveAll:
		m.RemoveAll(o.key)
	case opGet:
		if got := slices.Collect(m.Get(o.key)); !slices.Equal(got, want[o.key]) {
			return fmt.Errorf("Get(%d) yielded %v, want %v", o.key, got, want[o.key])
		}
	case opClear:
		m.Clear()
	}
	return nil
}

// update applies o to the model.
func (o fuzzOp) update(want model) {
	switch o.kind {
	case opPut:
		want.put(o.key, o.value)
	case opRemove:
		want.remove(o.key, o.value)
	case opRemoveAll:
		delete(want, o.key)
	case opClear:
		clear(want)
	}
}

// fuzzMultimaps applies ops to each multimap in ms and to the model, and
// fails on the first difference or broken invariant. check, if not nil,
// runs after every operation with the updated model, for the target's own
// checks.
func fuzzMultimaps(t *testing.T, ops []fuzzOp, ms []Multimap[int, int], check func(want model) error) {
	want := model{}
	for i, o := range ops {
		for _, m := range ms {
			if err := o.run(m, want); err != nil {
				t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
			}
		}
		o.update(want)
		for _, m := range ms {
			if err := m.(invariantChecker).checkInvariants(); err != nil {
				t.Fatalf("op %d %+v on %T: %v", i, o, m, err)
			}
			if n := m.Len(); n != want.len() {
				t.Fatalf("op %d %+v on %T: Len() = %d, want %d", i, o, m, n, want.len())
			}
		}
		if check != nil {
			if err := check(want); err != nil {
				t.Fatalf("op %d %+v: %v", i, o, err)
			}
		}
	}
	for _, m := range ms {
		if err := sameMultimap(m, want); err != nil {
			t.Fatalf("at the end, %T: %v", m, err)
		}
	}
}

// addSeeds gives every fuzz target the same seed corpus: no operation, a
// short hand-written sequence, puts of duplicate pairs then removes, and a
// pseudo-random sequence.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	// Put 1:0, 1:1, 1:0, 2:0, Get 1, Remove 1:0, Get 1, RemoveAll 2, Put 3:2,
	// Clear, Put 1:3, Get 1.
	f.Add([]byte{0, 0x01, 0, 0x11, 0, 0x01, 0, 0x02, 200, 0x01, 100, 0x01, 200, 0x01, 170, 0x02, 0, 0x23, 250, 0, 0, 0x31, 200, 0x01})
	var dups []byte
	for i := range byte(20) {
		dups = append(dups, 0, i%3|(i%2)<<4)
	}
	for i := range byte(20) {
		dups = append(dups, 100, i%4|(i%2)<<4, 200, i%4)
	}
	f.Add(dups)
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 2*maxOps)
	for i := range random {
		random[i] = byte(rng.IntN(256))
	}
	f.Add(random)
}

// FuzzHashMultimap runs the operations on a HashMultimap with the default
// hasher and on one where every key collides.
func FuzzHashMultimap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		ms := []Multimap[int, int]{
			NewHashMultimap[int, int](),
			NewHashMultimapFunc(constHasher{}, equalOf[int]),
		}
		fuzzMultimaps(t, decodeOps(data), ms, nil)
	})
}

// FuzzTreeMultimap also checks after every step that Keys walks the model's
// keys in increasing order.
func FuzzTreeMultimap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		m := NewTreeMultimap[int, int]()
		fuzzMultimaps(t, decodeOps(data), []Multimap[int, int]{m}, func(want model) error {
			wk := slices.Sorted(stdmaps.Keys(want))
			if got := slices.Collect(m.Keys()); !slices.Equal(got, wk) {
				return fmt.Errorf("Keys yielded %v, want %v", got, wk)
			}
			return nil
		})
	})
}
