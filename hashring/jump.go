package hashring

import "math"

// Jump returns the bucket in [0, buckets) of key under jump consistent
// hashing (Lamping and Veach 2014). Growing from n to n+1 buckets moves only
// the keys that land in the new bucket n, about 1/(n+1) of them, and it needs
// no memory and no list of nodes, with a near perfect balance.
//
// Buckets are numbered, not named, so only the last bucket can be added or
// removed: removing bucket 3 of 10 renumbers buckets 4 to 9 and moves their
// keys. It suits shards numbered 0 to n-1 that only grow or shrink at the
// end; for named nodes that come and go, use Ring or Rendezvous.
//
// key should already be a hash: JumpString hashes a string first. Jump is the
// paper's algorithm, so it returns the same buckets as its reference code.
// It panics if buckets < 1 or buckets > math.MaxInt32, the paper's range,
// past which its floating-point step could overflow and differ between
// platforms. Jump runs in O(log buckets) expected time and allocates nothing.
func Jump(key uint64, buckets int) int {
	if buckets < 1 || buckets > math.MaxInt32 {
		panic("hashring: buckets must be in [1, math.MaxInt32]")
	}
	b, j := int64(-1), int64(0)
	for j < int64(buckets) {
		b = j
		key = key*2862933555777941757 + 1
		j = int64(float64(b+1) * (float64(1<<31) / float64(key>>33+1)))
	}
	return int(b)
}

// JumpString returns the bucket of a string key: Jump of the package's
// string hash of key (see the package documentation). It panics like Jump
// and runs in O(len(key) + log buckets).
func JumpString(key string, buckets int) int {
	return Jump(hash(key), buckets)
}
