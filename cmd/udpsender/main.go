package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

const addr = "localhost:42069"

func main() {
	// resolve the target address
	raddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// prepare a UDP connection
	conn, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer conn.Close()

	// create a new reader that reads from stdin
	r := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		line, err := r.ReadString('\n')
		if err != nil {
			fmt.Printf("error reading input: %v\n", err)
		}

		_, err = conn.Write([]byte(line))
		if err != nil {
			fmt.Printf("error writing %s to conn\n", line)
		}
	}
}
