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
	inputFilePath    = "messages.txt"
	chunkSizeInBytes = 8
)

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	fmt.Printf("Reading data from %s\n", inputFilePath)
	fmt.Println("====================================")

	currentLine := ""
	for {
		buffer := make([]byte, chunkSizeInBytes)
		n, err := f.Read(buffer)

		// process any bytes we could read into buffer
		if n > 0 {
			str := string(buffer[:n])
			parts := strings.Split(str, "\n")
			for i := 0; i < len(parts)-1; i++ {
				fmt.Printf("read: %s%s\n", currentLine, parts[i])
				currentLine = ""
			}
			currentLine += parts[len(parts)-1]
		}

		// then handle EOF/errors
		if err != nil {
			if currentLine != "" {
				fmt.Printf("read: %s\n", currentLine)
			}
			if errors.Is(err, io.EOF) {
				break
			}
			fmt.Printf("error: %s\n", err.Error())
			break
		}
	}
}
