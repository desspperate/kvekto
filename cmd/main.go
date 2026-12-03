package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/desspperate/kvekto/internal/kvekto"
)

func main() {
	port := 4300
	store := kvekto.NewStore()
	ctx := context.Background()
	go store.SweepLoop(ctx)
	server := kvekto.NewServer(store)

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("can not start listen: %v", err)
	}
	defer func(ln net.Listener) {
		err := ln.Close()
		if err != nil {
			log.Printf("can not close ln: %v", err)
		}
	}(ln)
	log.Printf("kvekto is listening on port %d", port)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("can not accept connection: %v", err)
			continue
		}
		go server.HandleConn(context.Background(), conn)
	}
}
