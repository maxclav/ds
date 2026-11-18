package hashring

import (
	"cmp"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// FuzzRing and FuzzRendezvous decode their data as pairs of bytes: an
// operation, then an argument v. Nodes are n0 to n15, so adds and removes
// often find the node already there. Lookups go through the unexported get
// and getN at a position derived from v, often right at, before or after a
// point, and a "collapse" operation moves every point or node hash to one of
// a few values, so equal positions and equal weights, which 64-bit hashes
// never produce in practice, are common. Every lookup is compared with a
// brute-force model as it comes; the structure is checked at the end.

// fuzzSeeds returns the seed data: a few hand-written inputs and random ones.
func fuzzSeeds() [][]byte {
	seeds := [][]byte{
		{},
		{0, 0, 0, 1, 0, 2, 2, 200, 3, 201}, // add n0, n1, n2, then look up
		{0, 0, 0, 1, 0, 2, 4, 0, 2, 70, 3, 203, 1, 1, 2, 9}, // collapse, look up, remove
	}
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{16, 64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		seeds = append(seeds, data)
	}
	return seeds
}

// fuzzNode returns the node name argument v stands for: n0 to n15.
func fuzzNode(v byte) string {
	return "n" + strconv.Itoa(int(v%16))
}

// fuzzPosition returns a position on the circle for argument v: anywhere when
// v < 64 or there are no hashes, otherwise just before, at or just after one
// of hashes.
func fuzzPosition(hashes []uint64, v byte) uint64 {
	if len(hashes) == 0 || v < 64 {
		return uint64(v) * 0x9e3779b97f4a7c15
	}
	return hashes[int(v)%len(hashes)] + uint64(v%3) - 1
}

// ringOwner is Ring.get by linear scan: the point at the shortest clockwise
// distance from h, the smaller node name on equal distances.
func ringOwner(points []point, h uint64) (string, bool) {
	if len(points) == 0 {
		return "", false
	}
	best := points[0]
	for _, p := range points[1:] {
		if d, bd := p.hash-h, best.hash-h; d < bd || d == bd && p.node < best.node {
			best = p
		}
	}
	return best.node, true
}

// ringOwners is Ring.getN by brute force: the points by clockwise distance
// from h, then by node name, keeping each node's first.
func ringOwners(points []point, h uint64, n int) []string {
	points = slices.Clone(points)
	slices.SortFunc(points, func(a, b point) int {
		return cmp.Or(cmp.Compare(a.hash-h, b.hash-h), strings.Compare(a.node, b.node))
	})
	var nodes []string
	for _, p := range points {
		if len(nodes) < n && !slices.Contains(nodes, p.node) {
			nodes = append(nodes, p.node)
		}
	}
	return nodes
}

func FuzzRing(f *testing.F) {
	for i, data := range fuzzSeeds() {
		f.Add(uint8(i), data)
	}
	f.Fuzz(func(t *testing.T, size uint8, data []byte) {
		replicas := 1 + int(size%8)
		r := NewRing(replicas)
		var model []point // every point, in no order
		has := func(node string) bool {
			return slices.ContainsFunc(model, func(p point) bool { return p.node == node })
		}
		for ; len(data) >= 2; data = data[2:] {
			v := data[1]
			switch data[0] % 5 {
			case 0:
				node := fuzzNode(v)
				if !has(node) {
					for i := range replicas {
						model = append(model, point{pointHash(node, i), node})
					}
				}
				r.Add(node)
			case 1:
				node := fuzzNode(v)
				if got, want := r.Remove(node), has(node); got != want {
					t.Fatalf("Remove(%s) = %v, want %v", node, got, want)
				}
				model = slices.DeleteFunc(model, func(p point) bool { return p.node == node })
			case 2:
				h := fuzzPosition(ringHashes(model), v)
				gotNode, gotOK := r.get(h)
				if wantNode, wantOK := ringOwner(model, h); gotNode != wantNode || gotOK != wantOK {
					t.Fatalf("get(%#x) = %q, %v, want %q, %v", h, gotNode, gotOK, wantNode, wantOK)
				}
			case 3:
				h, n := fuzzPosition(ringHashes(model), v), int(v%6)
				if got, want := r.getN(h, n), ringOwners(model, h, n); !slices.Equal(got, want) {
					t.Fatalf("getN(%#x, %d) = %v, want %v", h, n, got, want)
				}
			case 4: // collapse every point to one of 8 positions
				for i := range r.points {
					r.points[i].hash &= 7
				}
				slices.SortFunc(r.points, comparePoints)
				for i := range model {
					model[i].hash &= 7
				}
			}
		}
		slices.SortFunc(model, comparePoints)
		if !slices.Equal(r.points, model) {
			t.Fatalf("points = %v, want %v", r.points, model)
		}
		var nodes []string
		for _, p := range model {
			nodes = append(nodes, p.node)
		}
		slices.Sort(nodes)
		if nodes = slices.Compact(nodes); !slices.Equal(slices.Collect(r.All()), nodes) || r.Len() != len(nodes) {
			t.Fatalf("nodes %v, Len %d, want %v", r.nodes, r.Len(), nodes)
		}
	})
}

// ringHashes returns the positions of points.
func ringHashes(points []point) []uint64 {
	hashes := make([]uint64, len(points))
	for i, p := range points {
		hashes[i] = p.hash
	}
	return hashes
}

// rendezvousOwners is Rendezvous.getN by brute force: the nodes by decreasing
// weight for h, then by name.
func rendezvousOwners(model map[string]uint64, h uint64, n int) []string {
	nodes := slices.SortedFunc(maps.Keys(model), func(a, b string) int {
		return cmp.Or(cmp.Compare(weight(model[b], h), weight(model[a], h)), strings.Compare(a, b))
	})
	return nodes[:min(n, len(nodes))]
}

func FuzzRendezvous(f *testing.F) {
	for _, data := range fuzzSeeds() {
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewRendezvous()
		model := map[string]uint64{} // node name to hash
		for ; len(data) >= 2; data = data[2:] {
			v := data[1]
			h := fuzzPosition(nil, v)
			switch data[0] % 5 {
			case 0:
				node := fuzzNode(v)
				if _, ok := model[node]; !ok {
					model[node] = hash(node)
				}
				r.Add(node)
			case 1:
				node := fuzzNode(v)
				_, want := model[node]
				if got := r.Remove(node); got != want {
					t.Fatalf("Remove(%s) = %v, want %v", node, got, want)
				}
				delete(model, node)
			case 2:
				// The argmax over every node, the smaller name on equal weights.
				wantNode, wantOK, best := "", false, uint64(0)
				for node, nh := range model {
					if w := weight(nh, h); !wantOK || w > best || w == best && node < wantNode {
						wantNode, wantOK, best = node, true, w
					}
				}
				if gotNode, gotOK := r.get(h); gotNode != wantNode || gotOK != wantOK {
					t.Fatalf("get(%#x) = %q, %v, want %q, %v", h, gotNode, gotOK, wantNode, wantOK)
				}
			case 3:
				n := int(v % 6)
				if got, want := r.getN(h, n), rendezvousOwners(model, h, n); n == 0 && got != nil || !slices.Equal(got, want) {
					t.Fatalf("getN(%#x, %d) = %v, want %v", h, n, got, want)
				}
			case 4: // collapse every node hash to 0 or 1, so weights tie
				for i := range r.nodes {
					r.nodes[i].hash &= 1
				}
				for node := range model {
					model[node] &= 1
				}
			}
		}
		if len(r.nodes) != len(model) {
			t.Fatalf("%d nodes, want %d", len(r.nodes), len(model))
		}
		for i, node := range r.nodes {
			if i > 0 && r.nodes[i-1].name >= node.name {
				t.Fatalf("nodes not sorted by name: %v", r.nodes)
			}
			if nh, ok := model[node.name]; !ok || nh != node.hash {
				t.Fatalf("node %s with hash %#x, want %#x (present: %v)", node.name, node.hash, nh, ok)
			}
		}
	})
}

