package main

import (
	"fmt"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	// "" -> default temp directory, "sample" -> tempname starter
	f, err1 := os.CreateTemp("", "sample")
	check(err1)

	fmt.Println("Temp fn: ", f.Name())

	defer os.Remove(f.Name())

	count, err2 := f.Write([]byte{1, 2, 3, 4})
	fmt.Println(count)
	check(err2)
}
