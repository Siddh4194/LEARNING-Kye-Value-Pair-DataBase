package store

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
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
	aof *os.File
}

func NewStore() *Store {
	backupfileName,err := ReadKeyFromConfig("backupfile")
	fmt.Println("Backup file name from config:", backupfileName)
	if err != nil || backupfileName == "" {
		backupfileName = "backup.aof"
	}
	
	aof,err := os.OpenFile(backupfileName,os.O_APPEND|os.O_RDWR|os.O_CREATE,0644)
	if err != nil {
		log.Println("Error opening AOF file:", err)
	}

	s := &Store{
		data: make(map[string]string),
		aof:aof,
	}
	s.readAof()
	return s
}

func (s *Store) writeAOF(command string, key string, value string) {
	line := ""
	if command == "SET" {
		line = fmt.Sprintf("SET %s %s \n",key,value);
	} else if command == "DEL" {
		line = fmt.Sprintf("DEL %s \n",key);
	}
    if _, err := s.aof.WriteString((line)); err != nil {
		log.Println("Error writing to AOF file:", err)
	}
	s.aof.Sync()
}

func (s *Store) Put(key string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.data[key] == value {
		log.Println("No change for key:", key)
		return
	}	
	
	log.Println("storing:", key)
	s.data[key] = value
	s.writeAOF("SET",key,value)
}

func (s *Store) Get(key string) (keyValuePairFunctions, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if value, ok := s.data[key]; ok {
		log.Printf("get key : %s : %s", key,value)
		return NewKeyValuePair(key, value), true
	}
	return nil, false
}

func (s *Store) Delete(key string) (bool,error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer log.Println(key, " deleted")
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		s.writeAOF("DEL",key,"")
		return true, nil
	}
	return false, errors.New("key not found")
}

func (s *Store) readAof() {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer log.Println("AOF loaded")

	s.aof.Seek(0,0)
	scanner := bufio.NewScanner(s.aof)
	for scanner.Scan() {
		line := scanner.Text()
		log.Println("AOF line:", line)
		var command, key, value string
		if _, err := fmt.Sscanf(line, "%s %s %s", &command, &key, &value); err != nil {
			log.Println("Error reading AOF line:", err)
			continue
		}
		log.Println("Parsed AOF - Command:", command, "Key:", key, "Value:", value)
		if command == "SET" {
			s.data[key] = value
		} else if command == "DEL" {
			delete(s.data,key)
		}
	}
}