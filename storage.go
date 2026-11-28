package main

import (
	"log/slog"
	"sync"
	"time"
)

type Link struct {
	url      string
	lastSeen time.Time
}

type Store struct {
	links map[string]Link // Код - длинная ссылка
	// В ключе - маленькая ссылка(код), в значении - большая ссылка
	linkTTL time.Duration
	mu      sync.RWMutex
}

func NewStore(ttl time.Duration) *Store {
	return &Store{links: make(map[string]Link), linkTTL: ttl}
}

func (s *Store) Get(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.links[code]
	if ok {
		l.lastSeen = time.Now()
		s.links[code] = l
	}

	return l.url, ok
}

func (s *Store) staleCrone() {
	countDeleted := 0
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for code, l := range s.links {
		if now.Sub(l.lastSeen) >= s.linkTTL {
			delete(s.links, code)
			countDeleted++
		}
	}
	if countDeleted > 0 {
		slog.Info("уборка: удалены неиспользуемые ссылки", "deleted", countDeleted)
	}
}

func (s *Store) croner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		s.staleCrone()
	}
}

func (s *Store) SaveNew(code, url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.links[code]
	if ok {
		return false
	}
	l := Link{
		url:      url,
		lastSeen: time.Now(),
	}
	s.links[code] = l
	return true
}
