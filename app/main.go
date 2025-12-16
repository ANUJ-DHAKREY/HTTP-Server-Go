package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
)

const HTTP_OK_RESPONSE = "HTTP/1.1 200 OK\r\n\r\n"
const HEADER_CONTENT_TYPE = "Content-Type"
const HEADER_CONTENT_LENGTH = "Content-Length"
const HTTP_CREATED_RESPONSE = "HTTP/1.1 201 Created\r\n\r\n"

var CONTENT_TYPE_HEADER_ENUM = map[string]string{
	"text": "text/plain",
	"html": "text/html",
	"json": "application/json",
}

func validateArgs() string {
	shellArgs := os.Args
	shellArgsLength := len(shellArgs)
	if shellArgsLength > 1 {
		if shellArgs[1] != "--directory" {
			log.Fatal("provide valid arguments")
		} else {
			if shellArgsLength < 3 {
				log.Fatal("provide the directory path")
			} else {
				directoryPath := shellArgs[2]
				_, err := Exist(directoryPath)
				if err != nil {
					log.Fatal(err)
				}
				return directoryPath
			}
		}
	}
	return ""
}

// Request represents a parsed HTTP request
type Request struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    []byte
}

func parseRequest(buf []byte) (*Request, error) {
	requestSection := bytes.Split(buf, []byte("\r\n"))
	if len(requestSection) == 0 {
		return nil, fmt.Errorf("empty request")
	}
	requestLine := bytes.Split(requestSection[0], []byte(" "))
	if len(requestLine) < 2 {
		return nil, fmt.Errorf("invalid request line")
	}
	method := string(requestLine[0])
	path := string(requestLine[1])

	headers := make(map[string]string)
	var i int
	for i = 1; i < len(requestSection); i++ {
		if string(requestSection[i]) == "" {
			break
		}
		header := requestSection[i]
		idx := bytes.Index(header, []byte(":"))
		if idx == -1 {
			continue
		}
		key := strings.ToLower(strings.Trim(string(header[:idx]), " "))
		val := strings.Trim(string(header[idx+1:]), " ")
		headers[key] = val
	}
	body := []byte{}
	if i+1 < len(requestSection) {
		body = bytes.Join(requestSection[i+1:], []byte("\r\n"))
	}
	return &Request{
		Method:  method,
		Path:    path,
		Headers: headers,
		Body:    body,
	}, nil
}

func responseOK() []byte {
	return []byte("HTTP/1.1 200 OK\r\n\r\n")
}

func responseEcho(msg string) []byte {
	contentLength := len(msg)
	return []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", contentLength, msg))
}

func responseUserAgent(agent string) []byte {
	contentLength := len(agent)
	return []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", contentLength, agent))
}

func responseFileContent(fileContents []byte) []byte {
	contentLength := len(fileContents)
	return  []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n%s", contentLength, fileContents))
}

func responseNotFound() []byte {
	return []byte("HTTP/1.1 404 Not Found\r\n\r\n")
}

func responseInternalServerError() []byte {
	return []byte("HTTP/1.1 500 Not Found\r\n\r\n")
}

func reponseBadRequest () []byte {
	return []byte("HTTP/1.1 403 Not Found\r\n\r\n")
}

func responseCompressedBody(bodyToCompress []byte) []byte {
	var buffer bytes.Buffer;
	gz := gzip.NewWriter(&buffer)
	_,err := gz.Write(bodyToCompress);
	if err != nil {
		return responseEcho(string(bodyToCompress));
	}
	if err := gz.Close(); err != nil {
        return responseEcho(string(bodyToCompress))
    }

	compressedBody := buffer.Bytes()
	contentLength := len(compressedBody)
	response := []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Encoding: gzip\r\nContent-Length: %d\r\n\r\n", contentLength))
	return append(response, compressedBody...);
}

func handleStaticFilesRequest(connectionObj net.Conn, req *Request, directoryPath string) {
	spliitedRequestedPath := strings.Split(req.Path, "/");
	sizeOfSplittedPath := len(spliitedRequestedPath);
	if(sizeOfSplittedPath < 2) {
		connectionObj.Write(responseNotFound())
		return
	}

	if(string(spliitedRequestedPath[1]) == "files") {
		fileName := spliitedRequestedPath[2];
		if  req.Method == "GET" {
			fileContents,err := os.ReadFile(path.Join(directoryPath,fileName));	
			if err != nil {
				connectionObj.Write(responseNotFound());
			}
			connectionObj.Write(responseFileContent(fileContents));	
			return
		} else if req.Method == "POST" {
			///write the file
			reqBodyContentLength, ok := req.Headers["content-length"];
				if !ok {
					connectionObj.Write(reponseBadRequest())
				}
			content_length, err :=strconv.Atoi(reqBodyContentLength);
				if err != nil {
				connectionObj.Write(reponseBadRequest())		
			} 
			fileContent := req.Body[:content_length];
			os.WriteFile(path.Join(directoryPath,fileName), fileContent, 0644)
			connectionObj.Write([]byte(HTTP_CREATED_RESPONSE));
			//reponde with 201

		} else {
			connectionObj.Write(responseNotFound())
			return
		}
	} else {
		connectionObj.Write(responseNotFound());
		return
	}

}

func contains(arr [][]byte ,value []byte) bool {
	for _, val := range arr {
		if bytes.Equal(val,value) {
			return true;
		}
	}
	return false;
}
func handleConnection(connectionObj net.Conn) {
	defer connectionObj.Close()

	buf := make([]byte, 1024)
	_, err := connectionObj.Read(buf)
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	req, err := parseRequest(buf)
	if err != nil {
		connectionObj.Write(responseNotFound())
		return
	}
	directoryPath := validateArgs()

	if directoryPath != "" {
		handleStaticFilesRequest(connectionObj, req, directoryPath)
		return
	}
	splittedRequestPath := strings.Split(req.Path, "/")
	if req.Path == "/" {
		connectionObj.Write(responseOK())
		return
	} else if len(splittedRequestPath) > 2 && splittedRequestPath[1] == "echo" {
		acceptEncodingHeader, exist := req.Headers["accept-encoding"];
		if !exist {
			connectionObj.Write(responseEcho(splittedRequestPath[2]))
			return
		}
		clientAcceptedEncodings := bytes.Split([]byte(acceptEncodingHeader),[]byte(","))
		for index := range clientAcceptedEncodings {
			clientAcceptedEncodings[index] = []byte(strings.Trim(string(clientAcceptedEncodings[index])," "));
		}
		
		if(contains(clientAcceptedEncodings,[]byte("gzip"))) {
			connectionObj.Write(responseCompressedBody([]byte(splittedRequestPath[2])))	
		}
		connectionObj.Write(responseEcho(splittedRequestPath[2]))
	} else if splittedRequestPath[1] == "user-agent" {
		agent, exist := req.Headers["user-agent"]
		if !exist {
			log.Fatal("user-agent key does not exist")
		}
		connectionObj.Write(responseUserAgent(agent))
		return
	} else {
		connectionObj.Write(responseNotFound())
		return
	}
}

func Exist(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func main() {
	fmt.Println("Logs from your program will appear here!")

	listener, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handleConnection(conn)
	}
}