// FuzzJump checks the properties that make Jump consistent: the bucket is in
// range, one more bucket moves the key only to the new bucket, and shrinking
// to just past the key's bucket keeps it there.
func FuzzJump(f *testing.F) {
	f.Add(uint64(0), uint32(1))
	f.Add(uint64(42), uint32(57))
	f.Add(uint64(0xDEAD10CC), uint32(666))
	f.Add(uint64(math.MaxUint64), uint32(math.MaxInt32-1))
	f.Fuzz(func(t *testing.T, key uint64, n uint32) {
		buckets := 1 + int(n%(math.MaxInt32-1)) // 1 to MaxInt32-1, so buckets+1 is valid
		b := Jump(key, buckets)
		if b < 0 || b >= buckets {
			t.Fatalf("Jump(%#x, %d) = %d, out of range", key, buckets, b)
		}
		if grown := Jump(key, buckets+1); grown != b && grown != buckets {
			t.Fatalf("Jump(%#x, %d) = %d, but %d buckets put it in %d", key, buckets, b, buckets+1, grown)
		}
		if shrunk := Jump(key, b+1); shrunk != b {
			t.Fatalf("Jump(%#x, %d) = %d, but %d buckets put it in %d", key, buckets, b, b+1, shrunk)
		}
	})
}
