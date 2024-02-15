package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:6379")
	if err != nil {
		fmt.Printf("Could not connect to server: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	serverReader := bufio.NewReader(conn)

	fmt.Println("Connected to gCache. Type PING, SET key val, or GET key:")
	for {
		fmt.Print("gcache> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "exit" || text == "quit" {
			break
		}

		if text == "" {
			continue
		}

		conn.Write([]byte(text + "\n"))

		resp, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Printf("Server disconnected: %v\n", err)
			return
		}
		
		fmt.Print(resp)
		// For bulk strings, read the value line as well
		if strings.HasPrefix(resp, "$") && !strings.Contains(resp, "-1") {
			valLine, _ := serverReader.ReadString('\n')
			fmt.Print(valLine)
		}
	}
}
