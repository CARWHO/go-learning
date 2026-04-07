package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	d1 := []byte("hello\ngo\n")
	path1 := filepath.Join(os.TempDir(), "data1")

	err := os.WriteFile(path1, d1, 0644)
	check(err)

	// d2 := []byte("Wagwan\ngo\n")
	path2 := filepath.Join(os.TempDir(), "data2")
	f, err := os.Create(path2)
	check(err)

	defer f.Close()

	n3, err := f.WriteString("Wagwan\ngo\n")
	check(err)

	fmt.Printf("Wrote: %v bytes", n3)
}
