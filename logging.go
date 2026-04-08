package main

import (
	"log"
	"os"
)

func main() {
	log.Println("std logger")

	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("with ms")

	mylog := log.New(os.Stdout, "my: ", log.LstdFlags)
	mylog.Println("my logs")

	mylog.SetPrefix("custom log: ")
	mylog.Println("my logs")
}
