package kvekto

import (
	"context"
	"time"
)

type Handler func(ctx context.Context, parts []string) (string, resultType)

type Commands struct {
	store    *Store
	handlers map[string]Handler
}

func NewCommands(st *Store) *Commands {
	c := &Commands{
		store: st,
	}
	hs := map[string]Handler{
		"GET":     c.handleGet,
		"SET":     c.handleSet,
		"DEL":     c.handleDel,
		"EXPIRE":  c.handleExpire(time.Second),
		"TTL":     c.handleTtl(time.Second),
		"PEXPIRE": c.handleExpire(time.Millisecond),
		"PTTL":    c.handleTtl(time.Millisecond),
		"PERSIST": c.handlePersist,
	}
	c.handlers = hs
	return c
}

func (c *Commands) lookup(key string) (Handler, bool) {
	h, ok := c.handlers[key]
	return h, ok
}
