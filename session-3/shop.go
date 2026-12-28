package main

import (
	"flag"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

type Item struct {
	stock int
	lock  sync.Mutex
}

type Shop struct {
	stock int
	lock  sync.Mutex
	items []Item
	hot   bool
}

func (item *Item) makeDBCall() {
	time.Sleep(1 * time.Millisecond)
}

func (shop *Shop) makeDBCall() {
	time.Sleep(1 * time.Millisecond)
}

func (shop *Shop) Buy() bool {
	if shop.stock <= 0 {
		return false
	}

	shop.makeDBCall()
	shop.stock = shop.stock - 1
	return true
}

func (shop *Shop) BuyGlobal() bool {
	shop.lock.Lock()
	defer shop.lock.Unlock()

	if shop.stock <= 0 {
		return false
	}

	shop.makeDBCall()
	shop.stock = shop.stock - 1
	return true
}

func (shop *Shop) BuySplit() bool {
	shop.lock.Lock()

	if shop.stock <= 0 {
		shop.lock.Unlock()
		return false
	}
	shop.stock = shop.stock - 1

	shop.lock.Unlock()

	shop.makeDBCall()
	return true
}

func (shop *Shop) BuyPerItem() bool {
	randomIndex := rand.Int31n(int32(len(shop.items)))
	if shop.hot {
		randomIndex = 0
	}
	item := &shop.items[randomIndex]

	item.lock.Lock()
	defer item.lock.Unlock()

	if item.stock <= 0 {
		return false
	}

	item.makeDBCall()
	item.stock = item.stock - 1
	return true
}

func (shop *Shop) BuyCart() bool {
	firstRandomIndex := rand.Int31n(int32(len(shop.items)))
	firstItem := &shop.items[firstRandomIndex]

	secondRandomIndex := rand.Int31n(int32(len(shop.items)))
	for secondRandomIndex == firstRandomIndex {
		secondRandomIndex = rand.Int31n(int32(len(shop.items)))
	}
	secondItem := &shop.items[secondRandomIndex]

	firstItem.lock.Lock()
	defer firstItem.lock.Unlock()
	time.Sleep(1 * time.Millisecond)
	secondItem.lock.Lock()
	defer secondItem.lock.Unlock()

	if firstItem.stock <= 0 || secondItem.stock <= 0 {
		return false
	}

	firstItem.makeDBCall()
	firstItem.stock = firstItem.stock - 1
	secondItem.makeDBCall()
	secondItem.stock = secondItem.stock - 1

	return true
}

func (shop *Shop) BuyCartOrdered() bool {
	firstRandomIndex := rand.Int31n(int32(len(shop.items)))
	firstItem := &shop.items[firstRandomIndex]

	secondRandomIndex := rand.Int31n(int32(len(shop.items)))
	for secondRandomIndex == firstRandomIndex {
		secondRandomIndex = rand.Int31n(int32(len(shop.items)))
	}
	secondItem := &shop.items[secondRandomIndex]

	var smallItem, bigItem *Item
	if firstRandomIndex < secondRandomIndex {
		smallItem, bigItem = firstItem, secondItem
	} else {
		smallItem, bigItem = secondItem, firstItem
	}

	smallItem.lock.Lock()
	defer smallItem.lock.Unlock()
	time.Sleep(1 * time.Millisecond)
	bigItem.lock.Lock()
	defer bigItem.lock.Unlock()

	if smallItem.stock <= 0 || bigItem.stock <= 0 {
		return false
	}

	smallItem.makeDBCall()
	smallItem.stock = smallItem.stock - 1
	bigItem.makeDBCall()
	bigItem.stock = bigItem.stock - 1

	return true
}

func (shop *Shop) ChooseBuyMode(mode string) func() bool {
	switch mode {
	case "naive":
		return shop.Buy
	case "global":
		return shop.BuyGlobal
	case "split":
		return shop.BuySplit
	case "peritem":
		return shop.BuyPerItem
	case "cart":
		return shop.BuyCart
	case "cart-ordered":
		return shop.BuyCartOrdered
	default:
		fmt.Println("Unsupported mode, defaulting to the naive buy function")
		return shop.Buy
	}
}

func main() {
	var buyers = flag.Int("buyers", 100, "input buyers")
	var n = flag.Int("n", 20, "input n")
	var stockCount = flag.Int("stock", 1000, "input stock")
	var mode = flag.String("mode", "naive", "input mode")
	var itemsCount = flag.Int("items", 10, "input items")
	var hot = flag.Bool("hot", false, "input hot")

	flag.Parse()

	startTime := time.Now()

	var wg sync.WaitGroup
	var sucessCount atomic.Int64
	var totalTime atomic.Int64

	items := make([]Item, *itemsCount)

	for i := range items {
		items[i] = Item{stock: *stockCount}
	}

	shop := Shop{
		stock: *stockCount,
		items: items,
		hot:   *hot,
	}

	buyMode := shop.ChooseBuyMode(*mode)

	for range *buyers {
		wg.Go(func() {
			workerStartTime := time.Now()
			for range *n {

				if buyMode() {
					sucessCount.Add(1)
				}
			}

			// casting time.Duration to int64 gives us the number of nanoseconds
			workerElapsedTime := int64(time.Since(workerStartTime))
			totalTime.Add(workerElapsedTime)
		})
	}

	wg.Wait()

	elapsed := time.Since(startTime).Round(time.Millisecond)
	fmt.Printf("Elapsed: %v\n", elapsed)
	fmt.Printf("Sold: %d\n", sucessCount.Load())
	fmt.Printf("Stock Left: %d\n", shop.stock)
	fmt.Printf("Throughput: %v\n", float64(sucessCount.Load())/elapsed.Seconds())
	fmt.Printf("Average Time Per Attempt (in miliseconds): %v\n", time.Duration(totalTime.Load()/int64(*buyers**n)))
}
