package main

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

type readOp struct {
	key  int
	resp chan int
}

type writeOp struct {
	key  int
	val  int
	resp chan bool
}

func main() {
	var readOps uint64
	var writeOps uint64

	totalreads := make(chan readOp)
	totalwrites := make(chan writeOp)

	// owner goroutine that can edit state
	go func() {
		// ~dict for write/readOp keys
		var state = make(map[int]int)
		for {
			// on one of these channels having
			// incoming value
			select {

			// read 'signal' (im ready to read)
			// take the latest read
			case read := <-totalreads:

				// send what it reads
				read.resp <- state[read.key]

			// take in the write 'signal'
			// take the latest write
			case write := <-totalwrites:

				// add it to state at the right point we will be able
				// access later with a key
				state[write.key] = write.val

				// sending confirmation back "your write is done, you can continue"
				write.resp <- true
			}
		}
	}()

	for range 100 {
		go func() {
			for {
				read := readOp{
					key:  rand.Intn(5),
					resp: make(chan int),
				}
				// sending a read request to owner goroutine (28->50)
				// (the one that writes/ read states)
				// blocks until something to read
				totalreads <- read

				// wait until we have a response to continue
				<-read.resp

				atomic.AddUint64(&readOps, 1)
				time.Sleep(time.Millisecond)
			}
		}()
	}

	for range 10 {
		go func() {
			for {
				write := writeOp{
					key:  rand.Intn(5),
					val:  rand.Intn(100),
					resp: make(chan bool),
				}
				totalwrites <- write

				<-write.resp

				atomic.AddUint64(&writeOps, 1)
				time.Sleep(time.Millisecond)
			}
		}()
	}

	time.Sleep(time.Second)

	readOpsFinal := atomic.LoadUint64(&readOps)
	fmt.Println("readOps final", readOpsFinal)
	writeOpsFinal := atomic.LoadUint64(&writeOps)
	fmt.Println("writeOps final", writeOpsFinal)
}
