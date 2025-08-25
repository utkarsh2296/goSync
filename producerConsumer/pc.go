package main

import (
	"math/rand/v2"
	"sync"
	"time"
)

const threads = 2

var mu sync.Mutex
var jobs = make([]int, 10)
var count = 0

func main() {
	for i := range threads {
		if i%2 == 0 {
			go producer()
		} else {
			go consumer()
		}
	}
	time.Sleep(10 * time.Second)
}

// producer produces jobs for the consumer
func producer() {
	for {
		mu.Lock()
		x := rand.IntN(10)
		if count < 9 {
			jobs[count] = x
			println("Added Job:", x, count)
			count++
		} else {
			println("Skipped Job:", x)
		}
		mu.Unlock()
	}
}

// consumer consumes jobs from the producer
func consumer() {
	for {
		y := -1
		mu.Lock()
		if count > 0 {
			y = jobs[count]
			count--
		}
		println("Processing Job:", y, count)
		mu.Unlock()
	}
}

/*
PS C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo\producerConsumer> go run .\pc.go
	Added Job: 2
	Processing Job: 2
	Processing Job: 2
	Added Job: 4
	panic: runtime error: index out of range [-1] // => Consumption faster than production

	Goroutine 6 [running]:
	main.consumer()
			C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc.go:37 +0x6e
	created by main.main in goroutine 1
			C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc.go:18 +0x4b
	exit status 2

	* Cause:
		- Consumption is faster than production
	* Possible Solutions:
		- Mutex on count, so only one thread can modify the count, and only one thread can consume the updates

	O/P - After adding a sync mutex on the count:
	case 1: PS C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo\producerConsumer> go run .\pc.go
			panic: runtime error: index out of range [0] with length 0 // => Consumer consuming on an empty job list

			Goroutine 6 [running]:
			main.consumer()
					C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc.go:42 +0xea
			created by main.main in goroutine 1
					C:/Users/Utkarsh_Dubey/GolandProjects/AllAboutGo/producerConsumer/pc.go:20 +0x4b
			exit status 2
	case 2: PS C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo\producerConsumer> go run .\pc.go
			Added Job: 3 0
			Added Job: 6 1
			Added Job: 6 2
			Added Job: 7 3
			Processing Job: 0 3
			Added Job: 5 3
			Added Job: 2 4
			Added Job: 4 5
			Added Job: 4 6
			Added Job: 0 7
			Added Job: 2 8
			Added Job: 8 9
			panic: runtime error: index out of range [10] with length 10 => Producer pushing on a full Queue

	* Cause:
		- The mutex allows the update of count to be in sequential manner. Giving some relief over the earlier issue.
		- But what if Consumer always gets the lock before the Producer? => Consumer works on an empty Job Q
		- Or, what if Producer always gets the lock before the Consumer? => Producer works on a full Job Q
		- So, it is holding on an empty job list And Fails
	* Possible Solution:
		- Add a check for the count
		- In consumer, count should be >= 0 to read a job
		- In producer, count should be <= 9 to add a job
	O/P After adding a check for the count:
		Skipped Job: 3
		Skipped Job: 2
		Skipped Job: 9
		Skipped Job: 7
		Skipped Job: 2
		Processing Job: 0 8
		Processing Job: 6 7
		Processing Job: 5 6
		Processing Job: 4 5
		Processing Job: 0 4
		Processing Job: 9 3
		Processing Job: 6 2
		Processing Job: 9 1
		Processing Job: 7 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Added Job: 5 0
		Added Job: 6 1
		Added Job: 4 2
		Added Job: 9 3
		Added Job: 6 4
		Added Job: 3 5
		Added Job: 8 6
		Added Job: 2 7
		Added Job: 0 8
		Skipped Job: 6
		Skipped Job: 7
		Skipped Job: 4
		Skipped Job: 0
		Skipped Job: 9
		Skipped Job: 2
		Skipped Job: 7
		Skipped Job: 1
		Skipped Job: 1
		Skipped Job: 0
		Skipped Job: 0
		Skipped Job: 3
		Skipped Job: 1
		Skipped Job: 1
		Skipped Job: 3
		Skipped Job: 9
		Skipped Job: 3
		Skipped Job: 4
		Skipped Job: 6
		Skipped Job: 9
		Skipped Job: 4
		Skipped Job: 4
		Skipped Job: 5
		Skipped Job: 1
		Skipped Job: 5
		Skipped Job: 3
		Skipped Job: 3
		Skipped Job: 2
		Skipped Job: 5
		Skipped Job: 1
		Processing Job: 0 8
		Processing Job: 5 7
		Processing Job: 9 6
		Processing Job: 1 5
		Processing Job: 0 4
		Processing Job: 2 3
		Processing Job: 0 2
		Processing Job: 9 1
		Processing Job: 7 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Skipped Job: 8
		Skipped Job: 2
		Skipped Job: 1
		Skipped Job: 2
		Skipped Job: 2
		Skipped Job: 8
		Skipped Job: 2
		Skipped Job: 9
		Added Job: 5 0
		Added Job: 5 1
		Added Job: 6 2
		Added Job: 4 3
		Added Job: 1 4
		Processing Job: 0 4
		Processing Job: 1 3
		Processing Job: 4 2
		Processing Job: 6 1
		Processing Job: 5 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
		Processing Job: -1 0
	* Analysis:
		- It works.
		- But most of the time the consumer is waiting for the Job.
		- And it is wasting the CPU resources being idol.
		- The Producers ignore a request when the Queue is full -> what if the req was very imp?
	* Solution
		- Use semaphores/ buffered chan to solve wasting resources.
		- Consumer waits on the channel for an empty slot.
		- Producer waits on the channel for a job in queue.
		- if the cond is not met, it will wait on the channel.
*/
