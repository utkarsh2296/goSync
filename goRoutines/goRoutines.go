package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type Order struct {
	id     int
	status string
	mt     sync.Mutex
}

var (
	totalUpdates int
	updateMutex  sync.Mutex
)

func main() {
	var wg sync.WaitGroup
	var wg2 sync.WaitGroup

	orders := generateOrder(10)
	wg.Add(3)

	//go func() {
	//	defer wg.Done()
	//	processOrders(orders)
	//}()

	for i := 0; i < 3; i++ {
		go func() {
			defer wg.Done()
			for _, oder := range orders { // oder in ra
				wg2.Add(1)
				go func(order *Order) {
					defer wg2.Done()
					updateStatus(order)
				}(oder)
			}
		}()
	}
	wg.Wait()
	wg2.Wait()

	reportOrders(orders)
	fmt.Println("DONE")
	fmt.Println("total updates", totalUpdates)
}

func generateOrder(count int) []*Order {
	order := make([]*Order, count)
	for i := 0; i < count; i++ {
		order[i] = &Order{id: i + 1, status: "pending"}
	}
	return order
}

func processOrders(orders []*Order) {
	for _, o := range orders {
		time.Sleep(time.Duration(rand.IntN(500)) * time.Millisecond)
		println("processing order", o.id, o.status)
	}
}

func updateStatus(order *Order) {
	order.mt.Lock()
	time.Sleep(time.Duration(rand.IntN(300)) * time.Millisecond)
	status := []string{"Shipped", "processed", "Delivered"}[rand.IntN(3)]
	order.status = status
	fmt.Println("updated order", order.id, order.status)
	order.mt.Unlock()

	updateMutex.Lock()
	defer updateMutex.Unlock()
	cu := totalUpdates
	time.Sleep(5 * time.Millisecond)
	totalUpdates = cu + 1
}

func reportOrders(order []*Order) {
	fmt.Println("------------ Report Orders ------------------")
	for _, o := range order {
		fmt.Println("order", o.id, o.status)
	}
	fmt.Println("----------------------------")
}

/*
	Ordering: first wait for all workers (wg.Wait()), then for all updates (wg2.Wait()).
	Why this?
	ChatGPT said:

	Excellent question 👍 — you caught something subtle about ordering wg.Wait() vs wg2.Wait().

	Let’s break it down carefully.

	🔎 What’s Going On?

	You actually have two different wait groups:

	wg → counts the worker goroutines (the ones looping over orders).

	wg2 → counts the updateStatus goroutines (the per-order updates).

	Now, let’s say you do:

	wg2.Wait()
	wg.Wait()


	This means:

	The main goroutine will block waiting for all updates to finish, but…

	If the workers are still spawning new updateStatus goroutines (adding to wg2) after you called wg2.Wait(), you’ll have a mismatch — the wait might end too early, or even deadlock (if adds happen after wait starts).

	⚠️ In Go, you should never call wg.Add concurrently with wg.Wait — it’s undefined behavior.

	✅ Correct Ordering

	That’s why the safe sequence is:

	Wait for all workers (wg.Wait())
	→ ensures no more calls to wg2.Add(1) will happen (workers are done spawning update goroutines).

	Wait for all updates (wg2.Wait())
	→ ensures all the goroutines spawned by workers are finished.

	wg.Wait()   // workers finished generating update goroutines
	wg2.Wait()  // all update goroutines finished
*/
