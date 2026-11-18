// Package sketch implements streaming summaries that answer approximate
// questions about a stream in fixed or slowly growing memory: HyperLogLog
// counts distinct values, CountMinSketch estimates how often each value
// occurred, SpaceSaving finds the most frequent values, and DDSketch estimates
// quantiles with a bounded relative error. Each can merge with another sketch
// of the same shape, so a stream can be summarized in parts and combined.
package sketch
