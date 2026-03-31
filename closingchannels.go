package main

import "fmt"

func main() {
	jobs := make(chan int, 5)
	done := make(chan bool)

	go func() {
		//while true
		for {
			j, more := <-jobs
			// if jobs not closed (still jobs to do)
			if more {
				fmt.Println("Job recieved:", j)
			} else {
				fmt.Println("No jobs recieved")
				// keep jobs channel open
				done <- true
				return
			}
		}
	}()

	j := 1
	for j <= 3 {
		// add a job
		jobs <- j
		fmt.Println("Added job", j)
		j++
	}
	// all jobs recieved
	close(jobs)
	fmt.Println("sent all jobs")

	<-done

	// _ = data sent on the channel
	// ok = bool for channel open or closed.

	_, ok := <-jobs
	fmt.Println("recieved more jobs:", ok)
}
