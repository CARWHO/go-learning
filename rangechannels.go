package main

import "fmt"

func main() {
	queue := make(chan string, 2)

	queue <- "i1"
	queue <- "i2"

	close(queue)

	for element := range queue {
		fmt.Println("element:", element)
	}
}
