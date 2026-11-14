package heap

import "testing"

// maxFuzzInput caps the bytes a fuzz input is read from. The drivers check the
// whole heap after every step, so a run costs O(len^2), and the fuzzer
// minimizes each new interesting input with O(len^2) runs: longer inputs stall
// it. Short programs already build heaps of a few dozen values, enough for
// every kind of link and cut; the Random tests run longer programs.
const maxFuzzInput = 128

// fuzzOps returns data cut to maxFuzzInput bytes.
func fuzzOps(data []byte) []byte { return data[:min(len(data), maxFuzzInput)] }

// addFuzzSeeds gives the fuzz targets short programs that reach every
// operation of runHeapOps and runHandleHeapOps (the two decode bytes a little
// differently), so the targets also run as normal tests.
func addFuzzSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 5, 0, 3, 0, 9, 5, 7, 3, 3, 3, 3})                   // Push, Peek, String, Pop past empty
	f.Add([]byte{0, 1, 0, 2, 6, 3, 1, 2, 3, 5, 0, 1, 4, 7, 3, 3, 3, 3}) // Merge, DecreaseKey
	f.Add([]byte{0, 1, 0, 2, 0xff, 0xff, 0, 3, 3, 7})                   // Clear
	f.Add([]byte{6, 0, 6, 7, 1, 2, 3, 4, 5, 6, 7, 3, 3, 5, 8, 9, 3})    // Merge, into an empty heap too
	f.Add(randomOps(maxFuzzInput))
}

func FuzzBinaryHeap(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		h := NewBinaryHeap[int]()
		runHeapOps(t, h, fuzzOps(data), h.checkInvariants, nil)
	})
}

func FuzzDaryHeap(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		d := 2
		if len(data) > 0 { // the first byte picks d, from 2 to 8
			d += int(data[0] % 7)
			data = data[1:]
		}
		h := NewDaryHeap[int](d)
		runHeapOps(t, h, fuzzOps(data), h.checkInvariants, nil)
	})
}

func FuzzBinomialHeap(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		h := NewBinomialHeap[int]()
		runHeapOps(t, h, fuzzOps(data), h.checkInvariants, func(values ...int) {
			other := NewBinomialHeap(values...)
			h.Merge(other)
			if n := other.Len(); n != 0 {
				t.Fatalf("other.Len() = %d after Merge, want 0", n)
			}
		})
	})
}

func FuzzFibonacciHeap(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		runHandleHeapOps(t,
			func() *FibonacciHeap[int] { return NewFibonacciHeap[int]() },
			fuzzOps(data),
			(*FibonacciHeap[int]).checkInvariants,
			func(n *FibonacciHeapNode[int]) bool { return n.id != nil },
		)
	})
}

func FuzzPairingHeap(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		runHandleHeapOps(t,
			func() *PairingHeap[int] { return NewPairingHeap[int]() },
			fuzzOps(data),
			(*PairingHeap[int]).checkInvariants,
			func(n *PairingHeapNode[int]) bool { return n.id != nil },
		)
	})
}
