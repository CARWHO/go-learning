package main

import (
	"bufio"
	"fmt"
	"net/http"
)

func main() {
	p := fmt.Println

	resp, err := http.Get("https://gobyexample.com")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	p(resp.Status)

	// print first 5 lines of resp
	// create struct scanner to use
	scanner := bufio.NewScanner(resp.Body)

	// use scanner.Scan() to read the next new line
	// returns T or F depending if new one exists
	for i := 0; scanner.Scan() && i < 5; i++ {
		// scanner.Text() is the current line of text
		p(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
