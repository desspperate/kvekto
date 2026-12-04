package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/desspperate/kvekto/internal/kvekto"
)

func main() {
	var wg sync.WaitGroup
	port := flag.Int("port", 1030, "port to listen on") // quecto - 10^-30
	flag.Parse()
	store := kvekto.NewStore()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	wg.Go(func() { store.SweepLoop(ctx) })
	commands := kvekto.NewCommands(store)
	server := kvekto.NewServer(commands)

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("can not start listen: %v", err)
	}
	context.AfterFunc(ctx, func() {
		err := ln.Close()
		if err != nil {
			log.Printf("can not close ln: %v", err)
		}
	})
	log.Printf("kvekto is listening on port %d", *port)
	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			log.Println("server stop listening")
			break
		}
		if err != nil {
			log.Printf("can not accept connection: %v", err)
			continue
		}
		wg.Go(func() { server.HandleConn(ctx, conn) })
	}
	wg.Wait()
	log.Println("server gracefully shut down")
}
