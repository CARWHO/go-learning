package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(500 * time.Millisecond)
	done := make(chan bool)

	go func() {
		for {
			//wait until we get something from a channel
			select {
			//should we exit? (e.g. is the done channel updated?)
			case <-done:
				return
			//pause ticker/ take snapshot to print
			case t := <-ticker.C:
				fmt.Println("t", t)
			}
		}
	}()

	time.Sleep(1600 * time.Millisecond)
	ticker.Stop()
	done <- true
	fmt.Println("Done")
}
