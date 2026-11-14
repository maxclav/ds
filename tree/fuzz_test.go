package tree

import "testing"

// Each fuzz input is read three bytes at a time: an operation, a node picker
// and a value. The harness applies it to the tree and to its reference model,
// then compares every method's result.

// maxFuzzOps caps the operations per input. Every step checks the whole tree,
// so the cost of an input grows with the square of its length, and long
// inputs would stall the fuzzer without reaching new code.
const maxFuzzOps = 100

func FuzzBinaryTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{
		binaryAddLeft, 0, 1, binaryAddLeft, 0, 2, binaryAddRight, 0, 3,
		binaryAddRight, 1, 4, binaryAddLeft, 2, 5, binarySetValue, 3, 9,
		binaryDetach, 0, 0, binaryClear, 0, 0, binaryAddRight, 0, 7,
	})
	chain := []byte{}
	for i := range byte(40) {
		chain = append(chain, binaryAddLeft+i%2, i, i)
	}
	f.Add(chain)
	f.Fuzz(func(t *testing.T, data []byte) {
		h := newBinaryHarness()
		data = data[:min(len(data), 3*maxFuzzOps)]
		for ; len(data) >= 3; data = data[3:] {
			h.step(int(data[0]), int(data[1]), int(data[2]))
			h.check(t)
		}
	})
}

func FuzzNaryTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{
		naryAddChild, 0, 1, naryAddChild, 0, 2, naryAddChild, 0, 3,
		naryAddNil, 1, 0, naryAddChild, 1, 4, narySetValue, 2, 9,
		naryRemoveChild, 0, 1, naryClear, 0, 0, naryAddChild, 0, 7,
	})
	chain := []byte{}
	for i := range byte(40) {
		chain = append(chain, naryAddChild, i, i, naryAddNil, i, 0)
	}
	f.Add(chain)
	f.Fuzz(func(t *testing.T, data []byte) {
		h := newNaryHarness()
		data = data[:min(len(data), 3*maxFuzzOps)]
		for ; len(data) >= 3; data = data[3:] {
			h.step(int(data[0]), int(data[1]), int(data[2]))
			h.check(t)
		}
	})
}
