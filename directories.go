package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	err1 := os.Mkdir("subdir", 0755)
	check(err1)

	defer os.RemoveAll("subdir")

	createEmptyFile := func(name string) {
		data := []byte("")
		check(os.WriteFile(name, data, 0644))
	}

	createEmptyFile("subdir/file1")

	err2 := os.MkdirAll("subdir/parent/child", 0755)
	check(err2)

	contents, err := os.ReadDir("subdir/parent")
	check(err)

	for _, entry := range contents {
		fmt.Println(" ", entry.Name(), entry.IsDir())
	}

	// pass our own visit func to WalkDir
	err3 := filepath.WalkDir("subdir", visit)
	fmt.Println(err3)
}

func visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	// check if it is dir
	fmt.Println(" ", path, d.IsDir())
	return nil
}
