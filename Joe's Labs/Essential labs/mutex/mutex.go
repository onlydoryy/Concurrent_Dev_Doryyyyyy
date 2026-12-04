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
)

// Global variables shared between functions --A BAD IDEA
var wg sync.WaitGroup
var total int64

// adds increments the shared counter n times, using the mutex to protect each update.
func adds(n int, theLock *sync.Mutex) bool {
	for i := 0; i < n; i++ {
		theLock.Lock()
		total++
		theLock.Unlock()
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

// main runs ten workers with one shared mutex and prints the counter after they finish.
func main() {

	//theLock will be passed by reference between go routines
	//better than using a global variable
	var theLock sync.Mutex

	total = 0
	//the waitgroup is used as a barrier
	// init it to number of go routines
	wg.Add(10)

	//for loop using range option
	for i := range 10 {
		//starting
		fmt.Println(i)
		go adds(1000, &theLock)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total)
}

/* Output:
0
1
2
3
4
5
6
7
8
9
10000
*/
