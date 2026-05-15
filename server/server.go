package main

import (
	"bufio"
	"fmt"
	"kvstore/store"
	"net"
	"strings"
)

func main() {
	// Initialize store with persistence file
	s, err := store.NewStore("data.log")
	if err != nil {
		fmt.Printf("Error initializing store: %v\n", err)
		return
	}
	defer s.Close()

	// Listen on TCP port 6379
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		return
	}
	defer listener.Close()

	fmt.Println("KV Store server listening on :6379...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Error accepting connection: %v\n", err)
			continue
		}
		go handleConnection(conn, s)
	}
}

func handleConnection(conn net.Conn, s *store.Store) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, " ", 3)
		cmd := strings.ToUpper(parts[0])

		switch cmd {
		case "GET":
			if len(parts) < 2 {
				conn.Write([]byte("ERR: Usage: GET <key>\n"))
				continue
			}
			val, ok := s.Get(parts[1])
			if ok {
				conn.Write([]byte(val + "\n"))
			} else {
				conn.Write([]byte("(nil)\n"))
			}

		case "SET":
			if len(parts) < 3 {
				conn.Write([]byte("ERR: Usage: SET <key> <value>\n"))
				continue
			}
			if err := s.Set(parts[1], parts[2]); err != nil {
				conn.Write([]byte("ERR: " + err.Error() + "\n"))
			} else {
				conn.Write([]byte("OK\n"))
			}

		case "DELETE":
			if len(parts) < 2 {
				conn.Write([]byte("ERR: Usage: DELETE <key>\n"))
				continue
			}
			if err := s.Delete(parts[1]); err != nil {
				conn.Write([]byte("ERR: " + err.Error() + "\n"))
			} else {
				conn.Write([]byte("OK\n"))
			}

		case "QUIT":
			conn.Write([]byte("Bye\n"))
			return

		default:
			conn.Write([]byte("ERR: Unknown command '" + cmd + "'\n"))
		}
	}
}
