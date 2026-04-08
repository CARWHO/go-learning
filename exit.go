package main

import (
	"fmt"
	"os"
)

func main() {
	p := fmt.Println

	for i := 0; i <= 5; i++ {
		if i == 5 {
			os.Exit(5)
		}
		p("Number: ", i)
	}
}
