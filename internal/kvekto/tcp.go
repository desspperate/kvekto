package kvekto

import (
	"bufio"
	"context"
	"log"
	"net"
)

func (s Server) HandleConn(ctx context.Context, conn net.Conn) {
	defer func() {
		err := conn.Close()
		if err != nil {
			log.Printf("can not close conn: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		resp := s.dispatch(ctx, line)
		_, err = w.WriteString(resp + "\n")
		if err != nil {
			return
		}
		err = w.Flush()
		if err != nil {
			return
		}
	}
}
