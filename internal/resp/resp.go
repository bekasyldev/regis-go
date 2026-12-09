package resp

import (
	"fmt"
	"io"
	"net"
)

var resp_format = map[string]string{
	"simple string": "+%s\r\n",
	"error":         "-ERR %s\r\n",
	"bulk string":   "$%d\r\n%s\r\n",
	"null":          "$-1\r\n",
	"integer":       ":%s\r\n",
}

func Encode(conn net.Conn, encode_type, message string) {
	switch {
	case encode_type == "error":
		Send(conn, resp_format[encode_type], message)
	case encode_type == "simple string":
		Send(conn, resp_format[encode_type], message)
	case encode_type == "bulk string":
		Send(conn, resp_format[encode_type], len(message), message)
	case encode_type == "null":
		io.WriteString(conn, resp_format[encode_type])
	case encode_type == "integer":
		Send(conn, resp_format[encode_type], message)
	default:
		Send(conn, resp_format[encode_type], "unknow encode type")
	}
}

func Send(w io.Writer, format string, args ...any) error {
	_, err := fmt.Fprintf(w, format, args...) // send
	return err
}
