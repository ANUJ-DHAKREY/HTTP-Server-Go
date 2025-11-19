package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

const HTTP_OK_RESPONSE = "HTTP/1.1 200 OK\r\n\r\n"
const HEADER_CONTENT_TYPE = "Content-Type"
const HEADER_CONTENT_LENGTH = "Content-Length"

var CONTENT_TYPE_HEADER_ENUM = map[string]string{
	"text": "text/plain",
	"html": "text/html",
	"json": "application/json",
}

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
	requestPath := requestLine[1]
	if(string(requestPath) == "/"){
		_, err = conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return;
	}
	fmt.Println(1);
	splittedRequestPath := bytes.Split(requestPath, []byte("/"))
	fmt.Println("Request path segments: ", splittedRequestPath)
	fmt.Println(string(splittedRequestPath[0]));
	if string(splittedRequestPath[1]) == "echo" && (len(splittedRequestPath) > 2) {
		fmt.Println(2);
		contentLength := len(splittedRequestPath[2]); 
		responseBody := append([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: "), []byte(strconv.Itoa(contentLength))...);
		responseBody = append(responseBody,[]byte("\r\n\r\n")...); 	
		responseBody = append(responseBody,splittedRequestPath[2]...);
		_, err = conn.Write(responseBody);
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return
	} else{
		fmt.Println(3);
		_, err = conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return	
	}

}
