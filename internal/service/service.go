package service

import (
	"errors"
	"fmt"
	"log/slog"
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
	// RecordVisit засчитывает переход по коду: visits +1 и время последнего визита.
	// Возвращает domain.ErrNotFound, если ссылки нет или она истекла.
	RecordVisit(code string) error
}

// LinkCache хранит пары code->url чтобы не ходить в базу.
type LinkCache interface {
	Get(code string) (string, bool)
	Set(code, url string)
}

type Service struct {
	storage        LinkRepository
	cache          LinkCache
	serviceAddress string
}

func NewService(store LinkRepository, baseURL string, cache LinkCache) *Service {
	return &Service{
		storage:        store,
		serviceAddress: baseURL,
		cache:          cache}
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
	url, ok := s.cache.Get(code)
	if ok {
		slog.Debug("кэш: попадание", "code", code)
		err := s.storage.RecordVisit(code)
		if err != nil {
			return "", err
		}
		return url, nil
	}
	slog.Debug("кэш: промах", "code", code)
	url, err := s.storage.Get(code)
	if err != nil {
		return "", err
	}
	s.cache.Set(code, url)
	return url, nil
}
