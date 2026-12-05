package concurrent

import (
	"sync"
	"testing"
	"testing/synctest"
)

func TestNewBlockingQueuePanics(t *testing.T) {
	for _, n := range []int{-1, 0} {
		mustPanic(t, "concurrent: BlockingQueue capacity must be at least 1", func() { NewBlockingQueue[int](n) })
	}
}

func TestBlockingQueueFIFO(t *testing.T) {
	q := NewBlockingQueue[int](3)
	if q.Cap() != 3 || q.Len() != 0 || q.String() != "[]" {
		t.Fatalf("new queue: Cap %d, Len %d, String %q", q.Cap(), q.Len(), q)
	}
	if v, ok := q.TryTake(); v != 0 || ok {
		t.Fatalf("TryTake on empty = (%d, %v), want (0, false)", v, ok)
	}
	next, want := 0, 0
	// Fill, then take two and put two, several times, so the ring wraps.
	for round := range 5 {
		for q.Len() < q.Cap() {
			if !q.TryPut(next) {
				t.Fatalf("round %d: TryPut(%d) = false with Len %d", round, next, q.Len())
			}
			next++
		}
		if q.TryPut(-1) {
			t.Fatal("TryPut on a full queue = true")
		}
		for range 2 {
			if v, ok := q.TryTake(); v != want || !ok {
				t.Fatalf("TryTake = (%d, %v), want (%d, true)", v, ok, want)
			}
			want++
		}
	}
	q.TryPut(11)
	q.TryPut(12)
	if s := q.String(); s != "[10 11 12]" {
		t.Fatalf("String() = %q, want [10 11 12]", s)
	}
	for range 3 {
		if v, ok := q.Take(); v != want || !ok { // does not block: not empty
			t.Fatalf("Take = (%d, %v), want (%d, true)", v, ok, want)
		}
		want++
	}
}

func TestBlockingQueuePutWaitsWhileFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewBlockingQueue[int](1)
		q.Put(1)
		done := false
		go func() {
			q.Put(2)
			done = true
		}()
		synctest.Wait() // the goroutine is now durably blocked in Cond.Wait
		if done {
			t.Fatal("Put returned while the queue was full")
		}
		if v, _ := q.Take(); v != 1 {
			t.Fatalf("Take = %d, want 1", v)
		}
		synctest.Wait()
		if !done {
			t.Fatal("Put still waiting after Take freed a slot")
		}
		if v, _ := q.Take(); v != 2 {
			t.Fatalf("Take = %d, want 2", v)
		}
	})
}

func TestBlockingQueueTakeWaitsWhileEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewBlockingQueue[string](2)
		got := make([]string, 0, 2)
		go func() {
			for range 2 {
				v, _ := q.Take()
				got = append(got, v)
			}
		}()
		synctest.Wait()
		if len(got) != 0 {
			t.Fatalf("Take returned %v from an empty queue", got)
		}
		q.Put("a")
		synctest.Wait()
		if len(got) != 1 || got[0] != "a" {
			t.Fatalf("after one Put, took %v, want [a]", got)
		}
		q.Put("b")
		synctest.Wait()
		if len(got) != 2 || got[1] != "b" {
			t.Fatalf("after two Puts, took %v, want [a b]", got)
		}
	})
}

func TestBlockingQueueCloseWakesTakers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewBlockingQueue[int](2)
		const takers = 3
		results := make(chan bool, takers)
		for range takers {
			go func() {
				_, ok := q.Take()
				results <- ok
			}()
		}
		synctest.Wait()
		q.Close()
		for range takers {
			if <-results {
				t.Fatal("Take on an empty closed queue reported ok")
			}
		}
	})
}

func TestBlockingQueueCloseWakesPutters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewBlockingQueue[int](1)
		q.Put(1)
		const putters = 3
		results := make(chan bool, putters)
		for i := range putters {
			go func() { results <- q.Put(10 + i) }()
		}
		synctest.Wait()
		q.Close()
		q.Close() // closing twice has no effect
		for range putters {
			if <-results {
				t.Fatal("a Put woken by Close reported it added its value")
			}
		}
		if q.Put(2) || q.TryPut(2) {
			t.Fatal("Put or TryPut after Close reported true")
		}
		// Take drains what was put before Close, then reports closed.
		if v, ok := q.Take(); v != 1 || !ok {
			t.Fatalf("Take after Close = (%d, %v), want (1, true)", v, ok)
		}
		if v, ok := q.Take(); v != 0 || ok {
			t.Fatalf("Take on drained closed queue = (%d, %v), want (0, false)", v, ok)
		}
	})
}

// TestBlockingQueueConcurrent runs producers and consumers on a small queue,
// so both sides keep waiting on each other. Run it with -race. Every value
// must come out exactly once.
func TestBlockingQueueConcurrent(t *testing.T) {
	const (
		producers = 4
		consumers = 4
		perProd   = 2000
	)
	q := NewBlockingQueue[int](8)
	var producing, consuming sync.WaitGroup
	for p := range producers {
		producing.Go(func() {
			for i := range perProd {
				if !q.Put(p*perProd + i) {
					t.Error("Put reported closed before Close")
				}
			}
		})
	}
	taken := make([][]int, consumers)
	for c := range consumers {
		consuming.Go(func() {
			for {
				v, ok := q.Take()
				if !ok {
					return
				}
				taken[c] = append(taken[c], v)
			}
		})
	}
	producing.Wait()
	q.Close() // consumers drain the rest, then stop
	consuming.Wait()

	seen := make([]bool, producers*perProd)
	for _, values := range taken {
		last := map[int]int{} // per producer, the last value taken: FIFO keeps them rising
		for _, v := range values {
			if seen[v] {
				t.Fatalf("value %d taken twice", v)
			}
			seen[v] = true
			if p := v / perProd; v < last[p] {
				t.Fatalf("one consumer took %d after %d from the same producer", v, last[p])
			} else {
				last[p] = v
			}
		}
	}
	for v, ok := range seen {
		if !ok {
			t.Fatalf("value %d never taken", v)
		}
	}
	if q.Len() != 0 {
		t.Fatalf("Len() = %d after draining", q.Len())
	}
}
