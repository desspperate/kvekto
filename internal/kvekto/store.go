package kvekto

import (
	"sync"
	"time"
)

type Value struct {
	v         string
	ttlOn     bool
	expiresAt time.Time
}

type Store struct {
	m  map[string]Value
	mu sync.Mutex
}

func NewStore() *Store {
	return &Store{
		m: make(map[string]Value),
	}
}

func (s *Store) get(key string, now time.Time) (Value, bool) {
	s.mu.Lock()
	v, ok := s.m[key]
	s.mu.Unlock()
	if ok && (!v.ttlOn || v.expiresAt.After(now)) {
		return v, true
	}
	var zero Value
	return zero, false
}

func (s *Store) getV(key string) (string, bool) {
	v, ok := s.get(key, time.Now())
	return v.v, ok
}

func (s *Store) set(key string, value string, ttl time.Duration) {
	var expiresAt time.Time
	ttlOn := ttl != 0
	if ttlOn {
		expiresAt = time.Now().Add(ttl)
	}
	s.mu.Lock()
	s.m[key] = Value{
		v:         value,
		ttlOn:     ttlOn,
		expiresAt: expiresAt,
	}
	s.mu.Unlock()
}

func (s *Store) del(keys []string) int {
	s.mu.Lock()
	cnt := 0
	for _, key := range keys {
		if v, ok := s.m[key]; ok && (!v.ttlOn || v.expiresAt.After(time.Now())) {
			delete(s.m, key)
			cnt++
		}
	}
	s.mu.Unlock()
	return cnt
}
