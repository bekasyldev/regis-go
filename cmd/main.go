package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/bekasydev/mini-redis/internal/server"
	"github.com/bekasydev/mini-redis/internal/store"
)

func main() {
	const addr = "127.0.0.1:6379"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	log.Println("listening on", addr)

	st := store.NewStore()
	defer st.Stop()

	// Close the listener on Ctrl-C
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	if err := server.Serve(ln, st); !errors.Is(err, server.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Println("shut down")
}
