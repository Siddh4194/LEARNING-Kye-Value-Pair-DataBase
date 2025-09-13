package store

import (
	"fmt"
	"sync"
)

type keyValuePairFunctions interface {
	Key() string
	Value() string
}

type keyValuePair struct {
	key   string
	value string
}

func (kv *keyValuePair) Key() string   { return kv.key }
func (kv *keyValuePair) Value() string { return kv.value }

func NewKeyValuePair(key string, value string) keyValuePairFunctions {
	return &keyValuePair{key: key, value: value}
}

type Store struct {
	mu sync.RWMutex
	data map[string]string
}

func NewStore() *Store {
	return &Store{data: make(map[string]string)}
}

func (s *Store) Put(key string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *Store) Get(key string) (keyValuePairFunctions, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if value, ok := s.data[key]; ok {
		return NewKeyValuePair(key, value), true
	}
	return nil, false
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer fmt.Println(key, " deleted")
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}