package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println

	now := time.Now()
	then := time.Date(2009, 11, 17, 20, 34, 58, 651387237, time.UTC)

	p(now)
	p(then)
	p(then.Hour())
	diff := now.Sub(then)
	p(diff)
}
