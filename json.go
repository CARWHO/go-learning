package main

import (
	"encoding/json"
	"fmt"
)

type response1 struct {
	Page   int
	Fruits []string
}

// when converting to json, use page as the keyname
type response2 struct {
	Page   int      `json:"page"`
	Fruits []string `json:"fruits"`
}

func main() {
	bolB, _ := json.Marshal(true)
	//convert to json-encoded []byte
	fmt.Println(string(bolB))

	intB, _ := json.Marshal(true)
	//convert to json-encoded []byte
	fmt.Println(string(intB))

	res1D := &response1{
		Page:   1,
		Fruits: []string{"apple", "orange", "pear"}}

	res1B, _ := json.Marshal(res1D)
	fmt.Println(string(res1B))

	res2D := &response2{
		Page:   1,
		Fruits: []string{"apple", "orange", "pear"}}

	res2B, _ := json.Marshal(res2D)
	fmt.Println(string(res2B))
}
