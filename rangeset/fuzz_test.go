package rangeset

import "testing"

// maxFuzzOps caps the operations decoded from one input. Every code path is
// reachable well within the cap, and longer inputs would only slow the
// fuzzer's minimization down. TestRandom covers long runs.
const maxFuzzOps = 64

// FuzzRangeSet decodes data into operations, three bytes each (op, a, b),
// applies them to a RangeSet and to the bool array model, and checks every
// result and the invariants after each one. The range of an operation is
// [min(a, b), max(a, b)) with a and b taken modulo modelSize+1, so it is
// sometimes empty.
func FuzzRangeSet(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 3, 0, 5, 7, 0, 3, 5})                   // touching ranges merge
	f.Add([]byte{0, 10, 20, 100, 14, 16, 200, 10, 14})         // LeetCode 715
	f.Add([]byte{0, 1, 2, 0, 3, 4, 0, 7, 8, 0, 2, 3, 0, 6, 7}) // LeetCode 352
	f.Add([]byte{0, 0, 64, 100, 10, 20, 100, 30, 40, 0, 15, 35})
	f.Add([]byte{0, 5, 5, 100, 9, 9, 200, 3, 3, 255, 0, 0, 0, 1, 2})
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[:min(len(data), 3*maxFuzzOps)]
		r := NewRangeSet[int]()
		var m model
		for i := 0; i+2 < len(data); i += 3 {
			a, b := int(data[i+1])%(modelSize+1), int(data[i+2])%(modelSize+1)
			start, end := min(a, b), max(a, b)
			switch op := data[i]; {
			case op < 100:
				r.Add(start, end)
				m.set(start, end, true)
			case op < 200:
				r.Remove(start, end)
				m.set(start, end, false)
			case op < 250:
				if got, want := r.ContainsRange(start, end), m.containsRange(start, end); got != want {
					t.Fatalf("op %d: ContainsRange(%d, %d) = %v, want %v in %v", i/3, start, end, got, want, r)
				}
			default:
				r.Clear()
				m = model{}
			}
			checkModel(t, r, &m)
		}
	})
}
