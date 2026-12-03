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

func (s *Store) getLocked(key string, now time.Time) (Value, bool) {
	v, ok := s.m[key]
	if ok && (!v.ttlOn || v.expiresAt.After(now)) {
		return v, true
	}
	var zero Value
	return zero, false
}

func (s *Store) getVLocked(key string) (string, bool) {
	v, ok := s.getLocked(key, time.Now())
	return v.v, ok
}

func (s *Store) setLocked(key string, value string, expiresAt time.Time, ttlOn bool) {
	s.m[key] = Value{
		v:         value,
		ttlOn:     ttlOn,
		expiresAt: expiresAt,
	}
}

func (s *Store) delLocked(keys []string) int {
	now := time.Now()
	cnt := 0
	for _, key := range keys {
		if v, ok := s.m[key]; ok && (!v.ttlOn || v.expiresAt.After(now)) {
			delete(s.m, key)
			cnt++
		}
	}
	return cnt
}

func (s *Store) underLock(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}

func (s *Store) get(key string, now time.Time) (Value, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(key, now)
}

func (s *Store) getV(key string) (string, bool) {
	v, ok := s.get(key, time.Now())
	return v.v, ok
}

func (s *Store) set(key string, value string, expiresAt time.Time, ttlOn bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setLocked(key, value, expiresAt, ttlOn)
}

func (s *Store) del(keys []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.delLocked(keys)
}
