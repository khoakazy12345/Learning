package main

import (
	"container/heap"
	"flag"
)

type Event struct {
	Time float64
	Kind string
	ID   int
}

type PriorityQueue []*Event

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Time < pq[j].Time
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	// case x to Event type
	item := x.(*Event)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(*pq)
	item := old[n-1]
	old[n-1] = nil // don't stop the GC from reclaiming the item eventually
	*pq = old[0 : n-1]
	return item
}

func main() {
	var numberOfServer int
	var rateOfArrival float64
	var avgServiceTime float64
	var numOfRequests int
	var warmUpFraction float64

	flag.IntVar(&numberOfServer, "c", 1, "number of servers")
	flag.Float64Var(&rateOfArrival, "lambda", 1, "rate of arrival")
	flag.Float64Var(&avgServiceTime, "s", 1, "average service time")
	flag.IntVar(&numOfRequests, "n", 1000000, "number of requests")
	flag.Float64Var(&warmUpFraction, "warmup", 0.1, "warmup fraction")

	flag.Parse()

	pq := PriorityQueue{}
	heap.Init(&pq)

	var currentTime float64
	// at first all servers are free
	numberOfFreeServer := numberOfServer
	var queue []int
	var arrivals []float64
	var latencies []float64

	_ = numberOfFreeServer
	_ = queue
	_ = currentTime
	_ = arrivals

	firstEvent := Event{
		Time: 0,
		ID:   0,
		Kind: "Arrival",
	}

	heap.Push(&pq, &firstEvent)

	// keep going until we have recorded enough latencies
	for len(latencies) < numOfRequests && pq.Len() > 0 {
		latestEvent := heap.Pop(&pq).(*Event)
		currentTime = latestEvent.Time
		switch latestEvent.Kind {
		case "Arrival":
		case "Departure":
		}
	}
}
