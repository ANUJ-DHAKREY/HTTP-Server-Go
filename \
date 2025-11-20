package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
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

func handleConnection(connectionObj net.Conn) {
	defer connectionObj.Close()
	buf := make([]byte, 1024)
	_, err := connectionObj.Read(buf)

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
	requestSection := bytes.Split(buf, []byte("\r\n"));

	requestLine := bytes.Split(requestSection[0], []byte(" "))	
	requestPath := requestLine[1]
	if(string(requestPath) == "/"){
		_, err = connectionObj.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return;
	}

	var headers [][]byte;
	var i int;
	for i = 1; i< len(requestSection); i++ {
		if(string(requestSection[i]) == "") {
			if(i == len(				requestSection)){
				requestSection = nil;
			}
			requestSection = requestSection[i+1:];
			break;
		}	
		headers = append(headers,requestSection[i]);
	}


	splittedRequestPath := bytes.Split(requestPath, []byte("/"))
	if string(splittedRequestPath[1]) == "echo" && (len(splittedRequestPath) > 2) {
		contentLength := len(splittedRequestPath[2]); 
		responseBody := append([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: "), []byte(strconv.Itoa(contentLength))...);
		responseBody = append(responseBody,[]byte("\r\n\r\n")...); 	
		responseBody = append(responseBody,splittedRequestPath[2]...);
		_, err = connectionObj.Write(responseBody);
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return
	} else if(string(splittedRequestPath[1]) == "user-agent") {
		headerMap := make(map[string]string);

		for _, header := range headers {
			idx := bytes.Index(header,[]byte(":"))
			if(idx == -1) {
				log.Fatal("invalid header");
			}
			key := string(header[:idx])
			headerValue := string(header[idx + 1 :])
			key = strings.ToLower(strings.Trim(key, " "));
			headerValue = strings.Trim(headerValue, " ");
			fmt.Println(key);
			fmt.Println(headerValue);
			headerMap[key] = headerValue;
		} 
		content, exist := headerMap["user-agent"]
		if(!exist) {
			log.Fatal("user-agent key do not exit")
		} else {
			//HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 12\r\n\r\nfoobar/1.2.3
			contentLength := len(content); 
			responseBody := fmt.Appendf(nil,"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s",contentLength,string(content))
			_, err := connectionObj.Write(responseBody);
			if(err != nil ){
				log.Fatal(err);
			} 
		}
	} else{
		_, err = connectionObj.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
		}
		return	
	}
	
}

func main() {
	fmt.Println("Logs from your program will appear here!")


	listener, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn , err := listener.Accept();
		if err != nil {
			log.Fatal(err)
		}

		go handleConnection(conn);
	}



}
