package server

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"github.com/bekasydev/mini-redis/internal/resp"
	"github.com/bekasydev/mini-redis/internal/store"
)

var ErrServerClosed = errors.New("server closed")

func Serve(ln net.Listener, s *store.Store) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return ErrServerClosed
			}
			return fmt.Errorf("error when accepting connection %v", err)
		}
		go handle(conn, s)
	}
}

func handle(conn net.Conn, s *store.Store) {
	defer conn.Close()

	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf) // recv data from connection
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("read: %v", err)
			}
			return
		}

		msg := string(buf[:n])
		msg = strings.ToLower(msg)

		arr := strings.Fields(msg) // TODO: replace with parser
		if len(arr) == 0 {
			resp.Send(conn, "\r\n")
		} else {
			log.Print("message array", arr)
			dispatch(conn, s, arr)
		}

	}
}
