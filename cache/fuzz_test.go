package cache

import "testing"

// decodeOps turns fuzz input into operations of two bytes each: the first
// picks the kind (255 clears the cache), the second a key among 16, so keys
// collide often.
func decodeOps(data []byte) []op {
	ops := make([]op, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		o := op{key: int(data[i+1] % 16), value: i}
		switch kind := data[i]; {
		case kind == 255:
			o.kind = opClear
		case kind%8 < 4:
			o.kind = opPut
		case kind%8 < 7:
			o.kind = opGet
		default:
			o.kind = opRemove
		}
		ops = append(ops, o)
	}
	return ops
}

// fuzzCache checks a policy against its naive model on the operations
// encoded in the input, whose first byte picks the capacity.
func fuzzCache(f *testing.F, newPair pairFunc, minCap int) {
	f.Add([]byte{0, 0, 1, 0, 2, 0, 3, 4, 1, 0, 4, 0, 5, 7, 2, 0, 1, 0, 2})
	f.Add([]byte{1, 0, 1, 0, 2, 0, 3, 0, 4, 4, 1, 4, 2, 0, 5, 0, 6, 0, 1, 0, 2, 4, 1})
	f.Add([]byte{3, 0, 1, 4, 1, 4, 1, 0, 2, 255, 0, 0, 3, 0, 4, 7, 3, 0, 5})
	f.Add([]byte("put, get and remove a few keys, then put them back again"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		got, want := newPair(minCap + int(data[0]%8))
		diff(t, got, want, decodeOps(data[1:]))
	})
}

func FuzzFIFO(f *testing.F)     { fuzzCache(f, fifoPair, 1) }
func FuzzLIFO(f *testing.F)     { fuzzCache(f, lifoPair, 1) }
func FuzzLRU(f *testing.F)      { fuzzCache(f, lruPair, 1) }
func FuzzMRU(f *testing.F)      { fuzzCache(f, mruPair, 1) }
func FuzzLFU(f *testing.F)      { fuzzCache(f, lfuPair, 1) }
func FuzzMFU(f *testing.F)      { fuzzCache(f, mfuPair, 1) }
func FuzzSLRU(f *testing.F)     { fuzzCache(f, slruPair, 2) }
func FuzzTwoQueue(f *testing.F) { fuzzCache(f, twoQueuePair, 1) }
func FuzzARC(f *testing.F)      { fuzzCache(f, arcPair, 1) }
func FuzzSieve(f *testing.F)    { fuzzCache(f, sievePair, 1) }
