package main

import (
	"container/heap"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"slices"

	"gonum.org/v1/gonum/stat"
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
	var evenlyArrivalRate bool
	var fixedServiceTime bool 

	flag.IntVar(&numberOfServer, "c", 1, "number of servers")
	flag.Float64Var(&rateOfArrival, "lambda", 1, "rate of arrival")
	flag.Float64Var(&avgServiceTime, "s", 1, "average service time")
	flag.IntVar(&numOfRequests, "n", 1000000, "number of requests")
	flag.Float64Var(&warmUpFraction, "warmup", 0.1, "warmup fraction")
	flag.BoolVar(&evenlyArrivalRate, "evenly_arrival_rate", false, "evenly arrival rate")
	flag.BoolVar(&fixedServiceTime, "fixed_service_time", false, "fixed service time")

	flag.Parse()

	pq := PriorityQueue{}
	heap.Init(&pq)

	var currentTime float64
	// at first all servers are free
	numberOfFreeServer := numberOfServer
	var queue []int
	var arrivals []float64
	var latencies []float64

	var globalID = 0

	// push the first event in
	heap.Push(&pq, &Event{Time: 0, ID: globalID, Kind: "Arrival"})

	// keep going until we have recorded enough latencies or if there is no request left to be handled
	for len(latencies) < numOfRequests && pq.Len() > 0 {
		latestEvent := heap.Pop(&pq).(*Event)
		currentTime = latestEvent.Time
		switch latestEvent.Kind {
		case "Arrival":
			arrivalTime := latestEvent.Time
			arrivals = append(arrivals, arrivalTime)

			if numberOfFreeServer > 0 {
				// in case there is a free server, we process it and produce a departure event
				if (fixedServiceTime)	{
					heap.Push(&pq, &Event{Kind: "Departure", ID: latestEvent.ID, Time: currentTime + avgServiceTime})
				}	else {
					heap.Push(&pq, &Event{Kind: "Departure", ID: latestEvent.ID, Time: currentTime + avgServiceTime*rand.ExpFloat64()})
				}
				numberOfFreeServer -= 1
			} else {
				// else, put it in the waiting list
				queue = append(queue, latestEvent.ID)
			}

			// we would also push a new event into the heap
			globalID += 1
			if (evenlyArrivalRate) {
				heap.Push(&pq, &Event{Kind: "Arrival", ID: globalID, Time: currentTime + 1/rateOfArrival})
			}	else {
				heap.Push(&pq, &Event{Kind: "Arrival", ID: globalID, Time: currentTime + rand.ExpFloat64()/rateOfArrival})
			}
		case "Departure":
			// lets record the latency of the event
			latencies = append(latencies, currentTime-arrivals[latestEvent.ID])
			numberOfFreeServer += 1

			// if there is some events waiting to be processed, lets process it and produce a departure event
			if len(queue) > 0 {
				var id int
				id, queue = queue[0], queue[1:]
				if (fixedServiceTime)	{
					heap.Push(&pq, &Event{Kind: "Departure", ID: id, Time: currentTime + avgServiceTime})
				}	else {
					heap.Push(&pq, &Event{Kind: "Departure", ID: id, Time: currentTime + avgServiceTime*rand.ExpFloat64()})
				}
				numberOfFreeServer -= 1
			}
		}
	}

	// we drop the first number of events since those do not represent the real numbers
	latencies = latencies[int(math.Floor(warmUpFraction * float64(len(latencies)))) + 1:]
	slices.Sort(latencies)

	statsAvg := stat.Mean(latencies, nil)
	statsP50 := stat.Quantile(0.5, stat.Empirical, latencies, nil)
	statsP95 := stat.Quantile(0.95, stat.Empirical, latencies, nil)
	statsP99 := stat.Quantile(0.99, stat.Empirical, latencies, nil)

	fmt.Println("STATS SUMMARY")
	fmt.Printf("AVERAGE = %v\n", statsAvg * 1000)
	fmt.Printf("P50 = %v\n", statsP50 * 1000)
	fmt.Printf("P95 = %v\n", statsP95 * 1000)
	fmt.Printf("P99 = %v\n", statsP99 * 1000)
}
