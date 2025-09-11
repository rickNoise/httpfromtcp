package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

const port = ":42069"

func main() {
	l, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	fmt.Println("Listening for TCP traffic on", port)
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}
		fmt.Println("Accepted connection from", conn.RemoteAddr())
		fmt.Println("====================================")

		linesChan := getLinesChannel(conn)
		for {
			line, ok := <-linesChan
			if !ok {
				fmt.Println("the connection has been closed")
				_ = conn.Close()
				break
			}
			fmt.Println(line)
		}
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)

	go func() {
		defer f.Close()
		defer close(lines)

		currentLine := ""
		for {
			buffer := make([]byte, 8)
			n, err := f.Read(buffer)

			// process any bytes we could read into buffer
			if n > 0 {
				str := string(buffer[:n])
				parts := strings.Split(str, "\n")
				for i := 0; i < len(parts)-1; i++ {
					lines <- fmt.Sprintf("%s%s", currentLine, parts[i])
					currentLine = ""
				}
				currentLine += parts[len(parts)-1]
			}

			// then handle EOF/errors
			if err != nil {
				if currentLine != "" {
					lines <- currentLine
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				break
			}
		}
	}()

	return lines
}
