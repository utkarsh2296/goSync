package main

import (
	"fmt"
	"time"
)

// A function that takes another function as a parameter
func processData(data string, callback func(string)) {
	fmt.Println("Processing:", data)
	// After processing, call the callback
	callback(data)
}
func add(num int) {
	fmt.Println("Adding", num+num)
}

func multiply(num int) {
	fmt.Println("Multiplying", num*num)
}

func operation(operation string, num int) {
	switch operation {
	case "add":
		fmt.Println("Adding", num+num)
	case "multiply":
		fmt.Println("Multiplying", num*num)
	}
}

func waitForEvent(num int, perform func(num int), done <-chan struct{}) {
	<-done
	go perform(num)
}

func main() {
	// Define the callback function
	myCallback := func(result string) {
		fmt.Println("Callback received:", result)
	}
	// Pass the callback to processData
	processData("Hello Go", myCallback)

	// create a chan to lock the go routines
	done := make(chan struct{})
	/*
		done := make(chan struct{}, 2)
	*/
	go waitForEvent(5, add, done)
	go waitForEvent(5, multiply, done)
	time.Sleep(1 * time.Second)
	fmt.Println("Triggering events...")
	// closing the done chan will unlock the go routines, it is a broadcast.
	close(done)
	/*
		// we can use the buffered chan, size is 2, and go routines are 2, each go routine will lock the chan
		// and once the value is received it will unlock the chan,
			done <- struct{}{}
			done <- struct{}{}
	*/
	time.Sleep(1 * time.Second)
}

/*
	Processing: Hello Go
	Callback received: Hello Go
	Triggering events...
	Multiplying 25
	Adding 10

*/
