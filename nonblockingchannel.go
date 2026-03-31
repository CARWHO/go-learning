package main

import "fmt"

func main() {
	messages := make(chan string, 1)
	signals := make(chan string, 1)

	select {
	case m1 := <-messages:
		fmt.Println("Message recieved:", m1)
	default:
		fmt.Println("No messages recieved")
	}

	msg := "hi"
	sig := "wagwan"

	// go func() {
	// 	msg := "hi"
	// 	sig := "wagwan"
	// 	messages <- msg
	// 	signals <- sig
	// }()

	select {
	case messages <- msg:
		fmt.Println("Message sent:", msg)
	case signals <- sig:
		fmt.Println("Signal sent:", sig)
	default:
		fmt.Println("No message sent")
	}

}
