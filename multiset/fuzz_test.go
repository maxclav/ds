package multiset

import (
	"fmt"
	"testing"
)

// A fuzzOp is one operation decoded from an (op, value) byte pair.
type fuzzOp struct {
	kind  int
	value int // 0 to 15, so values keep collecting copies
}

const (
	opAdd    = iota // 110 of 256 op bytes
	opRemove        // 70
	opCount         // 40
	opExtra         // 30, an operation of the target's own
	opClear         // 6
)

// maxOps caps the operations decoded from one input. Every code path is
// reachable well within the cap, and longer inputs would only slow the
// fuzzer down. The Random tests cover long runs.
const maxOps = 64

func decodeOps(data []byte) []fuzzOp {
	data = data[:min(len(data), 2*maxOps)]
	ops := make([]fuzzOp, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		o := fuzzOp{value: int(data[i+1] % 16)}
		switch b := data[i]; {
		case b < 110:
			o.kind = opAdd
		case b < 180:
			o.kind = opRemove
		case b < 220:
			o.kind = opCount
		case b < 250:
			o.kind = opExtra
		default:
			o.kind = opClear
		}
		ops = append(ops, o)
	}
	return ops
}

// fuzzMultiset decodes data into operations, applies them to m and to a
// map of counts, and fails t at the first result that disagrees. extra
// runs the target's own operation for opExtra and checks it against the
// model.
func fuzzMultiset(t *testing.T, m Multiset[int], data []byte, extra func(v int, want map[int]int) error) {
	want := make(map[int]int)
	for i, o := range decodeOps(data) {
		var err error
		switch o.kind {
		case opAdd:
			m.Add(o.value)
			want[o.value]++
		case opRemove:
			if got := m.Remove(o.value); got != (want[o.value] > 0) {
				err = fmt.Errorf("Remove(%d) = %v, want %v", o.value, got, !got)
			}
			if want[o.value]--; want[o.value] <= 0 {
				delete(want, o.value)
			}
		case opCount:
			if got := m.Count(o.value); got != want[o.value] {
				err = fmt.Errorf("Count(%d) = %d, want %d", o.value, got, want[o.value])
			}
		case opExtra:
			err = extra(o.value, want)
		case opClear:
			m.Clear()
			clear(want)
		}
		if err == nil {
			err = m.(invariantChecker).checkInvariants()
		}
		if err == nil {
			err = sameMultiset(m, want)
		}
		if err != nil {
			t.Fatalf("op %d (%+v): %v", i, o, err)
		}
	}
}

// fuzzSeeds is the seed corpus both targets share: empty, adds only,
// copies added then removed past zero, every op kind, and clears.
var fuzzSeeds = [][]byte{
	nil,
	{0, 1, 0, 2, 0, 1},
	{0, 3, 0, 3, 0, 3, 120, 3, 120, 3, 120, 3, 120, 3, 200, 3},
	{0, 1, 0, 5, 0, 9, 0, 5, 230, 4, 230, 5, 230, 15, 230, 0, 200, 5},
	{0, 7, 0, 7, 255, 0, 230, 7, 0, 7, 120, 7, 200, 7},
}

// FuzzHashMultiset checks HashMultiset against a map of counts. Its extra
// operation adds the value through a colliding hasher's twin and checks
// that both multisets agree.
func FuzzHashMultiset(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		m := NewHashMultiset[int]()
		twin := NewHashMultisetFunc[int](modHasher{})
		fuzzMultiset(t, m, data, func(v int, want map[int]int) error {
			// Rebuild the twin from Distinct and compare it with the model.
			twin.Clear()
			for u, c := range m.Distinct() {
				for range c {
					twin.Add(u)
				}
			}
			if err := twin.checkInvariants(); err != nil {
				return fmt.Errorf("twin: %w", err)
			}
			if err := sameMultiset(twin, want); err != nil {
				return fmt.Errorf("twin: %w", err)
			}
			return nil
		})
	})
}

// FuzzTreeMultiset checks TreeMultiset against a map of counts. Its extra
// operation checks Min, Max, Floor and Ceiling against a scan of the model.
func FuzzTreeMultiset(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		m := NewTreeMultiset[int]()
		fuzzMultiset(t, m, data, func(v int, want map[int]int) error {
			lo, hi, floor, ceiling := -1, -1, -1, -1 // -1 for none
			for u := range want {
				if lo < 0 || u < lo {
					lo = u
				}
				hi = max(hi, u)
				if u <= v {
					floor = max(floor, u)
				}
				if u >= v && (ceiling < 0 || u < ceiling) {
					ceiling = u
				}
			}
			checks := []struct {
				name string
				f    func() (int, bool)
				want int
			}{
				{"Min()", m.Min, lo},
				{"Max()", m.Max, hi},
				{fmt.Sprintf("Floor(%d)", v), func() (int, bool) { return m.Floor(v) }, floor},
				{fmt.Sprintf("Ceiling(%d)", v), func() (int, bool) { return m.Ceiling(v) }, ceiling},
			}
			for _, c := range checks {
				got, ok := c.f()
				if (c.want < 0 && (ok || got != 0)) || (c.want >= 0 && (!ok || got != c.want)) {
					return fmt.Errorf("%s = (%d, %v), want %d (-1 for none)", c.name, got, ok, c.want)
				}
			}
			return nil
		})
	})
}
