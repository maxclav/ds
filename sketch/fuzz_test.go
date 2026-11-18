package sketch

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// The fuzz targets decode their input as a shape byte (see fuzzShape), then
// pairs of bytes. For the counting sketches the first byte of a pair picks
// one of two sketches (low bit) and a count (the other bits), and the second
// is a value: the two sketches are checked against exact models, then merged
// and checked against the model of both streams. DDSketch reads each pair as
// a signed float64 spanning many magnitudes.

// fuzzShape consumes the first byte of data, if any, as a shape selector.
func fuzzShape(data []byte) (int, []byte) {
	if len(data) == 0 {
		return 0, data
	}
	return int(data[0]), data[1:]
}

// addSeeds gives f a seed corpus: a few hand-written inputs and random ones.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 2, 1, 3, 1, 2, 1, 4, 2})
	f.Add([]byte{5, 255, 7, 254, 7, 0, 0, 1, 0, 128, 128})
	// Many adds of few values: heavy hitters and repeated buckets.
	repeat := []byte{1}
	for i := range 1000 {
		repeat = append(repeat, byte(i%7), byte(i%5))
	}
	f.Add(repeat)
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{16, 64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
}

func FuzzHyperLogLog(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		shape, data := fuzzShape(data)
		p := 4 + shape%15
		a, b, all := NewHyperLogLogFunc(p, identity), NewHyperLogLogFunc(p, identity), NewHyperLogLogFunc(p, identity)
		model := map[int]bool{}
		for ; len(data) >= 2; data = data[2:] {
			v := int(data[1])
			if data[0]%2 == 0 {
				a.Add(v)
			} else {
				b.Add(v)
			}
			model[v] = true
		}
		for v := range model { // each value once, in another order
			all.Add(v)
		}
		if err := a.Merge(b); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		if !slices.Equal(a.registers, all.registers) {
			t.Fatal("registers depend on duplicates, order or merging")
		}
		if got := a.Count(); (got == 0) != (len(model) == 0) {
			t.Fatalf("Count() = %d for %d distinct values", got, len(model))
		}
	})
}

func FuzzCountMinSketch(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		shape, data := fuzzShape(data)
		epsilon := []float64{0.9, 0.5, 0.2, 0.05}[shape%4] // 4 to 55 counters per row
		delta := []float64{0.9, 0.3, 0.05}[shape/4%3]      // 1 to 3 rows
		sketches := [2]*CountMinSketch[int]{NewCountMinSketchFunc(epsilon, delta, identity), NewCountMinSketchFunc(epsilon, delta, identity)}
		models := [2]map[int]uint64{{}, {}}
		all := map[int]uint64{}
		for ; len(data) >= 2; data = data[2:] {
			i, c, v := data[0]%2, uint64(data[0]>>1), int(data[1])
			sketches[i].Add(v, c)
			models[i][v] += c
			all[v] += c
		}
		checkCountMin(t, sketches[0], models[0], 255, epsilon)
		checkCountMin(t, sketches[1], models[1], 255, epsilon)
		if err := sketches[0].Merge(sketches[1]); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		checkCountMin(t, sketches[0], all, 255, epsilon)
	})
}

func FuzzSpaceSaving(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		shape, data := fuzzShape(data)
		k := 1 + shape%16
		sketches := [2]*SpaceSaving[int]{NewSpaceSaving[int](k), NewSpaceSaving[int](k)}
		models := [2]map[int]uint64{{}, {}}
		all := map[int]uint64{}
		for ; len(data) >= 2; data = data[2:] {
			i, c, v := data[0]%2, uint64(data[0]>>1), int(data[1]%32) // few values, so some are heavy
			sketches[i].Add(v, c)
			models[i][v] += c
			all[v] += c
		}
		sketches[0].checkInvariants(t, models[0])
		sketches[1].checkInvariants(t, models[1])
		if err := sketches[0].Merge(sketches[1]); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		sketches[0].checkInvariants(t, all)
	})
}

func FuzzDDSketch(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		shape, data := fuzzShape(data)
		alpha := []float64{0.005, 0.01, 0.05, 0.2, 0.5, 0.9}[shape%6]
		a, b := NewDDSketch(alpha), NewDDSketch(alpha)
		var valuesA, all []float64
		for ; len(data) >= 2; data = data[2:] {
			x := float64(int8(data[0])) * math.Ldexp(1, int(data[1]%64)-32) // 0 or |x| in [2^-32, 2^38]
			if len(all)%2 == 0 {
				a.Add(x)
				valuesA = append(valuesA, x)
			} else {
				b.Add(x)
			}
			all = append(all, x)
		}
		checkQuantiles(t, a, valuesA)
		if err := a.Merge(b); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		checkQuantiles(t, a, all)
	})
}
