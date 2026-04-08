package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main() {
	// start tcp server on port 8090
	listener, err := net.Listen("tcp", ":8090")
	if err != nil {
		panic(err)
	}

	// close port when app done
	defer listener.Close()

	// indefinetely check for client connections
	for {
		connection, err := listener.Accept()
		if err != nil {
			panic(err)
		}
		// use go routine to spawn up as many client connections
		// as we need
		go handleConnection(connection)
	}
}

// handles single client connection
func handleConnection(conn net.Conn) {

	defer conn.Close()

	// read one line of data client
	reader := bufio.NewReader(conn)
	// terminate by newline
	message, err1 := reader.ReadString('\n')

	if err1 != nil {
		panic(err1)
	}

	ackMsg := strings.ToUpper(message)
	// returns a string so we can write it to the connection (conn.Write())
	response := fmt.Sprintf("Ack: %s", ackMsg)

	_, err2 := conn.Write([]byte(response))
	if err2 != nil {
		panic(err2)
	}
}
