package server

import (
	"fmt"
	"net"

	"github.com/bekasydev/mini-redis/internal/resp"
	"github.com/bekasydev/mini-redis/internal/store"
)

func dispatch(conn net.Conn, s *store.Store, arr []string) {
	cmd := arr[0]
	switch {
	case cmd == "ping":
		if len(arr) == 1 {
			resp.Encode(conn, "simple string", "PONG")
			return
		}
		resp.Encode(conn, "bulk string", arr[1])
	case cmd == "echo":
		if len(arr) != 2 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}
		resp.Encode(conn, "bulk string", arr[1])
	default:
		resp.Encode(conn, "error", fmt.Sprintf("unknown command %s", cmd))
	}
}
