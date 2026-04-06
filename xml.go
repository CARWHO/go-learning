package main

import (
	"encoding/xml"
	"fmt"
)

type Plant struct {
	XMLName xml.Name `xml:"plant`
	id      int      `xml:"id"`
	Name    string   `xml:"name"`
	Origin  []string `xml:"origin"`
}

func (p Plant) String() string {
	return fmt.Sprintf("Plant: %v, %v, %v", p.id, p.Name, p.Origin)
}

func main() {
	Coffee := &Plant{
		id:     27,
		Name:   "Coffee",
		Origin: []string{"Ethiophia", "Brazil"}}

	// struct -> byte
	output, _ := xml.MarshalIndent(Coffee, " ", " ")
	// fmt.Println(string(output))

	fmt.Println(xml.Header + string(output))

	var p Plant
	// if xml bytes are malformed (byte[] -> struct)
	err := xml.Unmarshal(output, &p)
	if err != nil {
		panic(err)
	}
	fmt.Println(p)

}
