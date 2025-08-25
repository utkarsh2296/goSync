package main

import (
	"fmt"
	"sync"
	"time"
)

type Shared struct {
	num int
	mu  sync.Mutex
}

func (s *Shared) add2() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.num += s.num
	fmt.Println("updated with Adding", s.num)
}

func (s *Shared) multiply2() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.num *= s.num
	fmt.Println("updated with Multiplying", s.num)
}

func waitForEvent2(perform func(), done <-chan struct{}) {
	<-done
	go perform()
}

func main() {
	var mem Shared
	done := make(chan struct{}, 2)
	mem.num = 10
	go waitForEvent2(mem.add2, done)
	go waitForEvent2(mem.multiply2, done)
	// go waitForEvent2(mem.multiply2, done)
	time.Sleep(1 * time.Second)

	fmt.Println("Triggering events...for num:", mem.num)
	// we can use the buffered chan, size is 2, and go routines are 2, each go routine will lock the chan
	// and once the value is received it will unlock the chan,
	done <- struct{}{}
	done <- struct{}{}
	time.Sleep(1 * time.Second)
}

/*
	C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo>go run callback-2.go
	Triggering events...for num: 10
	updated with Adding 20
	updated with Multiplying 400

	C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo>go run callback-2.go
	Triggering events...for num: 10
	updated with Multiplying 100
	updated with Adding 200

*/

/*
	C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo>go run callback-2.go
	Triggering events...for num: 10
	updated with Multiplying 100
	updated with Multiplying 10000
*/
