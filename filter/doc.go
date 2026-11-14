// Package filter implements approximate membership filters behind the Filter
// interface: BloomFilter, CountingBloomFilter (a Bloom filter with counters,
// so values can be removed) and CuckooFilter (Fan et al. 2014, which also
// supports removal). They trade a small false positive rate for far less
// memory than a set.
package filter
