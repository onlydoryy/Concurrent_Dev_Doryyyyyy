// Dorian Nowacki (C00288613)
// Copyright (c) 2026 Dorian Nowacki (student contributions)
// Completed from the Barrier Struct course starter.

// CLASSMATES I WORKED WITH:
// Sean McGrath

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// The barrier keeps the channel, mutex, and counters together.
type barrier struct {
	theChan chan struct{}
	theLock sync.Mutex
	total   int
	count   int
}

// createBarrier returns a shared barrier that releases total workers once.
func createBarrier(total int) *barrier {
	// Share a pointer so workers use the same barrier without copying its mutex.
	return &barrier{
		theChan: make(chan struct{}),
		total:   total,
	}
}

// wait records an arrival and blocks until the last worker closes the channel.
func (b *barrier) wait() {
	b.theLock.Lock()
	b.count++
	if b.count == b.total {
		// Closing the channel releases every waiting worker at once.
		close(b.theChan)
	}
	b.theLock.Unlock()

	// Wait outside the mutex so the other workers can record their arrival.
	<-b.theChan
}

// WorkWithRendezvous runs Part A, waits at the shared barrier, and then runs Part B.
func WorkWithRendezvous(wg *sync.WaitGroup, worker int, b *barrier) {
	defer wg.Done()
	time.Sleep(time.Duration(rand.IntN(5)) * time.Second)
	fmt.Println("Part A", worker)
	b.wait()
	fmt.Println("PartB", worker)
}

// main starts five workers with the same barrier and waits for them to finish.
func main() {
	const threadCount = 5
	b := createBarrier(threadCount)
	var wg sync.WaitGroup

	wg.Add(threadCount)
	for worker := range threadCount {
		go WorkWithRendezvous(&wg, worker, b)
	}
	wg.Wait()
}
