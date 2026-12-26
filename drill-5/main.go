package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	stopChn := time.After(1 * time.Second)
	eventChn := make(chan int)
	doneChn := make(chan int)

	go func() {
		indexTicker := time.NewTicker(250 * time.Millisecond)
		defer indexTicker.Stop()

		for {
			<-indexTicker.C
			select {
			case eventChn <- 1:
			case <-doneChn:
				// no need to close eventChn because no one needs to know it's finished
				return
			}
		}
	}()

	eventCount := 0

	for {
		select {
		case <-stopChn:
			// close instead of sending a value to the channel so we are not blocked waiting for the receiver
			close(doneChn)
			fmt.Println("Done")
			return
		case <-eventChn:
			fmt.Printf("Current Index: %d\n", eventCount)
			eventCount++
		case t := <-ticker.C:
			fmt.Printf("Current Time: %v\n", t)
			fmt.Printf("Current Event Count: %d\n", eventCount)
		}
	}
}
