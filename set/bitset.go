package set

import (
	"iter"
	"math/bits"

	"github.com/maxclav/ds/container"
)

var _ Set[int] = (*Bitset)(nil)

// Bitset is a set of non-negative integers stored as a bit array (a
// bitmap): value v is bit v%64 of word v/64 of a []uint64. Add, Remove and
// Contains are a shift and a mask, Len is O(1) because the set keeps a
// count, and All yields the values in increasing order. UnionWith,
// IntersectWith and DifferenceWith combine two bitsets 64 values at a time,
// which is what makes a bitset worth having over a HashSet of small
// integers.
//
// Memory grows with the largest value ever added, not with Len: a bitset
// holding only 1_000_000 uses 15_626 words. The words never shrink except
// through IntersectWith and Clear, so the costs below that depend on a
// largest value m count values added and since removed.
//
// The standard library has no bitset; a math/big.Int used through SetBit
// and Bit is the closest equivalent.
//
// The zero value is an empty Bitset ready to use.
type Bitset struct {
	words []uint64 // bit i of words[w] is the value 64*w + i
	n     int      // number of values, the sum of the words' popcounts
}

// NewBitset returns a Bitset holding values. It panics if a value is
// negative. NewBitset runs in O(k + m/64) for k values whose largest is m.
func NewBitset(values ...int) *Bitset {
	b := new(Bitset)
	for _, v := range values {
		b.Add(v)
	}
	return b
}

// locate returns the word index and the bit mask of the non-negative value.
func locate(value int) (word int, mask uint64) {
	return value / 64, 1 << (value % 64)
}

// grow extends the words to at least n, with zeros.
func (b *Bitset) grow(n int) {
	if n > len(b.words) {
		b.words = append(b.words, make([]uint64, n-len(b.words))...)
	}
}

// Add adds value and reports whether it was new. It panics if value is
// negative. Add runs in O(1), plus O(value/64) when value lies past the
// current words and they must grow (amortized O(1) when values arrive in
// increasing order).
func (b *Bitset) Add(value int) bool {
	if value < 0 {
		panic("set: negative value")
	}
	w, mask := locate(value)
	b.grow(w + 1)
	if b.words[w]&mask != 0 {
		return false
	}
	b.words[w] |= mask
	b.n++
	return true
}

// Remove removes value and reports whether it was present. A negative value
// is never present. Remove runs in O(1).
func (b *Bitset) Remove(value int) bool {
	if !b.Contains(value) {
		return false
	}
	w, mask := locate(value)
	b.words[w] &^= mask
	b.n--
	return true
}

// Contains reports whether value is in the set. A negative value never is.
// Contains runs in O(1).
func (b *Bitset) Contains(value int) bool {
	if value < 0 {
		return false
	}
	w, mask := locate(value)
	return w < len(b.words) && b.words[w]&mask != 0
}

// Len returns the number of values. Len runs in O(1).
func (b *Bitset) Len() int { return b.n }

// Clear removes every value and releases the words. Clear runs in O(1).
func (b *Bitset) Clear() {
	b.words, b.n = nil, 0
}

// All yields every value in increasing order. Within a word, it jumps from
// one set bit to the next with bits.TrailingZeros64 and clears the lowest
// set bit with w &= w-1, so empty stretches cost one step per word. Changes
// during the loop have unspecified results. A full walk runs in
// O(n + m/64) for the largest value m ever added.
func (b *Bitset) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i, w := range b.words {
			for w != 0 {
				if !yield(64*i + bits.TrailingZeros64(w)) {
					return
				}
				w &= w - 1
			}
		}
	}
}

// String formats the values in increasing order like a slice: [1 5 64].
// String runs in O(n + m/64) for the largest value m ever added.
func (b *Bitset) String() string { return container.String(b.All()) }

// UnionWith adds every value of other to b, one word OR at a time. other
// may be b. UnionWith runs in O(m/64) for the largest value m ever added
// to other.
func (b *Bitset) UnionWith(other *Bitset) {
	n := len(other.words)
	for n > 0 && other.words[n-1] == 0 {
		n-- // other's trailing empty words add nothing: do not grow b for them
	}
	b.grow(n)
	for i, w := range other.words[:n] {
		b.n += bits.OnesCount64(w &^ b.words[i]) // the bits w adds
		b.words[i] |= w
	}
}

// IntersectWith removes from b every value that is not in other, one word
// AND at a time, and drops the words past other's. other may be b.
// IntersectWith runs in O(m/64) for the largest value m ever added to b.
func (b *Bitset) IntersectWith(other *Bitset) {
	for i, w := range b.words {
		var keep uint64
		if i < len(other.words) {
			keep = other.words[i]
		}
		b.n -= bits.OnesCount64(w &^ keep) // the bits the AND clears
		b.words[i] = w & keep
	}
	// The dropped words are all zero now, so a later grow may reuse them.
	b.words = b.words[:min(len(b.words), len(other.words))]
}

// DifferenceWith removes from b every value that is in other, one word AND
// NOT at a time. other may be b, which empties it. DifferenceWith runs in
// O(m/64) for the smaller of the largest values ever added to b and other.
func (b *Bitset) DifferenceWith(other *Bitset) {
	for i := range min(len(b.words), len(other.words)) {
		b.n -= bits.OnesCount64(b.words[i] & other.words[i]) // the bits removed
		b.words[i] &^= other.words[i]
	}
}
