package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println

	now := time.Now()

	p(now)
	p(now.Unix())
	p(time.Unix(now.Unix(), 0))
}
