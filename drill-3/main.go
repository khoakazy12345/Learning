package main

import (
	"fmt"
	"sync"
	"time"
)

// I wrote this on Christmas Day so all of this is Christmas theme
func main() {
	chn := make(chan int, 3)

	var elfLeader sync.WaitGroup
	startTime := time.Now()

	// since the channel is buffered with 3 slots, only 3 elf workers can run at a time
	for i := range 10 {
		// elf leader does this:
		// 1. mark a slot as busy
		// 2. send the elf worker to work
		// 3. elf worker marks itself as done to free the slot for the next elf
		chn <- 1
		elfLeader.Go(func() {
			defer func() {
				<-chn
			}()
			elfWorker(i, startTime)
		})
	}

	elfLeader.Wait()
	elapsed := time.Since(startTime).Round(time.Millisecond)

	fmt.Printf("Amount of time taken: %v \n", elapsed)
}

func elfWorker(id int, startTime time.Time) {
	fmt.Printf("Elf worker %d started at %v\n", id, time.Since(startTime).Round(time.Millisecond))
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("Elf worker %d finished at %v\n", id, time.Since(startTime).Round(time.Millisecond))
}
