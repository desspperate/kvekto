package kvekto

import (
	"context"
	"time"
)

type Handler func(ctx context.Context, parts []string) (string, resultType)

type Server struct {
	store    *Store
	handlers map[string]Handler
}

func NewServer(s *Store) Server {
	var hs = map[string]Handler{
		"GET":     s.handleGet,
		"SET":     s.handleSet,
		"DEL":     s.handleDel,
		"EXPIRE":  s.handleExpire(time.Second),
		"TTL":     s.handleTtl(time.Second),
		"PEXPIRE": s.handleExpire(time.Millisecond),
		"PTTL":    s.handleTtl(time.Millisecond),
		"PERSIST": s.handlePersist,
	}

	return Server{
		store:    s,
		handlers: hs,
	}
}
