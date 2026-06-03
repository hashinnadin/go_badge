package main

import (
	"fmt"
	"sync"
)

func main() {
	var balance int

	var wg sync.WaitGroup
	var mu sync.Mutex
	ch := make(chan string)

	for i := 0; i < 10000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			balance += 10
			mu.Unlock()
		}()

	}
	wg.Wait()
	fmt.Println(balance)
}
