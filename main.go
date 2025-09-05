package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const (
	inputFilePath = "messages.txt"
)

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	fmt.Printf("Reading data from %s\n", inputFilePath)
	fmt.Println("====================================")

	for line := range getLinesChannel(f) {
		fmt.Printf("read: %s\n", line)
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
