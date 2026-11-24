package main

import (
	"fmt"
	"sync"
)

type Store struct {
	links map[string]string // код - длинная ссылка
	sync.Mutex
} // то из чего состоит наше хранилище

func NewStore() *Store {
	return &Store{links: make(map[string]string)}
}

func (s *Store) Save(code, url string) {
	s.Lock()
	defer s.Unlock()
	s.links[code] = url
}

var store = NewStore()

func main() {
	fmt.Println(store)
	store.Save("short", "long")
	fmt.Println(store)
}
