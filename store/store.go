package store

import (
	"sync"
	"time"
)

type Store struct {
	dict map[string]*Object
	mu   sync.RWMutex
}

type Object struct {
	value  string
	ttl    time.Duration
	hasTtl bool
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	obj := &Object{value: value, hasTtl: false}
	s.dict[key] = obj
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	obj, ok := s.dict[key]
	if !ok {
		return "", false
	}

	return obj.value, true
}
