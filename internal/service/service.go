package service

import (
	"errors"
	"fmt"
	"shortener/internal/domain"
	"strings"
)

type LinkRepository interface {
	// GetURL возвращает длинную ссылку по коду и засчитывает переход.
	// url, nil - нашлось; "", ErrNotFound - такого кода нет; "", err - хранилище сломалось или недоступно.
	GetURL(code string) (string, error)
	// SaveNew сохраняет длинную ссылку по указанному коду фиксируя время создания
	// и начальное время последнего использования.
	// true, nil - ссылка успешно сохранилась; false, nil - код занят, попробуй другой; false, err - хранилище сломалось или недоступно.
	SaveNew(code, url string) (bool, error)
	// GetLink возвращает ссылку по коду.
	// Link, nil - ссылка успешно прочитана и передана; Link{}, ErrNotFound - такого кода нет; Link{}, err - хранилище сломалось или недоступно.
	// Не засчитывает переход и жизнь ссылки не продлевает.
	GetLink(code string) (domain.Link, error)
}

type LinkService struct {
	storage LinkRepository
}

func NewLinkService(store LinkRepository) *LinkService {
	return &LinkService{storage: store}
}

const maxAttempts = 10

var ErrInvalidURL = errors.New("это не ссылка")
var ErrNoFreeCode = errors.New("виноват сервис, не смог найти свободный код")

func (s *LinkService) Shorten(long string) (string, error) {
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
			return code, nil
		}
	}
	return "", ErrNoFreeCode
}

func (s *LinkService) GetLink(code string) (domain.Link, error) {
	return s.storage.GetLink(code)
}

func (s *LinkService) Resolve(code string) (string, error) {
	return s.storage.GetURL(code)
}
