//////////////////////////////////////////////////////////////////////////////////
//Dorian Nowacki
// Copyright (c) 2026 Dorian Nowacki
//C00288613
//21-09-2026
//////////////////////////////////////////////////////////////////////////////////

// CLASSMATES I WORKED WITH:
// Sean McGrath

package main

import (
	"fmt"
	"sync"
	"time"
)

// semaphore limits the number of tasks that can hold a slot at once.
type semaphore struct {
	slots chan struct{}
}

// newSemaphore creates a channel-backed semaphore with the given capacity.
func newSemaphore(limit int) semaphore {
	return semaphore{slots: make(chan struct{}, limit)}
}

// Acquire claims a slot, blocking until a slot is available.
func (s semaphore) Acquire() {
	s.slots <- struct{}{}
}

// Release frees a slot for another worker.
func (s semaphore) Release() {
	<-s.slots
}

// main starts twenty tasks with a shared five-slot semaphore and waits for them to finish.
func main() {
	sem := newSemaphore(5)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		// Run one task while holding a semaphore slot.
		go func(i int) {
			defer wg.Done()
			sem.Acquire()
			defer sem.Release()

			// Simulate a task
			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}

/* Example output:
Running task 0
Running task 2
Running task 1
Running task 10
Running task 19
Running task 3
Running task 4
Running task 5
Running task 6
Running task 7
Running task 8
Running task 9
Running task 14
Running task 15
Running task 11
Running task 12
Running task 16
Running task 17
Running task 13
Running task 18
*/
