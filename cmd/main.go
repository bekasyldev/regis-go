package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

var RESP_TYPES = map[string]string{
	"+":       "simple string",
	"-":       "error",
	":":       "integer",
	"$":       "bulk string",
	"$-1\r\n": "null",
	"*":       "arrays",
}

var COMMANDS = map[string]bool{
	"PING": true,
	"ECHO": true,
}

func main() {
	const addr = "127.0.0.1:6379"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	log.Println("listening on", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handle(conn)
	}

}

func handle(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf) // reads data from connection
		if err != nil {
			log.Fatal(err)
		}

		if n == 0 {
			continue
		}

		msg := string(buf[:n])
		arr := strings.Fields(msg)
		log.Print("message array", arr)

		parser(conn, arr)
	}
}

func parser(conn net.Conn, arr []string) {
	if !COMMANDS[arr[0]] {
		send(conn, "-ERR unknown command %s\r\n", arr[0])
		return
	}

	switch {
	case arr[0] == "PING":
		if len(arr) == 1 {
			send(conn, "%s", "PONG\r\n")
			return
		}
		send(conn, "%s\r\n", arr[1])
	default:
		send(conn, "%s\r\n", "dunno")
	}
}

func send(w io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(w, format, args...)
	return err
}
