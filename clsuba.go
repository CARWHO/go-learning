package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	p := fmt.Println

	fooCmd := flag.NewFlagSet("foo", flag.ExitOnError)
	FooEnable := fooCmd.Bool("enable", false, "enable")

	barCmd := flag.NewFlagSet("bar", flag.ExitOnError)
	barLevel := barCmd.Int("level", 0, "level")

	switch os.Args[1] {
	case "foo":
		fooCmd.Parse(os.Args[2:])
		p("sub command: foo")
		p("foo enable:", *FooEnable)
	case "bar":
		barCmd.Parse(os.Args[2:])
		p("sub command: bar")
		p("bar level:", *barLevel)
	default:
		p("expected bar or foo commands")
		os.Exit(1)
	}
}
