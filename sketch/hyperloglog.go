package sketch

import (
	"fmt"
	"math"
	"math/bits"
)

// HyperLogLog estimates the number of distinct values in a stream
// (Flajolet, Fusy, Gandouet and Meunier 2007). It keeps m = 2^p registers of
// one byte: a value's 64-bit hash picks a register with its top p bits, and
// the register keeps the longest run of leading zeros (plus one) seen in the
// remaining bits. Count combines the registers with a harmonic mean, so adding
// a value twice changes nothing.
//
// The estimate has a standard error of about 1.04/sqrt(m): 1.6% for p = 12
// (4 KiB), 0.81% for p = 14 (16 KiB). While that estimate is below 2.5m and
// some registers are still empty, Count uses linear counting on the empty
// registers instead, which is more accurate there. A 64-bit hash rarely
// collides below 2^64 values, so no large-range correction is needed.
//
// The zero value is not usable: create one with NewHyperLogLog or
// NewHyperLogLogFunc.
type HyperLogLog[T any] struct {
	registers []uint8
	p         int
	hash      func(T) uint64
}

// NewHyperLogLog returns an empty HyperLogLog with 2^precision registers,
// comparing values with ==. Every HyperLogLog it returns in a process hashes
// alike, so two with the same precision can be merged. It panics if precision
// is not in [4, 18]. NewHyperLogLog runs in O(2^precision).
func NewHyperLogLog[T comparable](precision int) *HyperLogLog[T] {
	return NewHyperLogLogFunc(precision, comparableHash[T])
}

// NewHyperLogLogFunc is like NewHyperLogLog but hashes values with hash. The
// sketch scrambles the hash's bits itself, so any hash that rarely collides
// works. A deterministic one (FNV-1a, say) lets sketches built in different
// processes be merged. It panics if hash is nil.
// NewHyperLogLogFunc runs in O(2^precision).
func NewHyperLogLogFunc[T any](precision int, hash func(T) uint64) *HyperLogLog[T] {
	mustHash(hash)
	if precision < 4 || precision > 18 {
		panic("sketch: precision must be in [4, 18]")
	}
	return &HyperLogLog[T]{registers: make([]uint8, 1<<precision), p: precision, hash: hash}
}

// Add records value. Add runs in O(1).
func (h *HyperLogLog[T]) Add(value T) {
	x := mix64(h.hash(value))
	rank := uint8(min(bits.LeadingZeros64(x<<h.p), 64-h.p) + 1)
	i := x >> (64 - h.p)
	h.registers[i] = max(h.registers[i], rank)
}

// Count returns the estimated number of distinct values added, 0 for an empty
// sketch. Count runs in O(m).
func (h *HyperLogLog[T]) Count() uint64 {
	m := float64(len(h.registers))
	sum, zeros := 0.0, 0
	for _, r := range h.registers {
		sum += math.Ldexp(1, -int(r))
		if r == 0 {
			zeros++
		}
	}
	estimate := hllAlpha(len(h.registers)) * m * m / sum
	if estimate <= 2.5*m && zeros > 0 {
		estimate = m * math.Log(m/float64(zeros)) // linear counting
	}
	return uint64(math.Round(estimate))
}

// Merge adds every value recorded by other to h, as if h had seen both
// streams: each register keeps the larger of the two. Both sketches must hash
// alike. Two from NewHyperLogLog do; Func sketches must share the same hash
// function, which Merge cannot check. Merge returns an error wrapping
// ErrIncompatible if the precisions differ. Merge runs in O(m).
func (h *HyperLogLog[T]) Merge(other *HyperLogLog[T]) error {
	if h.p != other.p {
		return fmt.Errorf("%w: precision %d and %d", ErrIncompatible, h.p, other.p)
	}
	for i, r := range other.registers {
		h.registers[i] = max(h.registers[i], r)
	}
	return nil
}

// Clear empties the sketch. Clear runs in O(m).
func (h *HyperLogLog[T]) Clear() { clear(h.registers) }

// String returns the size of the sketch, like
// HyperLogLog{precision: 14, registers: 16384}. String runs in O(1).
func (h *HyperLogLog[T]) String() string {
	return fmt.Sprintf("HyperLogLog{precision: %d, registers: %d}", h.p, len(h.registers))
}

// hllAlpha returns the bias correction constant for m registers.
func hllAlpha(m int) float64 {
	switch m {
	case 16:
		return 0.673
	case 32:
		return 0.697
	case 64:
		return 0.709
	}
	return 0.7213 / (1 + 1.079/float64(m))
}
