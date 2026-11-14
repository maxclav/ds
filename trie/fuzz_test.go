package trie

import "testing"

// fuzzTrie decodes data into operations on tr, checked against a model.
// Each operation is an opcode byte, a length byte (mod 8) and that many word
// bytes, each mapped through letter. check verifies tr's invariants.
func fuzzTrie(t *testing.T, tr Trie, data []byte, letter func(byte) byte, check func(testing.TB)) {
	var m model
	for len(data) >= 2 {
		op, n := int(data[0])%numOps, min(int(data[1])%8, len(data)-2)
		w := make([]byte, n)
		for i, b := range data[2 : 2+n] {
			w[i] = letter(b)
		}
		data = data[2+n:]
		step(t, tr, &m, op, string(w))
		check(t)
	}
	step(t, tr, &m, opAll, "")
}

// addSeeds gives f a few operation sequences in fuzzTrie's encoding.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("\x00\x03abc\x00\x02ab\x00\x00\x01\x03abc\x04\x01a\x03\x02ab\x02\x02ab\x05\x00"))
	f.Add([]byte("\x00\x04test\x00\x04team\x00\x02te\x01\x02te\x01\x04team\x04\x02te\x06\x00\x00\x01x"))
	f.Add([]byte("\x00\x01m\x00\x01c\x00\x01x\x00\x02mx\x00\x01a\x00\x01g\x01\x01c\x01\x01m\x05\x00"))
}

func identity(b byte) byte { return b }

func FuzzArrayTrie(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		tr := new(ArrayTrie)
		fuzzTrie(t, tr, data, func(b byte) byte { return 'a' + b%26 }, tr.checkInvariants)
	})
}

func FuzzRadixTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		tr := new(RadixTree)
		fuzzTrie(t, tr, data, identity, tr.checkInvariants)
	})
}

func FuzzTernarySearchTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		tr := new(TernarySearchTree)
		fuzzTrie(t, tr, data, identity, tr.checkInvariants)
	})
}
