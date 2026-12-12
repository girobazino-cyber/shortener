package service

import (
	"errors"
	"fmt"
	"shortener/internal/domain"
	"strings"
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
	GetStat(code string) (domain.Stats, error)
}

// LinkCache хранит пары code->url чтобы не ходить в базу.
type LinkCache interface {
	Get(code string) (string, bool)
	Set(code, url string)
}

type Service struct {
	storage        LinkRepository
	serviceAddress string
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

func (s *Service) Stats(code string) (domain.Stats, error) {
	return s.storage.GetStat(code)
}

func (s *Service) Resolve(code string) (string, error) {
	return s.storage.Get(code)
}
