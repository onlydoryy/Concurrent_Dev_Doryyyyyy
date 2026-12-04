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
	"sync/atomic"
)

// Global variables shared between functions --A BAD IDEA
var wg sync.WaitGroup

// addsAtomic increments the shared counter n times with atomic operations and signals completion.
func addsAtomic(n int, total *atomic.Int64) bool {
	for i := 0; i < n; i++ {
		total.Add(1)
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

// main runs ten workers and prints the final atomic counter after they finish.
func main() {

	var total atomic.Int64

	//for loop using range option
	for i := range 10 {
		//the waitgroup is used as a barrier
		// init it to number of go routines
		wg.Add(1)
		fmt.Println("go Routine ", i)
		go addsAtomic(1000, &total)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total.Load())

}

/* Output:
go Routine  0
go Routine  1
go Routine  2
go Routine  3
go Routine  4
go Routine  5
go Routine  6
go Routine  7
go Routine  8
go Routine  9
10000
*/
