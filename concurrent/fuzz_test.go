package concurrent

import (
	"maps"
	"slices"
	"testing"
)

// The fuzz targets run one goroutine against a plain model: they check the
// sequential behavior that every concurrent call must also have (the
// concurrent tests check the locking). They decode their input as a size
// byte, then pairs of bytes: an operation, then a value in 0 to 255.

// addSeeds gives f a seed corpus, so each target also runs as a normal test.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 1, 1, 1, 2, 1, 1, 1})
	f.Add([]byte{2, 0, 7, 0, 8, 0, 9, 1, 0, 1, 0, 2, 7, 3, 7, 3, 7, 4, 7})
	f.Add([]byte{1, 0, 1, 0, 2, 0, 3, 5, 0, 1, 0, 0, 4, 1, 9, 6, 0, 0, 5})
	all := []byte{3}
	for i := range 200 {
		all = append(all, byte(i), byte(i*7))
	}
	f.Add(all)
}

func FuzzShardedMap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		shards := 1
		if len(data) > 0 {
			shards, data = 1<<(data[0]%4), data[1:] // 1, 2, 4 or 8
		}
		m := NewShardedMap[int, int](shards)
		model := map[int]int{}
		for ; len(data) >= 2; data = data[2:] {
			k, v := int(data[1]%32), int(data[1])
			switch data[0] % 7 {
			case 0:
				m.Put(k, v)
				model[k] = v
			case 1:
				got, ok := m.Get(k)
				want, wantOK := model[k]
				if got != want || ok != wantOK {
					t.Fatalf("Get(%d) = (%d, %v), want (%d, %v)", k, got, ok, want, wantOK)
				}
			case 2:
				_, want := model[k]
				if got := m.Remove(k); got != want {
					t.Fatalf("Remove(%d) = %v, want %v", k, got, want)
				}
				delete(model, k)
			case 3: // add v to the value, removing the key when the sum is even
				f := func(old int, _ bool) (int, bool) { return old + v, (old+v)%2 == 1 }
				want, wantOK := f(model[k], false)
				got, ok := m.Update(k, f)
				if got != want || ok != wantOK {
					t.Fatalf("Update(%d) = (%d, %v), want (%d, %v)", k, got, ok, want, wantOK)
				}
				if ok {
					model[k] = want
				} else {
					delete(model, k)
				}
			case 4:
				if got := m.Len(); got != len(model) {
					t.Fatalf("Len() = %d, want %d", got, len(model))
				}
			case 5:
				if got := collect(t, m); !maps.Equal(got, model) {
					t.Fatalf("All() = %v, want %v", got, model)
				}
			case 6:
				if v == 0 { // rarely, so maps grow between clears
					m.Clear()
					clear(model)
				}
			}
		}
		if got := collect(t, m); !maps.Equal(got, model) {
			t.Fatalf("All() = %v, want %v", got, model)
		}
	})
}

func FuzzBlockingQueue(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		capacity := 1
		if len(data) > 0 {
			capacity, data = 1+int(data[0]%8), data[1:]
		}
		q := NewBlockingQueue[int](capacity)
		var model []int
		closed := false
		for ; len(data) >= 2; data = data[2:] {
			v := int(data[1])
			switch data[0] % 6 {
			case 0: // Put, only when it cannot wait forever on one goroutine
				if len(model) < capacity || closed {
					want := !closed
					if got := q.Put(v); got != want {
						t.Fatalf("Put(%d) = %v, want %v", v, got, want)
					}
					if want {
						model = append(model, v)
					}
				}
			case 1:
				want := len(model) < capacity && !closed
				if got := q.TryPut(v); got != want {
					t.Fatalf("TryPut(%d) = %v, want %v", v, got, want)
				}
				if want {
					model = append(model, v)
				}
			case 2: // Take, only when it cannot wait forever
				if len(model) > 0 || closed {
					got, ok := q.Take()
					checkTake(t, "Take", got, ok, &model)
				}
			case 3:
				got, ok := q.TryTake()
				checkTake(t, "TryTake", got, ok, &model)
			case 4:
				if got := q.Len(); got != len(model) {
					t.Fatalf("Len() = %d, want %d", got, len(model))
				}
			case 5:
				if v == 0 { // rarely, so most inputs exercise an open queue
					q.Close()
					closed = true
				}
			}
		}
		if q.Cap() != capacity {
			t.Fatalf("Cap() = %d, want %d", q.Cap(), capacity)
		}
		var got []int
		for {
			v, ok := q.TryTake()
			if !ok {
				break
			}
			got = append(got, v)
		}
		if !slices.Equal(got, model) {
			t.Fatalf("drained %v, want %v", got, model)
		}
	})
}

// checkTake compares a Take or TryTake result with the front of the model
// and pops the model when a value came out.
func checkTake(t *testing.T, name string, got int, ok bool, model *[]int) {
	t.Helper()
	if len(*model) == 0 {
		if got != 0 || ok {
			t.Fatalf("%s on empty = (%d, %v), want (0, false)", name, got, ok)
		}
		return
	}
	if want := (*model)[0]; got != want || !ok {
		t.Fatalf("%s = (%d, %v), want (%d, true)", name, got, ok, want)
	}
	*model = (*model)[1:]
}
