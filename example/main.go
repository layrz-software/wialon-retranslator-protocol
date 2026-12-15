// Command example is a minimal TCP server that receives Wialon Retranslator
// packets, acknowledges them and prints a readable summary of each one.
//
// Usage:
//
//	go run . -port 20163
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"sync"
)

func main() {
	host := flag.String("host", "", "address to listen on (default: all interfaces)")
	port := flag.Int("port", 20163, "TCP port to listen on")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	err := serve(ctx, addr)
	stop()
	if err != nil {
		log.Fatal(err)
	}
}

// serve listens on addr and handles every connection in its own goroutine. It
// returns when ctx is cancelled, after closing the listener and all open
// connections.
func serve(ctx context.Context, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("listening on %s (Ctrl-C to stop)", ln.Addr())

	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		conns = map[net.Conn]struct{}{}
	)

	go func() {
		<-ctx.Done()
		log.Print("shutting down")
		_ = ln.Close()
		mu.Lock()
		for c := range conns {
			_ = c.Close()
		}
		mu.Unlock()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				wg.Wait()
				return nil
			}
			return err
		}
		mu.Lock()
		conns[conn] = struct{}{}
		mu.Unlock()

		wg.Add(1)
		go func() {
			defer wg.Done()
			handle(conn)
			mu.Lock()
			delete(conns, conn)
			mu.Unlock()
		}()
	}
}
