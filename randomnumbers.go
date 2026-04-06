package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	p := fmt.Println
	p(rand.IntN(100))
	p(rand.Float64())

	p((rand.Float64() * 5) + 9)

	s2 := rand.NewPCG(42, 1024)

	//r2 equiv to rand function
	r2 := rand.New(s2)
	// r2 is RNG
	p(r2.IntN(100))
}
