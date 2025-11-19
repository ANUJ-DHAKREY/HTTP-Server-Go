package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	conn, err := l.Accept()
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	buf := make([]byte, 1024)
	conn.Read(buf)

	fmt.Println(string(buf))
	index := bytes.Index(buf, []byte("\r\n"))
	if index != -1 {
		fmt.Println("First line of request: ", string(buf[:index]))
	} else {
		fmt.Println("Could not find end of first line")
	}

	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	requestLine := bytes.Split(buf, []byte(" "))
	// fmt.Println("HTTP Verb: ", string(requestLine[0]))
	// fmt.Println("HTTP Path: ", string(requestLine[1]))
	// fmt.Println("HTTP Version: ", string(requestLine[2]))
	requestPath := string(requestLine[1])

	if requestPath != "/" {
		_, err = conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return
	}

	_, err = conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	if err != nil {
		fmt.Println("Error writing to connection: ", err.Error())
	}

}
