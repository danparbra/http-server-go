package main

import (
	"log"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// Listen creates servers. Params: network, address (string); returns (Listener, error)
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		log.Fatal("Failed to bind to port 4221:", err)
	}
	// defer will run at the end of the enclosing function (main),
	// after the below instructions have finished running
	defer l.Close()

	// wait for a connection
	c, err := l.Accept()
	if err != nil {
		log.Fatal("Error when waiting for a connection: ", err.Error())
	}
	defer c.Close()
	fmt.Println("Listening port 4221...")

	// write data to the listened connection with slice of bytes
	a, err := c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	if err != nil {
		log.Fatal("Error writing to connection: ", err.Error())
	}
	fmt.Println("Response has been written successfully!\nn: ", a)
}
