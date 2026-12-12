package main

import (
	"log"
	"fmt"
	"net"
	"os"
	"strings"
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

	// read contents of incoming request data
	buffer := make([]byte, 1024)
	n, err := c.Read(buffer)
	if err != nil {
		log.Fatal("Error reading from connection: ", err.Error())
	}
	data := string(buffer[:n])
	fmt.Println("request data: ", data)

	// parse to extract request target
	parts := strings.Split(data, " ")

	// serve in case endpoint echo present, else error
	reqTarget := parts[1]
	if strings.HasPrefix(reqTarget, "/echo/") {
		content := strings.TrimPrefix(reqTarget, "/echo/")
		response := fmt.Sprintf(
			"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s",
			len(content),
			content,
		)
		_, err = c.Write([]byte(response))
	} else if reqTarget == "/" {
		_, err = c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	} else {
		_, err = c.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
	}

	if err != nil {
		log.Println("Error writing to connection:", err)
	}
}
