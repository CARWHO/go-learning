package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "defer.txt")
	file := createfile(path)

	// using before writing, will only run at EOFunction
	defer closefile(file)
	writefile(file)
}

func createfile(path string) *os.File {
	fmt.Printf("Creating f at: %s\n", path)

	f, err := os.Create(path)

	if err != nil {
		panic(err)
	}
	// return pointer to open file handler
	return f
}

func writefile(file *os.File) {
	fmt.Printf("Writing data: %s to file\n", file.Name())
}

func closefile(file *os.File) {
	fmt.Printf("Closing file\n")
	err := file.Close()

	if err != nil {
		panic(err)
	}
}
