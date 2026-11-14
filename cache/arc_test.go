package cache

import (
	"slices"
	"testing"
)

func (c *ARC[K, V]) checkInvariants(t testing.TB) {
	t.Helper()
	checkIndex(t, c.items, &c.t1, &c.t2, &c.b1, &c.b2)
	checkGhosts(t, &c.b1, &c.b2)
	if c.Len() > c.capacity {
		t.Fatalf("|T1|+|T2| = %d, capacity %d", c.Len(), c.capacity)
	}
	if l1 := c.t1.len + c.b1.len; l1 > c.capacity {
		t.Fatalf("|T1|+|B1| = %d, capacity %d", l1, c.capacity)
	}
	if len(c.items) > 2*c.capacity {
		t.Fatalf("%d keys tracked, capacity %d", len(c.items), c.capacity)
	}
	if c.p < 0 || c.p > c.capacity {
		t.Fatalf("p = %d, capacity %d", c.p, c.capacity)
	}
}

// naiveARC models ARC with slices, most recent first, following the paper.
type naiveARC struct {
	capacity, p int
	t1, t2      []pair
	b1, b2      []int
}

func (m *naiveARC) Get(key int) (int, bool) {
	for _, s := range []*[]pair{&m.t1, &m.t2} {
		if i := indexOf(*s, key); i >= 0 {
			p := (*s)[i]
			*s = slices.Delete(*s, i, i+1)
			m.t2 = slices.Insert(m.t2, 0, p)
			return p.value, true
		}
	}
	return 0, false
}

func (m *naiveARC) Put(key, value int) {
	if _, ok := m.Get(key); ok {
		m.t2[0].value = value
		return
	}
	if i := slices.Index(m.b1, key); i >= 0 {
		m.p = min(m.capacity, m.p+max(1, len(m.b2)/len(m.b1)))
		m.b1 = slices.Delete(m.b1, i, i+1)
		m.replace(false)
		m.t2 = slices.Insert(m.t2, 0, pair{key, value})
		return
	}
	if i := slices.Index(m.b2, key); i >= 0 {
		m.p = max(0, m.p-max(1, len(m.b1)/len(m.b2)))
		m.b2 = slices.Delete(m.b2, i, i+1)
		m.replace(true)
		m.t2 = slices.Insert(m.t2, 0, pair{key, value})
		return
	}
	if len(m.t1)+len(m.b1) == m.capacity {
		if len(m.t1) < m.capacity {
			m.b1 = m.b1[:len(m.b1)-1]
			m.replace(false)
		} else {
			m.t1 = m.t1[:len(m.t1)-1]
		}
	} else {
		if len(m.t1)+len(m.t2)+len(m.b1)+len(m.b2) == 2*m.capacity {
			m.b2 = m.b2[:len(m.b2)-1]
		}
		m.replace(false)
	}
	m.t1 = slices.Insert(m.t1, 0, pair{key, value})
}

func (m *naiveARC) replace(inB2 bool) {
	if m.Len() < m.capacity {
		return
	}
	if len(m.t1) > 0 && (len(m.t1) > m.p || inB2 && len(m.t1) == m.p) {
		y := m.t1[len(m.t1)-1]
		m.t1 = m.t1[:len(m.t1)-1]
		m.b1 = slices.Insert(m.b1, 0, y.key)
		return
	}
	y := m.t2[len(m.t2)-1]
	m.t2 = m.t2[:len(m.t2)-1]
	m.b2 = slices.Insert(m.b2, 0, y.key)
}

func (m *naiveARC) Remove(key int) bool {
	for _, s := range []*[]pair{&m.t1, &m.t2} {
		if i := indexOf(*s, key); i >= 0 {
			*s = slices.Delete(*s, i, i+1)
			return true
		}
	}
	for _, s := range []*[]int{&m.b1, &m.b2} {
		if i := slices.Index(*s, key); i >= 0 {
			*s = slices.Delete(*s, i, i+1)
		}
	}
	return false
}

func (m *naiveARC) Len() int { return len(m.t1) + len(m.t2) }

func (m *naiveARC) Clear() {
	m.p = 0
	m.t1, m.t2, m.b1, m.b2 = nil, nil, nil, nil
}

func (m *naiveARC) String() string { return format(m.t2, m.t1) }

func arcPair(capacity int) (Cache[int, int], Cache[int, int]) {
	return NewARC[int, int](capacity), &naiveARC{capacity: capacity}
}

func TestARC(t *testing.T) {
	testCache(t, func(capacity int) Cache[int, int] { return NewARC[int, int](capacity) }, 1, 2, 3, 10)
}

