package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	startTime := time.Now()

	for i := range 5 {
		wg.Go(func() {
			worker(i)
		})
	}

	wg.Wait()
	elapsed := time.Since(startTime)

	fmt.Printf("Amount of time: %v \n", elapsed)
}

func worker(id int) {
	fmt.Printf("Worker %d started\n", id)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Worker %d finished\n", id)
}
