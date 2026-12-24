package main

import (
	"fmt"
	"sync"
)

func main() {
	channel := genNums(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squareChannel := sqNums(channel)

	sum := 0
	for v := range squareChannel {
		sum += v
	}

	fmt.Println(sum)
}

func genNums(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, i := range nums {
			out <- i
		}
		close(out)
	}()

	return out
}

func sqNums(in <-chan int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup

	for range 3 {
		wg.Go(func() {
			for i := range in {
				out <- (i * i)
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