func TestARCEviction(t *testing.T) {
	runScenarios(t, []scenario{
		{"all four cases", NewARC[int, int](2), []step{
			put(1, 1, "map[1:1]"),
			put(2, 2, "map[2:2 1:1]"),
			hit(1, 1, "map[1:1 2:2]"),     // Case I: 1 moves to T2
			put(3, 3, "map[1:1 3:3]"),     // Case IV.B: 2 goes to B1
			miss(2, "map[1:1 3:3]"),       // a ghost has no value
			put(2, 20, "map[2:20 3:3]"),   // Case II: p = 1, 1 goes to B2
			miss(1, "map[2:20 3:3]"),      // a ghost has no value
			put(1, 10, "map[1:10 2:20]"),  // Case III: p = 0, 3 goes to B1
			put(4, 4, "map[1:10 4:4]"),    // Case IV.B: 2 goes to B2
			put(5, 5, "map[1:10 5:5]"),    // Case IV.A: B1 drops 3, 4 goes to B1
			put(6, 6, "map[1:10 6:6]"),    // Case IV.A: B1 drops 4, 5 goes to B1
			hit(6, 6, "map[6:6 1:10]"),    // Case I
			put(7, 7, "map[6:6 7:7]"),     // Case IV.B, directory full: B2 drops 2, 1 goes to B2
			del(5, false, "map[6:6 7:7]"), // forgets ghost 5
			del(6, true, "map[7:7]"),      // leaves room
			put(1, 100, "map[1:100 7:7]"), // Case III with room: no eviction
		}},
		{"T1 fills the cache", NewARC[int, int](2), []step{
			put(1, 1, ""),
			put(2, 2, "map[2:2 1:1]"),
			put(3, 3, "map[3:3 2:2]"), // Case IV.A with B1 empty: 1 is not remembered
			put(1, 1, "map[1:1 3:3]"), // so 1 enters T1, not T2
		}},
	})
}

func TestARCAdaptsP(t *testing.T) {
	c := NewARC[int, int](4)
	var warmUp []step
	for k := 1; k <= 4; k++ {
		warmUp = append(warmUp, put(k, k, ""))
	}
	for k := 1; k <= 4; k++ {
		warmUp = append(warmUp, hit(k, k, ""))
	}
	warmUp = append(warmUp,
		put(5, 5, "map[4:4 3:3 2:2 5:5]"), // B2 = 1
		hit(5, 5, "map[5:5 4:4 3:3 2:2]"),
		put(6, 6, "map[5:5 4:4 3:3 6:6]"), // B2 = 2 1
		hit(6, 6, "map[6:6 5:5 4:4 3:3]"),
		put(7, 7, "map[6:6 5:5 4:4 7:7]"), // B2 = 3 2 1
		put(8, 8, "map[6:6 5:5 4:4 8:8]"), // B1 = 7
	)
	runScenarios(t, []scenario{{"warm up", c, warmUp}})
	if c.p != 0 {
		t.Fatalf("p = %d after warm up, want 0", c.p)
	}

	// A B1 hit grows p by |B2|/|B1| = 3, and T2 makes room since |T1| <= p.
	runScenarios(t, []scenario{{"B1 hit", c, []step{
		put(7, 70, "map[7:70 6:6 5:5 8:8]"),
	}}})
	if c.p != 3 {
		t.Fatalf("p = %d after a B1 hit, want 3", c.p)
	}

	runScenarios(t, []scenario{{"fill T1", c, []step{
		put(9, 9, "map[7:70 6:6 9:9 8:8]"),
		put(10, 10, "map[7:70 10:10 9:9 8:8]"),
		put(11, 11, "map[11:11 10:10 9:9 8:8]"),
		put(12, 12, "map[12:12 11:11 10:10 9:9]"),
	}}})

	// A B2 hit shrinks p by 1, and T1 makes room since |T1| > p.
	runScenarios(t, []scenario{{"B2 hit", c, []step{
		put(4, 40, "map[4:40 12:12 11:11 10:10]"),
	}}})
	if c.p != 2 {
		t.Fatalf("p = %d after a B2 hit, want 2", c.p)
	}
}

func TestNewARCPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "NewARC", func() { NewARC[int, int](capacity) })
	}
	if got := NewARC[int, int](4).Cap(); got != 4 {
		t.Errorf("Cap() = %d, want 4", got)
	}
}

func TestARCRandom(t *testing.T) {
	testRandom(t, arcPair, 1, 2, 3, 4, 5, 8, 16)
}
