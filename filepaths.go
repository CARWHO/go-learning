package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	p := fmt.Println
	fn := "config.json"
	path := filepath.Join(os.TempDir(), "dir1", "dir2", "filename")

	p(path)

	p(filepath.Dir(path))
	p(filepath.Base(path))
	p(filepath.IsAbs(path))

	ext := filepath.Ext(fn)
	p(ext)
	p(strings.TrimSuffix(fn, ext))

}
