package main

import (
	"testing"
	"time"
)

// TestReaderGroupKeepsWriterOutUntilLastReaderLeaves checks that two readers
// can share access and that the group holds the resource until the last exit.
func TestReaderGroupKeepsWriterOutUntilLastReaderLeaves(t *testing.T) {
	var shared readerWriter
	if got := shared.beginRead(); got != 1 {
		t.Errorf("first reader saw %d active readers, want 1", got)
	}

	secondEntered := make(chan int, 1)
	releaseSecond := make(chan struct{})
	secondDone := make(chan struct{})
	go func() {
		secondEntered <- shared.beginRead()
		<-releaseSecond
		shared.endRead()
		close(secondDone)
	}()

	select {
	case got := <-secondEntered:
		if got != 2 {
			t.Errorf("second reader saw %d active readers, want 2", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second reader could not enter while the first was reading")
	}

	shared.endRead()
	if shared.wMutex.TryLock() {
		shared.wMutex.Unlock()
		t.Error("a writer could enter while the second reader was still active")
	}

	close(releaseSecond)
	select {
	case <-secondDone:
	case <-time.After(5 * time.Second):
		t.Fatal("second reader did not finish")
	}

	if !shared.wMutex.TryLock() {
		t.Fatal("last reader did not release the resource")
	}
	shared.wMutex.Unlock()
}

// TestActiveWriterBlocksReadersAndOtherWriters checks that both a reader
// and another writer wait while an active writer holds the resource.
func TestActiveWriterBlocksReadersAndOtherWriters(t *testing.T) {
	var shared readerWriter
	shared.wMutex.Lock()
	shared.value = 41

	readerStarted := make(chan struct{})
	readerDone := make(chan struct{})
	go func() {
		close(readerStarted)
		shared.beginRead()
		if got := shared.value; got != 41 && got != 42 {
			t.Errorf("reader saw %d, want the value before or after the second write", got)
		}
		shared.endRead()
		close(readerDone)
	}()

	writerStarted := make(chan struct{})
	writerDone := make(chan struct{})
	go func() {
		close(writerStarted)
		shared.write(1)
		close(writerDone)
	}()

	<-readerStarted
	<-writerStarted
	select {
	case <-readerDone:
		t.Error("reader finished while a writer had exclusive access")
	case <-writerDone:
		t.Error("second writer finished while another writer had exclusive access")
	case <-time.After(20 * time.Millisecond):
	}

	shared.wMutex.Unlock()

	select {
	case <-readerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("reader did not finish after the writer left")
	}
	select {
	case <-writerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("second writer did not finish after the first writer left")
	}

	if got := shared.value; got != 42 {
		t.Errorf("final value is %d, want 42", got)
	}
}
