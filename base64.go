package main

import (
	b64 "encoding/base64"
	"fmt"
)

func main() {
	p := fmt.Println
	data := "abc123!?$*&()'-=@~"

	strEncoded := b64.StdEncoding.EncodeToString([]byte(data))
	p(strEncoded)

	strDecoded, _ := b64.StdEncoding.DecodeString(strEncoded)
	p(string(strDecoded))

	URLstrDecoded := b64.URLEncoding.EncodeToString([]byte(data))
	p(string(URLstrDecoded))
}
