package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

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

	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/slow", slowHandler)
	err := server.ListenAndServe()

	if err != nil {
		fmt.Printf("There is an error: %v\n", err)
		os.Exit(1)
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	urlQuery := r.URL.Query()

	name := urlQuery.Get("name")

	if name == "" {
		name = "world"
	}

	io.WriteString(w, fmt.Sprintf("hello %v\n", name))
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(2 * time.Second)

	io.WriteString(w, "finally\n")
}
