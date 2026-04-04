package main

import "fmt"

func panicfunc() {
	panic("Ahh!")
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered err:", r)
		}
	}()

	panicfunc()
	fmt.Println("After panicfunc() called")
}
