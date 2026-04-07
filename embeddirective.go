package main

//go:embed folder/single_file.txt
var fileString string

func main() {
	print(fileString)
}
