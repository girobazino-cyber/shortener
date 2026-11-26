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

const maxAttempts = 10

var ErrInvalidURL = errors.New("это не ссылка")
var ErrNoFreeCode = errors.New("виноват сервис, не смог найти свободный код")

func (s *Service) Shorten(long string) (string, error) {
	if !strings.HasPrefix(long, "http://") && !strings.HasPrefix(long, "https://") {
		return "", ErrInvalidURL
	}
	for range maxAttempts {
		code := randomCode(6)
		if s.storage.SaveNew(code, long) {
			short := s.serviceAddress + code
			return short, nil
		}
	}
	return "", ErrNoFreeCode

}

func (s *Service) Resolve(code string) (string, bool) {
	return s.storage.Get(code)
}
