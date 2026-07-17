package store

import (
	"fmt"
	"sync"
	"time"
)

type Store struct {
	dict map[string]*Object
	mu   sync.RWMutex
}

type Object struct {
	value     string
	ttl       time.Duration
	hasTtl    bool
	createdAt time.Time
}

func (o *Object) IsExpired() bool {
	return time.Now().After(o.createdAt.Add(o.ttl))
}

func NewStore() *Store {
	store := &Store{dict: make(map[string]*Object)}
	go store.handleExpirations()
	return store
}

func (s *Store) handleExpirations() {
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		s.mu.Lock()
		for k, obj := range s.dict {
			if obj.hasTtl {
				if obj.IsExpired() {
					delete(s.dict, k)
				}
			}
		}
		s.mu.Unlock()
	}
}

func (s *Store) SetWithExpiration(key, value string, ttl int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	obj := &Object{
		value:     value,
		hasTtl:    true,
		ttl:       time.Second * time.Duration(ttl),
		createdAt: time.Now(),
	}

	s.dict[key] = obj
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	obj := &Object{
		value:     value,
		hasTtl:    false,
		createdAt: time.Now(),
	}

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

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.dict[key]
	if !ok {
		fmt.Println("The informed key doesn't exist:", key)
		return false
	}

	delete(s.dict, key)

	fmt.Println("The key was deleted:", key)
	return true
}
