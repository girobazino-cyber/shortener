package main

import (
	"errors"
	"strings"
)

type StoreLinks interface {
	Get(code string) (string, bool)
	SaveNew(code, url string) bool
}

type Service struct {
	storage        StoreLinks
	serviceAddress string
}

func NewService(store StoreLinks, baseURL string) *Service {
	return &Service{storage: store, serviceAddress: baseURL}
}

var ErrInvalidURL = errors.New("Это не ссылка ")

func (s *Service) Shorten(long string) (string, error) {
	if !strings.HasPrefix(long, "http://") && !strings.HasPrefix(long, "https://") {
		return "", ErrInvalidURL
	}
	var code string
	for {
		code = randomCode(6)
		if s.storage.SaveNew(code, long) {
			break
		}
	}
	short := s.serviceAddress + code
	return short, nil
}

func (s *Service) Resolve(code string) (string, bool) {
	return s.storage.Get(code)
}
