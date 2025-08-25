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

//func main() {
//	var wg sync.WaitGroup
//	wg.Add(2)
//	orderChannel := make(chan *Order)
//
//	go func() {
//		defer wg.Done()
//		for _, order := range generateOrder(10) {
//			orderChannel <- order
//		}
//		close(orderChannel)
//		fmt.Println("done generating orders")
//	}()
//
//	go processOrders(orderChannel, &wg)
//	//for i := 0; i < 3; i++ {
//	//	go func() {
//	//		defer wg.Done()
//	//		for _, oder := range orders { // oder in ra
//	//			wg2.Add(1)
//	//			go func(order *Order) {
//	//				defer wg2.Done()
//	//				updateStatus(order)
//	//			}(oder)
//	//		}
//	//	}()
//	//}
//	wg.Wait()
//	fmt.Println("DONE")
//}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	orderChannel := make(chan *Order, 10)
	proccessdChan := make(chan *Order, 10)

	go func() {
		defer wg.Done()
		for _, order := range generateOrder(10) {
			orderChannel <- order
		}
		close(orderChannel)
		fmt.Println("done generating orders")
	}()

	go processOrders(orderChannel, proccessdChan, &wg)
	go updateStatus(proccessdChan, &wg)
	wg.Wait()
	fmt.Println("DONE")
}

func generateOrder(count int) []*Order {
	order := make([]*Order, count)
	for i := 0; i < count; i++ {
		order[i] = &Order{id: i + 1, status: "pending"}
	}
	return order
}

func processOrders(orderChan <-chan *Order, proccessedChan chan<- *Order, wg *sync.WaitGroup) {
	defer func() {
		wg.Done()
		close(proccessedChan)
	}()

	for order := range orderChan {
		order.mt.Lock()
		time.Sleep(time.Duration(rand.IntN(500)) * time.Millisecond)
		println("processing order", order.id)
		order.status = "processed"
		proccessedChan <- order
		order.mt.Unlock()
	}
}

func updateStatus(inChan <-chan *Order, wg *sync.WaitGroup) {
	defer wg.Done()
	for order := range inChan {
		order.mt.Lock()
		time.Sleep(time.Duration(rand.IntN(300)) * time.Millisecond)
		status := []string{"Shipped", "Delivered"}[rand.IntN(2)]
		order.status = status
		fmt.Println("updated order", order.id, order.status)
		order.mt.Unlock()
	}
}

/*
	done generating orders
	processing order 1
	updated order 1 Shipped
	processing order 2
	updated order 2 Delivered
	processing order 3
	updated order 3 Delivered
	processing order 4
	updated order 4 Shipped
	processing order 5
	updated order 5 Delivered
	processing order 6
	updated order 6 Shipped
	processing order 7
	processing order 8
	updated order 7 Delivered
	processing order 9
	updated order 8 Delivered
	processing order 10
	updated order 9 Delivered
	updated order 10 Shipped
	DONE
*/
