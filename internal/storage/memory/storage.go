package memory

import (
	"log/slog"
	"shortener/internal/domain"
	"shortener/internal/storage"
	"sync"
	"time"
)

type Store struct {
	links   map[string]domain.Link
	linkTTL time.Duration
	mu      sync.RWMutex
}

func NewStore(ttl time.Duration) *Store {
	return &Store{links: make(map[string]domain.Link), linkTTL: ttl}
}

func (s *Store) GetURL(code string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.links[code]
	if !ok {
		return "", storage.ErrNotFound
	}
	l.LastSeen = time.Now()
	l.Visits++
	s.links[code] = l

	return l.URL, nil
}

func (s *Store) SaveNew(code, url string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	_, ok := s.links[code]
	if ok {
		return false, nil
	}
	l := domain.Link{
		URL:       url,
		LastSeen:  now,
		CreatedAt: now,
	}
	s.links[code] = l

	return true, nil
}

func (s *Store) GetLink(code string) (domain.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[code]
	if !ok {
		return domain.Link{}, storage.ErrNotFound
	}
	return domain.Link{
		URL:       l.URL,
		CreatedAt: l.CreatedAt,
		LastSeen:  l.LastSeen,
		Visits:    l.Visits,
	}, nil
}

func (s *Store) staleCrone() {
	countDeleted := 0
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for code, l := range s.links {
		if now.Sub(l.LastSeen) >= s.linkTTL {
			delete(s.links, code)
			countDeleted++
		}
	}
	if countDeleted > 0 {
		slog.Info("уборка: удалены неиспользуемые ссылки", "deleted", countDeleted)
	}
}

func (s *Store) Croner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		s.staleCrone()
	}
}

func (s *Store) RecordVisit(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return storage.ErrNotFound
	}
	l.Visits++
	l.LastSeen = time.Now()
	s.links[code] = l
	return nil
}
