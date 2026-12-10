package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/bekasydev/mini-redis/internal/resp"
	"github.com/bekasydev/mini-redis/internal/store"
)

func dispatch(conn net.Conn, s *store.Store, arr []string) {
	cmd := arr[0]
	switch {
	case strings.EqualFold(cmd, "PING"):
		if len(arr) == 1 {
			resp.Encode(conn, "simple string", "PONG")
			return
		}
		resp.Encode(conn, "bulk string", arr[1])
	case strings.EqualFold(cmd, "ECHO"):
		if len(arr) != 2 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}
		resp.Encode(conn, "bulk string", arr[1])
	case strings.EqualFold(cmd, "SET"):
		argCount := len(arr)

		if argCount < 3 || argCount > 5 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}

		args := store.Arguments{}

		if argCount == 4 {
			args = store.Arguments{
				Cmd: arr[3],
			}
		}

		if argCount == 5 {
			t, err := strconv.Atoi(arr[4])
			if err != nil {
				resp.Encode(conn, "error", fmt.Sprintf("invalid invalid expire time in %s command", cmd))
				return
			}
			args = store.Arguments{
				Cmd:  arr[3],
				Time: t,
			}
		}

		err := s.SET(context.Background(), arr[1], arr[2], args)
		if err != nil {
			handleStoreErr(conn, cmd, err)
			return
		}
		resp.Encode(conn, "simple string", "OK")
	case strings.EqualFold(cmd, "GET"):
		if len(arr) != 2 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}

		val, err := s.GET(context.Background(), arr[1])
		if err != nil {
			handleStoreErr(conn, cmd, err)
			return
		}
		resp.Encode(conn, "bulk string", val)
	case strings.EqualFold(cmd, "DEL"):
		if len(arr) < 2 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}

		num := s.DEL(context.Background(), arr[1:]) // index 0 is command
		deleted := strconv.Itoa(num)
		resp.Encode(conn, "integer", deleted)
	case strings.EqualFold(cmd, "EXISTS"):
		if len(arr) < 2 {
			resp.Encode(conn, "error", "wrong number of arguments for command")
			return
		}

		num := s.EXISTS(context.Background(), arr[1:]) // index 0 is command
		exists := strconv.Itoa(num)
		resp.Encode(conn, "integer", exists)

	default:
		resp.Encode(conn, "error", fmt.Sprintf("unknown command %s", cmd))
	}
}

func handleStoreErr(conn net.Conn, cmd string, err error) {
	switch {
	case errors.Is(err, store.ErrKeyExsits), errors.Is(err, store.ErrKeyNotExist):
		resp.Encode(conn, "null", "")
	case errors.Is(err, store.ErrInvlaidTime):
		resp.Encode(conn, "error", fmt.Sprintf("invalid expire time in '%s' command", cmd))
	case errors.Is(err, store.ErrSyntax):
		resp.Encode(conn, "error", "syntax error")
	default:
		resp.Encode(conn, "error", err.Error())
	}
}
