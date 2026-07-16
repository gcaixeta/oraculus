package store

import (
	"sync"
	"time"
)

type Store struct {
	Dict map[string]Object
	mu   sync.RWMutex
}

type Object struct {
	Value     string
	ttl       time.Duration
	createdAt time.Time
}

func NewStore() *Store {
	store := &Store{Dict: make(map[string]Object)}
	go store.handleTtlExpiration()
	return store
}

func (s *Store) handleTtlExpiration() {
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		s.mu.Lock()
		for k, c := range s.Dict {
			if c.ttl == -1 {
				continue
			}

			if time.Now().After(c.createdAt.Add(c.ttl)) {
				delete(s.Dict, k)
			}
		}
		s.mu.Unlock()
	}
}

func (s *Store) SetWithExpiration(key, value string, ttlInSec int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Dict[key] = Object{
		Value:     value,
		ttl:       time.Second * time.Duration(ttlInSec),
		createdAt: time.Now(),
	}
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Dict[key] = Object{Value: value, ttl: -1}
}

func (s *Store) Get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Dict[key].Value
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Dict, key)
}
