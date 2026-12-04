package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestReusableBarrierWaitsInEveryRound checks that no worker reaches Part B
// before every worker finishes Part A in the same round.
func TestReusableBarrierWaitsInEveryRound(t *testing.T) {
	const workers = 10
	const rounds = 12

	b := newBarrier(workers)
	var arrivals [rounds]atomic.Int32
	var wg sync.WaitGroup

	wg.Add(workers)
	for worker := range workers {
		go func() {
			defer wg.Done()

			for round := range rounds {
				arrivals[round].Add(1)
				b.wait()

				if got := arrivals[round].Load(); got != workers {
					t.Errorf("worker %d passed round %d with %d of %d arrivals", worker+1, round+1, got, workers)
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("workers did not finish all barrier rounds")
	}
}
