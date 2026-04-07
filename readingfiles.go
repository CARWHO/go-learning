package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {

	p := fmt.Println
	path := filepath.Join(os.TempDir(), "data")

	data, err := os.ReadFile(path)
	p(string(data))
	check(err)

	f, err := os.Open(path)
	check(err)

	b1 := make([]byte, 5)
	n1, err := f.Read(b1)
	check(err)

	fmt.Printf("%d Bytes: %s", n1, string(b1[:n1]))

	o2, err := f.Seek(6, io.SeekStart)
	check(err)
	p(string(o2))

	b2 := make([]byte, 2)
	n2, err := f.Read(b2)
	check(err)
	p(string(n2))

}
