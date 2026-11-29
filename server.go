package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Request struct {
	ID   string
	Done chan string
}

var inFlight atomic.Int64
var completed atomic.Int64
var serverLock sync.RWMutex

func main() {
	var c = flag.Int("c", 4, "input c")
	var s = flag.Duration("s", 20*time.Millisecond, "input s")
	var dist = flag.String("dist", "fixed", "input dist")

	if c == nil || s == nil || dist == nil {
		panic("one of the flag is nil")
	}

	flag.Parse()

	queue := make(chan *Request, *c)
	workerDone := make(chan struct{})

	// Start the worker pool.
	go func() {
		Serve(queue, *c, *s, *dist)
		close(workerDone)
	}()
	// Start the monitoring
	go monitor()

	// Health Check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		serverLock.RLock()
		defer serverLock.RUnlock()

		w.WriteHeader(http.StatusOK)
		log.Println("Health Check Good")
	})

	// Work
	http.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		serverLock.RLock()
		defer serverLock.RUnlock()

		inFlight.Add(1)
		defer inFlight.Add(-1)

		req := &Request{
			ID:   r.URL.Path,
			Done: make(chan string),
		}

		// Submit work to the queue.
		queue <- req

		// Wait for the worker to finish.
		result := <-req.Done

		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, result)
	})

	// Stall
	http.HandleFunc("/stall", func(w http.ResponseWriter, r *http.Request) {
		serverLock.Lock()
		defer serverLock.Unlock()

		log.Println("Server stalled for 1 second")

		time.Sleep(time.Second)

		fmt.Fprintln(w, "Stall completed")
	})

	// Start HTTP server.
	server := &http.Server{Addr: ":8080"}

	go func() {
		log.Println("Listening on :8080")
		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Wait for Ctrl+C.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down...")

	if err := server.Shutdown(context.Background()); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

	close(queue)

	// Wait for all workers to finish.
	<-workerDone

	log.Println("Server shutdown complete")
}

func process(r *Request, mean time.Duration, dist string) string {
	sleepTime := mean

	if dist == "exp" {
		sleepTime = time.Duration(float64(mean) * rand.ExpFloat64())
	}

	time.Sleep(sleepTime)

	return "Finished request " + r.ID
}

func handle(queue <-chan *Request, wg *sync.WaitGroup, sleepTime time.Duration, dist string) {
	defer wg.Done()

	for r := range queue {
		result := process(r, sleepTime, dist)

		completed.Add(1)
		r.Done <- result
		close(r.Done)
	}
}

func Serve(queue <-chan *Request, poolSize int, sleepTime time.Duration, dist string) {
	var wg sync.WaitGroup

	for range poolSize {
		wg.Add(1)
		go handle(queue, &wg, sleepTime, dist)
	}

	wg.Wait()
}

func monitor() {
	sampleTicker := time.NewTicker(10 * time.Millisecond)
	reportTicker := time.NewTicker(time.Second)

	defer sampleTicker.Stop()
	defer reportTicker.Stop()

	var totalInFlight int64
	var samples int64

	for {
		select {
		case <-sampleTicker.C:
			totalInFlight += inFlight.Load()
			samples++

		case <-reportTicker.C:
			avg := float64(0)

			if samples > 0 {
				avg = float64(totalInFlight) / float64(samples)
			}

			lambda := completed.Swap(0)

			log.Printf(
				"L = %.2f | λ = %d requests/sec",
				avg,
				lambda,
			)

			totalInFlight = 0
			samples = 0
		}
	}
}
