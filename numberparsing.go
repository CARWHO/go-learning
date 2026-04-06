package main

import (
	"fmt"
	"strconv"
)

func main() {
	p := fmt.Println

	// 64 for float limits the bits of precision
	f1, _ := strconv.ParseFloat("1.23", 64)
	p(f1)

	// 0 infers the base. E.g. is this hex, is this binary etc
	// 64 limits the numbers of bits to store
	f2, _ := strconv.ParseInt("123", 0, 64)
	p(f2)

	// atoi is convenience function for base10 int parsing
	f3, _ := strconv.Atoi("123")
	p(f3)
}
