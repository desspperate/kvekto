package kvekto

import (
	"context"
	"log"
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
	ex map[string]struct{}
	mu sync.Mutex
}

func NewStore() *Store {
	st := &Store{
		m:  make(map[string]Value),
		ex: make(map[string]struct{}),
	}
	return st
}

func (s *Store) SweepLoop(ctx context.Context) {
	clock := time.NewTicker(time.Second / 10)
	defer clock.Stop()
	log.Println("store sweeper started")

	for {
		select {
		case <-ctx.Done():
			log.Println("store sweeper stopped")
			return
		case <-clock.C:
			s.mu.Lock()
			var (
				checked int
				expired []string
			)
			now := time.Now()
			for key := range s.ex {
				checked++
				v := s.m[key]
				if !v.expiresAt.After(now) {
					expired = append(expired, key)
				}
				if time.Since(now) > 30*time.Millisecond || (checked%20 == 0) && (float64(len(expired))/float64(checked) <= 0.25) {
					break
				}
			}
			for _, key := range expired {
				delete(s.m, key)
				delete(s.ex, key)
			}
			s.mu.Unlock()
		}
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
	if ttlOn {
		s.ex[key] = struct{}{}
	} else {
		delete(s.ex, key)
	}
}

func (s *Store) delLocked(keys []string) int {
	now := time.Now()
	cnt := 0
	for _, key := range keys {
		if v, ok := s.m[key]; ok && (!v.ttlOn || v.expiresAt.After(now)) {
			delete(s.m, key)
			delete(s.ex, key)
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
