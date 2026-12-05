package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type LinkRepository interface {
	// Get возвращает длинную ссылку по коду и засчитывает переход.
	// url, nil - нашлось; "", ErrNotFound - такого кода нет; "", err - хранилище сломалось или недоступно.
	Get(code string) (string, error)
	// SaveNew сохраняет длинную ссылку по указанному коду фиксируя время создания
	// и начальное время последнего использования.
	// true, nil - ссылка успешно сохранилась; false, nil - код занят, попробуй другой; false, err - хранилище сломалось или недоступно.
	SaveNew(code, url string) (bool, error)
	// GetStat возвращает статистику ссылки по коду.
	// Stats, nil - статистика успешно прочитана и передана; Stats{}, ErrNotFound - такого кода нет; Stats{}, err - хранилище сломалось или недоступно.
	// Не засчитывает переход и жизнь ссылки не продлевает.
	GetStat(code string) (Stats, error)
}

var ErrNotFound = errors.New("строк не нашлось")

type Service struct {
	storage        LinkRepository
	serviceAddress string
}

type Stats struct {
	URL       string    `json:"url"`
	Visits    int       `json:"visits"`
	CreatedAt time.Time `json:"createdAt"`
	LastVisit time.Time `json:"lastVisit"`
}

func NewService(store LinkRepository, baseURL string) *Service {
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
		ok, err := s.storage.SaveNew(code, long)
		if err != nil {
			return "", fmt.Errorf("сохранение ссылки: %w", err)
		}
		if ok {
			short := s.serviceAddress + code
			return short, nil
		}
	}
	return "", ErrNoFreeCode

}

func (s *Service) Stats(code string) (Stats, error) {
	return s.storage.GetStat(code)
}

func (s *Service) Resolve(code string) (string, error) {
	return s.storage.Get(code)
}
