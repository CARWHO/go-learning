package main

import (
	"fmt"
	"net"
	"net/url"
)

func main() {
	p := fmt.Println
	s := "postgres://user:pass@host.com:5432/path?k=v#f"

	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	p("User info:", u.Scheme, u.User)

	pw, _ := u.User.Password()
	p("User pass:", pw)

	hostinfo := u.Host
	host, port, _ := net.SplitHostPort(hostinfo)

	p("Host info:", host, port)

	p(u.Fragment, u.Path, u.RawQuery)
	m, _ := url.ParseQuery(u.RawQuery)

	p(m)
	p(m["k"][0])
}
