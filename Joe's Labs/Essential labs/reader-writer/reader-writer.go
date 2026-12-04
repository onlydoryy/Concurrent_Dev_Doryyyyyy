// Readers–Writers Problem
// Dorian Nowacki (C00288613)
// Copyright (c) 2026 Dorian Nowacki
//
// Implements the two-mutex reader-preference algorithm used in class.
package main

import (
	"fmt"
	"sync"
	"time"
)

type readerWriter struct {
	rMutex  sync.Mutex // Protects the reader count.
	wMutex  sync.Mutex // Held by one writer or by the entire group of readers.
	readers int
	value   int
}

func (rw *readerWriter) beginRead() int {
	rw.rMutex.Lock()
	defer rw.rMutex.Unlock()

	// The first reader takes the resource lock for the whole group.
	if rw.readers == 0 {
		rw.wMutex.Lock()
	}
	rw.readers++
	return rw.readers
}

func (rw *readerWriter) endRead() {
	rw.rMutex.Lock()
	defer rw.rMutex.Unlock()

	rw.readers--
	if rw.readers == 0 {
		// In Go, the last reader can release the mutex taken by the first.
		rw.wMutex.Unlock()
	}
}

func (rw *readerWriter) read(id int) {
	active := rw.beginRead()
	defer rw.endRead()

	// The count mutex has been released, so other readers can read alongside us.
	fmt.Printf("Reader %d read %d (%d active readers on entry)\n", id, rw.value, active)
	time.Sleep(40 * time.Millisecond) // Simulate time spent reading.
}

func (rw *readerWriter) write(id int) {
	rw.wMutex.Lock()
	defer rw.wMutex.Unlock()

	// A writer has exclusive access to the shared value.
	rw.value++
	fmt.Printf("Writer %d updated the value to %d\n", id, rw.value)
}

func main() {
	const readerCount = 5
	const writerCount = 3

	var shared readerWriter
	var wg sync.WaitGroup

	wg.Add(readerCount + writerCount)
	for i := range readerCount {
		go func(id int) {
			defer wg.Done()
			shared.read(id)
		}(i + 1)
	}
	for i := range writerCount {
		go func(id int) {
			defer wg.Done()
			shared.write(id)
		}(i + 1)
	}

	wg.Wait()
	fmt.Printf("Final value: %d\n", shared.value)
}
