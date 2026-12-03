package kvekto

import "context"

type Handler func(ctx context.Context, parts []string) (string, resultType)

type Server struct {
	store    *Store
	handlers map[string]Handler
}

func NewServer(s *Store) Server {
	var hs = map[string]Handler{
		"GET":    s.handleGet,
		"SET":    s.handleSet,
		"DEL":    s.handleDel,
		"EXPIRE": s.handleExpire,
		"TTL":    s.handleTtl,
	}

	return Server{
		store:    s,
		handlers: hs,
	}
}
