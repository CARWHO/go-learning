package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// create scanner
	scanner := bufio.NewScanner(os.Stdin)

	// run scanner (while 1 run this)
	for scanner.Scan() {
		uppercase := strings.ToUpper(scanner.Text())
		fmt.Println(uppercase)
	}
	// check if sum broke
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
