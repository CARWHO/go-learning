package main

import (
	"fmt"
	"time"
)

func main() {
	requests := make(chan int, 5)

	for i := 1; i <= 5; i++ {
		requests <- i
	}

	close(requests)

	// create channel for ticks
	limiter := time.Tick(time.Millisecond * 200)

	for request := range requests {
		// wait until the 200ms tick is through
		<-limiter
		fmt.Println("Request A: ", request, time.Now())
	}

	burstlimiter := make(chan time.Time, 3)

	// add data to burstlimiter channel
	for range 3 {
		burstlimiter <- time.Now()
	}

	// add MORE data to burstlimiter channel every 200ms
	go func() {
		for t := range time.Tick(time.Millisecond * 200) {
			burstlimiter <- t
		}
	}()

	burstyrequests := make(chan int, 5)

	// add 5 data to burstyrequests channel
	for i := range 5 {
		burstyrequests <- i
	}
	close(burstyrequests)

	for req := range burstyrequests {
		// wait until something in burstlimiter
		<-burstlimiter
		fmt.Println("Request B:", req, time.Now())
	}
}
