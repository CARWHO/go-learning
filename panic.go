package main

import (
	"fmt"
	"time"
)

func main() {

	go func(a, b int) int {
		if a > b {
			fmt.Println("a:", a)
			return a
		}
		if b > a {
			fmt.Println("a:", b)
			return b
		}
		panic("Problem!")
	}(5, 5)

	time.Sleep(time.Second * 1)
}
