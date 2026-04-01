package main

import (
	"fmt"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	//waits until worker has jobs
	for j := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, j)
		time.Sleep(time.Second * 1)
		fmt.Printf("Worker %d finished %d\n", id, j)
		results <- j * 2
	}
}

func main() {
	const numJ = 5
	const numW = 3
	jobs := make(chan int, numJ)
	results := make(chan int, numJ)

	// create workers
	w := 1
	for w <= numW {
		go worker(w, jobs, results)
		w++
	}

	// create jobs
	j := 1
	for j <= numJ {
		jobs <- j
		j++
	}
	close(jobs)

	// do all jobs and add results to results channel
	a := 1
	for a <= numJ {
		<-results
		a++
	}
}
