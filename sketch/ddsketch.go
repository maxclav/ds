package sketch

import (
	"fmt"
	"math"
)

// DDSketch estimates quantiles of a stream of float64 values with a relative
// error of at most alpha (Masson, Rim and Lee 2019). With
// gamma = (1+alpha)/(1-alpha), a positive value x goes to bucket
// i = ceil(log_gamma(x)), which covers (gamma^(i-1), gamma^i] and reports
// gamma^i * (1-alpha): within alpha of every value in it. Negative
// values go to a mirrored set of buckets and zeros to their own count.
// Quantile walks the buckets in value order, so its answer is within alpha of
// the true quantile; it never leaves the range of the values added.
//
// The buckets between the smallest and largest magnitude added are stored
// densely: there are about ln(max/min)/(2*alpha), so memory grows with the
// log of the value range (about 1,400 buckets of 8 bytes to span 1e-6 to 1e6
// at alpha = 0.01, at most about 73,000 for the whole float64 range). The
// guarantee holds for magnitudes in the normal float64 range; subnormal values
// (below 2^-1022) have too few bits to be reported within alpha.
//
// Add panics on NaN and infinite values, which have no rank among the others.
//
// The zero value is not usable: create one with NewDDSketch.
type DDSketch struct {
	alpha    float64
	logGamma float64 // ln(gamma)
	pos, neg store   // buckets of positive values and of the magnitudes of negative ones
	zero     uint64  // zeros added
	count    uint64
	min, max float64 // +Inf and -Inf while empty
}

// NewDDSketch returns an empty DDSketch with relative accuracy alpha. It
// panics if alpha is not in [1e-9, 1): below 1e-9, float64 rounding in the
// bucket mapping is no longer small next to alpha. NewDDSketch runs in O(1).
func NewDDSketch(alpha float64) *DDSketch {
	if !(alpha >= 1e-9 && alpha < 1) { // also rejects NaN
		panic("sketch: relative accuracy must be in [1e-9, 1)")
	}
	s := &DDSketch{alpha: alpha, logGamma: math.Log1p(2 * alpha / (1 - alpha))}
	s.Clear()
	return s
}

// Add records x. It panics if x is NaN or infinite. Add runs in O(1), plus
// growing the store when x falls outside its bucket range: O(B) in total for
// B buckets.
func (s *DDSketch) Add(x float64) {
	switch {
	case math.IsNaN(x) || math.IsInf(x, 0):
		panic("sketch: NaN or infinite value")
	case x > 0:
		s.pos.add(s.index(x), 1)
	case x < 0:
		s.neg.add(s.index(-x), 1)
	default:
		s.zero++
	}
	s.count++
	s.min = min(s.min, x)
	s.max = max(s.max, x)
}

// Quantile returns an estimate of the q-quantile, the value of rank
// floor(q*(Count()-1)) counting from 0 in sorted order, within alpha of it
// relative to its magnitude, and true; or 0 and false if the sketch is empty.
// It panics if q is not in [0, 1]. Quantile runs in O(B) for B buckets.
func (s *DDSketch) Quantile(q float64) (float64, bool) {
	if !(q >= 0 && q <= 1) { // also rejects NaN
		panic("sketch: quantile must be in [0, 1]")
	}
	if s.count == 0 {
		return 0, false
	}
	rank := min(uint64(q*float64(s.count-1)), s.count-1)
	var v float64
	switch {
	case rank < s.neg.total: // the negatives, largest magnitude first
		v = -s.value(s.neg.index(s.neg.total - 1 - rank))
	case rank < s.neg.total+s.zero:
		v = 0
	default:
		v = s.value(s.pos.index(rank - s.neg.total - s.zero))
	}
	return min(max(v, s.min), s.max), true // clamping only moves v closer
}

// Count returns the number of values added. Count runs in O(1).
func (s *DDSketch) Count() uint64 { return s.count }

// Merge adds every value recorded by other to s, as if s had seen both
// streams. Merge returns an error wrapping ErrIncompatible if the relative
// accuracies differ. Merge runs in O(B) amortized for B buckets in other.
func (s *DDSketch) Merge(other *DDSketch) error {
	if s.alpha != other.alpha {
		return fmt.Errorf("%w: relative accuracy %v and %v", ErrIncompatible, s.alpha, other.alpha)
	}
	s.pos.merge(&other.pos)
	s.neg.merge(&other.neg)
	s.zero += other.zero
	s.count += other.count
	s.min = min(s.min, other.min)
	s.max = max(s.max, other.max)
	return nil
}

// Clear empties the sketch. Clear runs in O(1).
func (s *DDSketch) Clear() {
	s.pos, s.neg = store{}, store{}
	s.zero, s.count = 0, 0
	s.min, s.max = math.Inf(1), math.Inf(-1)
}

// String returns the accuracy and size of the sketch, like
// DDSketch{alpha: 0.01, count: 3}. String runs in O(1).
func (s *DDSketch) String() string {
	return fmt.Sprintf("DDSketch{alpha: %v, count: %d}", s.alpha, s.count)
}

// index returns the bucket of the positive value x, ceil(log_gamma(x)).
func (s *DDSketch) index(x float64) int {
	return int(math.Ceil(math.Log(x) / s.logGamma))
}

// value returns the value bucket i reports, gamma^i * (1-alpha). It is +Inf
// past the largest float64, which Quantile clamps to the maximum.
func (s *DDSketch) value(i int) float64 {
	return (1 - s.alpha) * math.Exp(float64(i)*s.logGamma)
}

// store counts values per bucket over a contiguous range of bucket indexes.
type store struct {
	counts []uint64 // counts[j] is the count of bucket offset+j
	offset int
	total  uint64
}

// add adds n to bucket i, growing the range to include it. Growing at the
// front at least doubles the slice, so prepending is amortized O(1) per
// bucket like append.
func (s *store) add(i int, n uint64) {
	if len(s.counts) == 0 {
		s.offset = i
	}
	if i < s.offset {
		grow := max(s.offset-i, len(s.counts))
		s.counts = append(make([]uint64, grow, grow+len(s.counts)), s.counts...)
		s.offset -= grow
	}
	if j := i - s.offset; j >= len(s.counts) {
		s.counts = append(s.counts, make([]uint64, j-len(s.counts)+1)...)
	}
	s.counts[i-s.offset] += n
	s.total += n
}

// merge adds every count of o to s.
func (s *store) merge(o *store) {
	for j, c := range o.counts {
		if c > 0 {
			s.add(o.offset+j, c)
		}
	}
}

// index returns the bucket holding the value of the given rank, counting from
// 0 in increasing order. rank must be below s.total.
func (s *store) index(rank uint64) int {
	j := 0
	for rank >= s.counts[j] {
		rank -= s.counts[j]
		j++
	}
	return s.offset + j
}
