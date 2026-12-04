//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Dorian Nowacki (C00288613)
// Description: Reusable barrier with an atomic arrival count and two channels.
//--------------------------------------------

// CLASSMATES I WORKED WITH:
// Sean McGrath

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// A reusable barrier has one gate for arrivals and another for departures.
// Each open gate holds a single token that the workers pass along.
type barrier struct {
	total  int32
	count  atomic.Int32
	arrive chan struct{}
	leave  chan struct{}
}

// newBarrier creates a reusable barrier that expects total workers in each round.
func newBarrier(total int32) *barrier {
	b := &barrier{
		total:  total,
		arrive: make(chan struct{}, 1),
		leave:  make(chan struct{}, 1),
	}
	b.leave <- struct{}{}
	return b
}

// wait blocks until all workers arrive and resets the two gates before they leave.
func (b *barrier) wait() {
	// The last arrival closes the departure gate and opens the arrival gate.
	if b.count.Add(1) == b.total {
		<-b.leave
		b.arrive <- struct{}{}
	}
	<-b.arrive
	b.arrive <- struct{}{}

	// Once everyone has passed the first gate, reset it before releasing
	// departures. This prevents a worker from using last round's token.
	if b.count.Add(-1) == 0 {
		<-b.arrive
		b.leave <- struct{}{}
	}
	<-b.leave
	b.leave <- struct{}{}
}

// doStuff runs Part A and Part B around the same barrier in each round.
func doStuff(worker, rounds int, b *barrier, wg *sync.WaitGroup) {
	defer wg.Done()
	for round := 1; round <= rounds; round++ {
		fmt.Printf("Round %d: Part A %d\n", round, worker)
		b.wait()
		fmt.Printf("Round %d: Part B %d\n", round, worker)
	}
}

// main starts ten workers and waits for them to complete three rounds.
func main() {
	const totalRoutines = 10
	const rounds = 3

	b := newBarrier(totalRoutines)
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	for worker := range totalRoutines {
		go doStuff(worker, rounds, b, &wg)
	}
	wg.Wait()
}
