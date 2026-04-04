package main

import (
	"fmt"
	s "strings"
)

var pln = fmt.Println
var pf = fmt.Printf

type point struct {
	x int
	y int
}

func main() {
	pln("Contains: ", s.Contains("Test", "es"))
	pln("Count: ", s.Count("Test", "t"))
	pln("Has Prefix: ", s.HasPrefix("Test", "Te"))
	pln("Has Suffix: ", s.HasSuffix("Test", "st"))
	pln("Index: ", s.Index("Test", "T"))
	pln("Join: ", s.Join([]string{"a", "b"}, "-"))
	pln("Repeat: ", s.Repeat("a", 5))
	// -1 == all
	pln("Replace: ", s.Replace("Test", "o", "0", -1))
	pln("Split: ", s.Split("a-b-c-d", "-"))
	pln("Upper: ", s.ToUpper("Test"))
	pln("Lower: ", s.ToLower("TEST"))

	pt := point{1, 2}

	pf("Struct 1: %v\n", pt)
	//field names
	pf("Struct 2: %+v\n", pt)
	//syntax representation of value
	pf("Struct 3: %#v\n", pt)

	var b bool = true
	pf("Bool: %t\n", b)

	var f float64 = 5.5
	pf("Float: %f\n", f)
	pf("Anything: %v\n", f)

	var str string = "Test"
	pf("String: %s\n", str)
}
