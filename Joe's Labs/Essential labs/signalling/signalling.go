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

//Global variables shared between functions --A BAD IDEA

// main runs two goroutines that synchronise on an unbuffered channel.
func main() {
	var wg sync.WaitGroup
	barrier := make(chan bool)

	// doStuffOne finishes Part A and sends a signal before starting Part B.
	doStuffOne := func() bool {
		fmt.Println("StuffOne - Part A")
		//wait here
		barrier <- true
		fmt.Println("StuffOne - PartB")
		wg.Done()
		return true
	}
	// doStuffTwo finishes its own Part A and waits for the signal before starting Part B.
	doStuffTwo := func() bool {
		time.Sleep(time.Second * 5)
		fmt.Println("StuffTwo - Part A")
		//wait here

		<-barrier
		fmt.Println("StuffTwo - PartB")
		wg.Done()
		return true
	}
	wg.Add(2)
	go doStuffOne()
	go doStuffTwo()
	wg.Wait() // Wait for both goroutines to finish.

}

/* Example output (the Part B order can vary):
StuffOne - Part A
StuffTwo - Part A
StuffTwo - PartB
StuffOne - PartB
*/
