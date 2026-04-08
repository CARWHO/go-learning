package main

import (
	"fmt"
	"net/http"
	"time"
)

// create handler function to fill http response
func hello(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	fmt.Println("Server handler started")
	defer fmt.Println("Server handler finished")

	select {
	case <-time.After(10 * time.Second):
		fmt.Fprintf(w, "Hello\n")
	// has client cancelled?
	case <-ctx.Done():
		panic("Server Error!")
	}

}

// create handler func 2 to fill http response w/ echo
func headers(w http.ResponseWriter, req *http.Request) {
	for name, headers := range req.Header {
		for count, header := range headers {
			fmt.Fprintf(w, "Name: %v, count: %v, header: %v", name, count, header)
		}
	}
}

func main() {
	// pass URL as string and specific handler function
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)

	http.ListenAndServe(":8090", nil)
}
