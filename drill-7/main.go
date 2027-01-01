package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Worker struct {
	channel chan int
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
		channel: make(chan int, 3),
	}

	http.HandleFunc("/work", worker.workHandler)
	err := server.ListenAndServe()

	if err != nil {
		fmt.Printf("There is an error: %v\n", err)
		os.Exit(1)
	}
}

func (worker *Worker) workHandler(w http.ResponseWriter, r *http.Request) {
	worker.channel <- 1
	defer func() {
		<-worker.channel
	}()

	time.Sleep(500 * time.Millisecond)
	io.WriteString(w, "ok\n")
}
