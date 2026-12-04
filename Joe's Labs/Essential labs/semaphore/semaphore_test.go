package main

import (
	"testing"
	"time"
)

// TestSemaphoreBlocksUntilSlotReleased checks that a sixth task waits for one
// of the five occupied slots and that all slots can be returned.
func TestSemaphoreBlocksUntilSlotReleased(t *testing.T) {
	const capacity = 5
	sem := newSemaphore(capacity)
	for range capacity {
		sem.Acquire()
	}

	started := make(chan struct{})
	acquired := make(chan struct{})
	released := make(chan struct{})
	go func() {
		close(started)
		sem.Acquire()
		close(acquired)
		sem.Release()
		close(released)
	}()

	<-started
	select {
	case <-acquired:
		t.Error("sixth task acquired a slot before any task released one")
	case <-time.After(20 * time.Millisecond):
	}

	sem.Release()
	select {
	case <-released:
	case <-time.After(5 * time.Second):
		t.Fatal("sixth task did not acquire and return the freed slot")
	}

	for range capacity - 1 {
		sem.Release()
	}
	if got := len(sem.slots); got != 0 {
		t.Errorf("after all releases, %d slots are still occupied", got)
	}
}
