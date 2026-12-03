package kvekto

import (
	"context"
	"strconv"
	"time"
)

func (s *Store) handleGet(_ context.Context, parts []string) (string, bool) {
	if len(parts) != 1 {
		return "you must specify key", false
	}
	v, ok := s.getV(parts[0])
	if !ok {
		return "no key", false
	}
	return v, true
}

func (s *Store) handleSet(_ context.Context, parts []string) (string, bool) {
	if len(parts) != 2 && len(parts) != 4 {
		return "you must specify key and value, optionally ttl", false
	}
	var (
		key   string
		value string
		ttl   time.Duration
	)
	key, value = parts[0], parts[1]
	if len(parts) == 4 {
		ex, nStr := parts[2], parts[3]
		var uom time.Duration
		if ex == "EX" {
			uom = time.Second
		} else if ex == "PX" {
			uom = time.Millisecond
		} else {
			return "ttl flag must be 'EX' or 'PX'", false
		}
		n, err := strconv.Atoi(nStr)
		if err != nil || n <= 0 {
			return "ttl time must be a positive integer", false
		}
		ttl = uom * time.Duration(n)
	}
	s.set(key, value, ttl)
	return "", true
}

func (s *Store) handleDel(_ context.Context, parts []string) (string, bool) {
	if len(parts) == 0 {
		return "you must specify at least one key", false
	}
	deleted := s.del(parts)
	return strconv.Itoa(deleted), true
}

func (s *Store) handleExpire(_ context.Context, _ []string) (string, bool) {
	return "NOT IMPL", false
}

func (s *Store) handleTTL(_ context.Context, parts []string) (string, bool) {
	if len(parts) != 1 {
		return "you must specify key", false
	}
	now := time.Now()
	v, ok := s.get(parts[0], now)
	if !ok {
		return "-2", true
	}
	if !v.ttlOn {
		return "-1", true
	}
	return strconv.FormatInt(int64(v.expiresAt.Sub(now).Seconds()), 10), true
}
