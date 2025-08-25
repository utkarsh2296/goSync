package main

import (
	"math/rand/v2"
	"sync"
)

var queue = make(chan int, 10)
var wg_c sync.WaitGroup
var wg_p sync.WaitGroup

func main() {

	for i := 0; i < 10; i++ {
		if i > 2 {
			wg_p.Add(1)
			go producers(&wg_p)
		} else {
			wg_c.Add(1)
			go consumers(&wg_c)
		}
	}

	//time.Sleep(5 * time.Second)
	// close(queue)
	/* Closing the channel will send the producer a PANIC
	 	closing ideally should be done by the producer.
		Added Job: 2
		panic: send on closed channel

	Goroutine 10 [running]:
		main.producers(0x0?)
				C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc_chan.go:33 +0x6a
		created by main.main in goroutine 1
				C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc_chan.go:17 +0x6d
		exit status 2
	*/
	wg_p.Wait()  // wait till all producers are done
	close(queue) // close the channel, as all the jobs are done
	wg_c.Wait()  // wait for all the consumers to finish
}

// producer produces jobs for the consumer
func producers(wg *sync.WaitGroup) {
	defer wg.Done()
	count := 0
	for count < 2 {
		x := rand.IntN(10)
		queue <- x
		println("Added Job:", x)
		count++
	}
}

// consumer consumes jobs from the producer
func consumers(wg *sync.WaitGroup) {
	defer wg.Done()
	/*
			for {

				y := <-queue
				println("Processing Job:", y)
			}
			* Analysis:
				- This loop never exits.
				- After all producers finish and queue is closed, the consumer goroutines keep looping.
				- When the channel is closed:
					- A receive (<-queue) still works until the channel is empty.
					- Once the buffer is drained, the receive gives the zero value (0 for int) forever.
					- Your consumers will then spin infinitely, processing fake 0 jobs.
					- Because they never return, your wg_c.Wait() will block forever.
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					Processing Job: 0
					...... infinite loop

		* Solution:
			- Use for range queue
			- Consumers keep working while there are jobs.
			- When producers finish and close(queue) is called, all consumers exit gracefully.
			- Each consumer calls wg.Done(), so wg_c.Wait() unblocks.
	*/

	for y := range queue {
		println("Processing Job:", y)
	}
	/*
		* O/P: After adding range
		Added Job: 0
		Added Job: 8
		Added Job: 9
		Added Job: 3
		Added Job: 1
		Added Job: 4
		Added Job: 6
		Added Job: 0
		Added Job: 6
		Added Job: 7
		Processing Job: 8
		Processing Job: 3
		Processing Job: 9
		Processing Job: 3
		Processing Job: 6
		Processing Job: 6
		Processing Job: 1
		Processing Job: 4
		Processing Job: 0
		Processing Job: 7
		Added Job: 2
		Added Job: 8
		Processing Job: 8
		Processing Job: 2
		Added Job: 3
		Added Job: 2
		Processing Job: 2
		Processing Job: 0

		* Analysis:
		- Each producer creates 2 jobs and calls wg_p.Done()
		- Once all the producers are done, wg_p.Wait() unblocks
		- closes the channel, and then all the consumers exit when the buffer is empty, wg_c.Wait() unblocks
		- Clean complete of the program.
	*/
}

/*
	O/P: go run pc_chan.go
	Added Job: 2
	Added Job: 8
	Added Job: 6
	Added Job: 4
	Added Job: 1
	Added Job: 4
	Added Job: 8
	Added Job: 1
	Added Job: 4
	Added Job: 7
	Added Job: 8
	Added Job: 5
	Added Job: 0
	Added Job: 4
	Added Job: 9
	Processing Job: 6
	Processing Job: 4
	Processing Job: 1
	Processing Job: 4
	Processing Job: 8
	Processing Job: 1
	Processing Job: 4
	Processing Job: 7
	Processing Job: 8
	Processing Job: 5
	Processing Job: 0
	Processing Job: 6
	Processing Job: 7
	Processing Job: 1

	* Analysis:
	- wg waits for all the go routines to finish
	- since the channels are never closed and producer/Consumer is in infinite loops of doing work, the program never exits.
	- We can add a close on the channels to make the goroutine stop and exit, triggering the wg.Done()


*/
