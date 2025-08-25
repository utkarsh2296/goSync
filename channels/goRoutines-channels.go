package main

//
//import (
//	"fmt"
//	"math/rand/v2"
//	"sync"
//	"time"
//)
//
//type Order struct {
//	id     int
//	status string
//	mt     sync.Mutex
//}
//
//var (
//	totalUpdates int
//	updateMutex  sync.Mutex
//)
//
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
//
//func generateOrder(count int) []*Order {
//	order := make([]*Order, count)
//	for i := 0; i < count; i++ {
//		order[i] = &Order{id: i + 1, status: "pending"}
//	}
//	return order
//}
//
//func processOrders(orderChan <-chan *Order, wg *sync.WaitGroup) {
//	defer wg.Done()
//	for order := range orderChan {
//		time.Sleep(time.Duration(rand.IntN(500)) * time.Millisecond)
//		println("processing order", order.id)
//
//	}
//}
//
//func updateStatus(order *Order) {
//	order.mt.Lock()
//	time.Sleep(time.Duration(rand.IntN(300)) * time.Millisecond)
//	status := []string{"Shipped", "processed", "Delivered"}[rand.IntN(3)]
//	order.status = status
//	fmt.Println("updated order", order.id, order.status)
//	order.mt.Unlock()
//
//	updateMutex.Lock()
//	defer updateMutex.Unlock()
//	cu := totalUpdates
//	time.Sleep(5 * time.Millisecond)
//	totalUpdates = cu + 1
//}
//
//func reportOrders(order []*Order) {
//	fmt.Println("------------ Report Orders ------------------")
//	for _, o := range order {
//		fmt.Println("order", o.id, o.status)
//	}
//	fmt.Println("----------------------------")
//}
