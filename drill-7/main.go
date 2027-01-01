package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

type Worker struct {
	slots chan int
	count atomic.Int64
}

func main() {
	var port = flag.Int("port", 8080, "input port")

	flag.Parse()
	server := &http.Server{
		Addr:           fmt.Sprintf(":%d", *port),
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	fmt.Printf("Listening on port: %d\n", *port)

	worker := Worker{
		slots: make(chan int, 3),
	}

	startTime := time.Now()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	go func() {
		for t := range ticker.C {
			requestCount := worker.count.Load()
			if requestCount == 0 {
				continue
			}
			fmt.Printf("At this time stamp %v, the request count is %v\n", t.Sub(startTime).Round(time.Millisecond), worker.count.Load())
		}
	}()

	http.HandleFunc("/work", worker.workHandler)
	err := server.ListenAndServe()

	if err != nil {
		fmt.Printf("There is an error: %v\n", err)
		os.Exit(1)
	}
}

func (worker *Worker) workHandler(w http.ResponseWriter, r *http.Request) {
	worker.count.Add(1)
	worker.slots <- 1
	defer func() {
		<-worker.slots
		worker.count.Add(-1)
	}()

	time.Sleep(500 * time.Millisecond)
	io.WriteString(w, "ok\n")
}
