package store

import "fmt"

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
	data map[string]string
}

func NewStore() *Store {
	return &Store{data: make(map[string]string)}
}

func (s *Store) put(key string, value string) {
	s.data[key] = value
}

func (s *Store) get(key string) (keyValuePairFunctions, bool) {
	if value, ok := s.data[key]; ok {
		return NewKeyValuePair(key, value), true
	}
	return nil, false
}

func (s *Store) delete(key string) bool {
	defer fmt.Println(key, " deleted")
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}