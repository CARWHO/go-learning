package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int) {
	fmt.Printf("Started worker: %d \n", id)

	time.Sleep(time.Second * 1)
	fmt.Printf("Finished worker: %d \n", id)
}

func main() {

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		// run each worker as a go routine, increment (on start), and
		// decrement (on complete) the counter of go routines running
		wg.Go(func() {
			worker(i)
		})
	}

	// wait until all wait groups are done (counter = 0)
	wg.Wait()
}
