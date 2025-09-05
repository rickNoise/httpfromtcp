package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

const inputFilePath = "messages.txt"

func main() {
	file, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	fmt.Printf("Reading data from %s\n", inputFilePath)
	fmt.Println("====================================")

	chunkSizeInBytes := 8
	for {
		data := make([]byte, chunkSizeInBytes)
		count, err := file.Read(data)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			fmt.Printf("error: %s\n", err.Error())
			log.Fatal(err)
		}
		str := string(data[:count])
		fmt.Printf("read: %s\n", str)
	}
}
