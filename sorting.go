package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	strs := []string{"cab", "bad", "apple"}

	strsordered := slices.Clone(strs)
	slices.Sort(strsordered)

	fmt.Println("strings:", strs)
	fmt.Println("strings sorted", strsordered)

	// function literal
	lencomp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	strslongest := slices.Clone(strs)
	slices.SortFunc(strslongest, lencomp)

	fmt.Println("longest string:", strslongest)
}
