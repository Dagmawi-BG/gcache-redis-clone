package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
	"gcache-redis-clone/cache"
)

func main() {
	c := cache.New()
	port := "6379"
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Printf("Failed to bind to port %s: %v\n", port, err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Printf("gCache server listening on port %s...\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(conn, c)
	}
}

func handleConnection(conn net.Conn, c *cache.Cache) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		line := strings.TrimSpace(message)
		parts := strings.Split(line, " ")
		if len(parts) == 0 || parts[0] == "" {
			continue
		}

		cmd := strings.ToUpper(parts[0])
		switch cmd {
		case "PING":
			conn.Write([]byte("+PONG\r\n"))
		case "SET":
			if len(parts) < 3 {
				conn.Write([]byte("-ERR wrong number of arguments for 'set' command\r\n"))
				continue
			}
			key := parts[1]
			val := parts[2]
			var duration time.Duration
			if len(parts) >= 5 && strings.ToUpper(parts[3]) == "EX" {
				seconds := 0
				fmt.Sscanf(parts[4], "%d", &seconds)
				duration = time.Duration(seconds) * time.Second
			}
			c.Set(key, val, duration)
			conn.Write([]byte("+OK\r\n"))
		case "GET":
			if len(parts) != 2 {
				conn.Write([]byte("-ERR wrong number of arguments for 'get' command\r\n"))
				continue
			}
			val, found := c.Get(parts[1])
			if !found {
				conn.Write([]byte("$-1\r\n"))
			} else {
				conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(val), val)))
			}
		case "DEL":
			if len(parts) != 2 {
				conn.Write([]byte("-ERR wrong number of arguments for 'del' command\r\n"))
				continue
			}
			deleted := c.Delete(parts[1])
			if deleted {
				conn.Write([]byte(":1\r\n"))
			} else {
				conn.Write([]byte(":0\r\n"))
			}
		case "KEYS":
			keys := c.Keys()
			conn.Write([]byte(fmt.Sprintf("*%d\r\n", len(keys))))
			for _, k := range keys {
				conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(k), k)))
			}
		default:
			conn.Write([]byte("-ERR unknown command\r\n"))
		}
	}
}
