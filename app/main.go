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
	"time"
)

const HTTP_OK_RESPONSE = "HTTP/1.1 200 OK\r\n\r\n"
const HEADER_CONTENT_TYPE = "Content-Type"
const HEADER_CONTENT_LENGTH = "Content-Length"
const HTTP_CREATED_RESPONSE = "HTTP/1.1 201 Created\r\n\r\n"
const MAX_REQUEST_SIZE = 4096 // 4 KB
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

func parseRequestLineAndHeaders(buf []byte) (*Request, error) {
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
	//below is not required and most probably will not ever execute, cause the request body is read separately
	//and the current read buffer will only contain the request line and headers
	//will delete it after testing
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
	return []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n%s", contentLength, fileContents))
}

func responseNotFound() []byte {
	return []byte("HTTP/1.1 404 Not Found\r\n\r\n")
}

func responseInternalServerError() []byte {
	return []byte("HTTP/1.1 500 Not Found\r\n\r\n")
}

func reponseBadRequest() []byte {
	return []byte("HTTP/1.1 403 Not Found\r\n\r\n")
}

func responseCompressedBody(bodyToCompress []byte) []byte {
	var buffer bytes.Buffer
	gz := gzip.NewWriter(&buffer)
	_, err := gz.Write(bodyToCompress)
	if err != nil {
		return responseEcho(string(bodyToCompress))
	}
	if err := gz.Close(); err != nil {
		return responseEcho(string(bodyToCompress))
	}

	compressedBody := buffer.Bytes()
	contentLength := len(compressedBody)
	response := []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Encoding: gzip\r\nContent-Length: %d\r\n\r\n", contentLength))
	return append(response, compressedBody...)
}

func handleStaticFilesRequest(connectionObj net.Conn, req *Request, directoryPath string) {
	spliitedRequestedPath := strings.Split(req.Path, "/")
	sizeOfSplittedPath := len(spliitedRequestedPath)
	if sizeOfSplittedPath < 2 {
		connectionObj.Write(responseNotFound())
		return
	}

	if string(spliitedRequestedPath[1]) == "files" {
		fileName := spliitedRequestedPath[2]
		switch req.Method {
		case "GET":
			fileContents, err := os.ReadFile(path.Join(directoryPath, fileName))
			if err != nil {
				connectionObj.Write(responseNotFound())
			}
			connectionObj.Write(responseFileContent(fileContents))
			return
		case "POST":
			///write the file
			reqBodyContentLength, ok := req.Headers["content-length"]
			if !ok {
				connectionObj.Write(reponseBadRequest())
			}
			content_length, err := strconv.Atoi(reqBodyContentLength)
			if err != nil {
				connectionObj.Write(reponseBadRequest())
			}
			fileContent := req.Body[:content_length]
			os.WriteFile(path.Join(directoryPath, fileName), fileContent, 0644)
			connectionObj.Write([]byte(HTTP_CREATED_RESPONSE))
			//reponde with 201

		default:
			connectionObj.Write(responseNotFound())
			return
		}
	} else {
		connectionObj.Write(responseNotFound())
		return
	}

}

func contains(arr [][]byte, value []byte) bool {
	for _, val := range arr {
		if bytes.Equal(val, value) {
			return true
		}
	}
	return false
}

func closePersistentConnection(headers map[string]string) bool {
	value, exist := headers["connection"]
	if exist && strings.Trim(strings.ToLower(value), " ") == "close" {
		return true
	}

	return false
}
func readSocketData(connectionObj net.Conn, requestBufferQueue *[]byte) error {
	buf := make([]byte, MAX_REQUEST_SIZE)
	deadline := time.Now().Add(10 * time.Second)
	connectionObj.SetReadDeadline(deadline)
	n, err := connectionObj.Read(buf)
	if err != nil {
		return err
	}
	*requestBufferQueue = append(*requestBufferQueue, buf[:n]...)
	return nil
}

func processRequest(connectionObj net.Conn, req *Request) bool {
	closeConnection := closePersistentConnection(req.Headers)
	directoryPath := validateArgs()

	if directoryPath != "" {
		handleStaticFilesRequest(connectionObj, req, directoryPath)
		return closeConnection
	}
	splittedRequestPath := strings.Split(req.Path, "/")
	if req.Path == "/" {
		connectionObj.Write(responseOK())
		return closeConnection
	} else if len(splittedRequestPath) > 2 && splittedRequestPath[1] == "echo" {
		acceptEncodingHeader, exist := req.Headers["accept-encoding"]
		if !exist {
			connectionObj.Write(responseEcho(splittedRequestPath[2]))
			return closeConnection
		}
		clientAcceptedEncodings := bytes.Split([]byte(acceptEncodingHeader), []byte(","))
		for index := range clientAcceptedEncodings {
			clientAcceptedEncodings[index] = []byte(strings.Trim(string(clientAcceptedEncodings[index]), " "))
		}
		if contains(clientAcceptedEncodings, []byte("gzip")) {
			connectionObj.Write(responseCompressedBody([]byte(splittedRequestPath[2])))
		}
		connectionObj.Write(responseEcho(splittedRequestPath[2]))
	} else if splittedRequestPath[1] == "user-agent" {
		agent, exist := req.Headers["user-agent"]
		if !exist {
			log.Fatal("user-agent key does not exist")
		}
		connectionObj.Write(responseUserAgent(agent))
		return closeConnection
	} else {
		connectionObj.Write(responseNotFound())
		return closeConnection
	}
	return closeConnection
}

func handleConnection(connectionObj net.Conn) {
	var requestBufferQueue []byte
	for {
		err := readSocketData(connectionObj, &requestBufferQueue)
		if err != nil {
			fmt.Println("Error reading socket data:", err.Error())
			connectionObj.Close()
			return
		}
		index := bytes.Index(requestBufferQueue, []byte("\r\n\r\n"))
		if index == -1 {
			err := readSocketData(connectionObj, &requestBufferQueue)
			if err != nil {
				fmt.Println("Error reading socket data:", err.Error())
				connectionObj.Close()
				return
			}
			index = bytes.Index(requestBufferQueue, []byte("\r\n\r\n"))
		}
		requestBuffer := requestBufferQueue[:index+4]
		req, err := parseRequestLineAndHeaders(requestBuffer)
		if err != nil {
			fmt.Println("Error parsing request line and headers:", err.Error())
			connectionObj.Close()
			return
		}
		contentLengthStr, exist := req.Headers["content-length"]
		var contentLength int = 0
		if req.Method != "GET" && exist {
			contentLength, err = strconv.Atoi(contentLengthStr)
			if err != nil {
				fmt.Println("Error converting content length:", err.Error())
				connectionObj.Close()
				return
			}
			if requestBufferQueue[index+4:] == nil || len(requestBufferQueue[index+4:]) < contentLength {
				//repeat until we have the full body in the buffer
				err := readSocketData(connectionObj, &requestBufferQueue)
				if err != nil {
					fmt.Println("Error reading socket data:", err.Error())
					connectionObj.Close()
					return
				}
			}
			req.Body = requestBufferQueue[index+4 : index+4+contentLength]

		}
		closeConnection := processRequest(connectionObj, req)
		if closeConnection {
			connectionObj.Close()
			return
		}
		requestBufferQueue = requestBufferQueue[index+4+contentLength:]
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
			fmt.Println(err)
			continue
		}
		go handleConnection(conn)
	}
}
