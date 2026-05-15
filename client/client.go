package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	// Connect to the server
	conn, err := net.Dial("tcp", "localhost:6379")
	if err != nil {
		fmt.Printf("Error: Could not connect to server at localhost:6379. Is it running?\n")
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Println("Welcome to the Mini KV Store CLI.")
	fmt.Println("Commands: SET <key> <value>, GET <key>, DELETE <key>, QUIT")

	reader := bufio.NewReader(os.Stdin)
	serverReader := bufio.NewReader(conn)

	for {
		fmt.Print("kv> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if strings.ToUpper(input) == "QUIT" {
			fmt.Fprintf(conn, "QUIT\n")
			break
		}

		// Send command to server
		fmt.Fprintf(conn, "%s\n", input)

		// Read response from server
		response, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Println("Connection lost.")
			break
		}
		fmt.Print(response)
	}
}
