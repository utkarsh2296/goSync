package main

import (
	"math/rand/v2"
	"sync"
	"time"
)

var mu2 sync.Mutex
var count2 = 0
var jobChannel = make(chan int, 10)
var moreThreads = 10

func main() {
	for i := 0; i < moreThreads; i++ {
		if i > 2 {
			go producer1()
		} else {
			go consumer1()
		}
	}
	time.Sleep(20 * time.Second)
}

// producer produces jobs for the consumer
func producer1() {
	for {

		x := rand.IntN(10)
		mu2.Lock()
		jobChannel <- x
		println("Added Job:", x, count2)
		count2++
		mu2.Unlock()
	}
}

// consumer consumes jobs from the producer
func consumer1() {
	for {
		mu2.Lock()
		y := <-jobChannel
		count2--
		println("Processing Job:", y, count2)
		mu2.Unlock()
	}
}

/*
	O/P:
		Added Job: 3 0
		Added Job: 9 1
		Added Job: 0 2
		Added Job: 4 3
		Processing Job: 3 3
		Processing Job: 9 2
		Processing Job: 0 1
		Added Job: 9 1
		Added Job: 4 2
		Added Job: 9 3
		Added Job: 1 4
		Added Job: 6 5
		Added Job: 5 6
		Added Job: 7 7
		Processing Job: 4 7
		Processing Job: 9 6
		Processing Job: 4 5
		Added Job: 6 5
		Added Job: 9 6
		Added Job: 2 7
		Added Job: 6 8
		Added Job: 9 9 => Buffer full

	* Analysis:
	- Unnecessary blocking around channel operations
	- Go channels are already concurrency-safe.
	- By holding mu2 while doing <-jobChannel (which might block until a producer sends),
	  you block all other goroutines from touching count2.
	- This means if one consumer is waiting on a job, no producer can increment count2 until the channel unblocks.
	- That can cause slowdown or even appear like a “pause” in activity.

	Example bad scenario:
		mu2.Lock()
		y := <-jobChannel // blocks until producer sends
		// during this time, no other producer/consumer can acquire mu2
		→ All producer's stall even though they could push into the channel.

	*Deadlock* risk (in more complex setups)
		If all consumers are waiting inside <-jobChannel while holding the lock,
		and producers can’t acquire the lock to send, you could deadlock.

	With your code, this won’t happen right away because producers use
	jobChannel <- x (which may block if the channel is full), but they also need mu2.
	=> So a full buffer + waiting consumers could lock up.
	Example:
		mu2.Lock() // producers acquired the mutex, now no consumer can acquire mu2
		jobChannel <- x // and since the buffer is full, it cannot push and hold on the chan.
*/
