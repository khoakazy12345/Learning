package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	startTime := time.Now()
	counter := 0
	var wg sync.WaitGroup
	var mut sync.RWMutex

	for range 100 {
		wg.Go(func() {
			for range 100000 {
				mut.Lock()
				counter++
				mut.Unlock()
			}
		})
	}

	wg.Wait()
	elapsed := time.Since(startTime).Round(time.Millisecond)

	fmt.Printf("Counter Result: %d, Elapsed Time: %v\n", counter, elapsed)
}

// func main() {
//   startTime := time.Now()
// 	var counter atomic.Int64
// 	var wg sync.WaitGroup

// 	for range 100 {
// 		wg.Go(func() {
// 			for range 100000 {
// 				counter.Add(1)
// 			}
// 		})
// 	}

// 	wg.Wait()
//   elapsed := time.Since(startTime).Round(time.Millisecond)

// 	fmt.Printf("Counter Result: %d, Elapsed Time: %v\n", counter.Load(), elapsed)
// }
