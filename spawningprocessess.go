package main

import (
	"errors"
	"fmt"
	"os/exec"
)

func main() {
	// object that represents external process
	dateCmd := exec.Command("cmd", "/C", "date", "/t")

	dateOut, err := dateCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(dateOut))

	// runs seperate OS process outside of app
	_, err = exec.Command("date", "-x").Output()

	if err != nil {
		if e, ok := errors.AsType[*exec.Error](err); ok {
			fmt.Println("failed: ", e)
		} else {
			panic(err)
		}
	}
}
