package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println
	time_now := time.Now()

	time1, _ := p(time_now.Format(time.RFC3339), "2012-11-01T22:08:41+00:00")
	p(time1)

	// converts time.Time into string.
	// format time_now into Hours(03):Minutes(04) PM/AM
	t1 := time_now.Format("3:04 PM")

	p(t1)

	// converts string into time.Time value (opposite of format)
	t2, err := time.Parse("Mon Jan _2 15:04:05 2006", "8:41PM")

	p(err)
	p(t2)
}
