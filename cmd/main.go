package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

var resp_format = map[string]string{
	"simple string": "+%s\r\n",
	"error":         "-ERR %s\r\n",
	"bulk string":   "$%d\r\n%s\r\n",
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
			if errors.Is(err, net.ErrClosed) {
				log.Printf("the listener was closed %v", err)
				return
			}
			log.Printf("error when accepting connection %v", err)
			break
		}
		go handle(conn)
	}

}

func handle(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)    // reads data from connection
		if errors.Is(err, io.EOF) { // Ctrl-C
			break
		}

		msg := string(buf[:n])
		msg = strings.ToLower(msg)

		arr := strings.Fields(msg) // TODO: replace with parser
		if len(arr) == 0 {
			send(conn, "\r\n")
		} else {
			log.Print("message array", arr)
			dispatch(conn, arr)
		}

	}
}

func dispatch(conn net.Conn, arr []string) {
	switch {
	case arr[0] == "ping":
		if len(arr) == 1 {
			encode(conn, "simple string", "PONG")
			return
		}
		encode(conn, "bulk string", arr[1])
	case arr[0] == "echo":
		if len(arr) != 2 {
			encode(conn, "error", "wrong number of arguments for command")
			return
		}
		encode(conn, "bulk string", arr[1])
	default:
		encode(conn, "error", fmt.Sprintf("unknown command %s", arr[0]))
	}
}

func encode(conn net.Conn, encode_type, message string) {
	switch {
	case encode_type == "error":
		send(conn, resp_format[encode_type], message)
	case encode_type == "simple string":
		send(conn, resp_format[encode_type], message)
	case encode_type == "bulk string":
		send(conn, resp_format[encode_type], len(message), message)
	default:
		send(conn, resp_format[encode_type], "unknow encode type")
	}
}

func send(w io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(w, format, args...)
	return err
}
