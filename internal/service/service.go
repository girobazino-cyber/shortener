package service

import (
	"errors"
	"fmt"
	"log/slog"
	"shortener/internal/domain"
	"shortener/internal/storage"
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
	// RecordVisit засчитывает переход по коду: visits +1 и время последнего визита.
	// Возвращает domain.ErrNotFound, если ссылки нет или она истекла.
	RecordVisit(code string) error

	GetLink(code string) (domain.Link, error)
}

// LinkCache хранит пары code->url чтобы не ходить в базу.
type LinkCache interface {
	Get(code string) (string, bool)
	Set(code, url string)
}

// VisitPublisher отправляет события о переходах в брокер, чтобы засчитывать их асинхронно.
type VisitPublisher interface {
	// PublishVisit отправляет событие о переходе по ссылке.
	// nil - событие успешно отправлено; err - брокер недоступен или произошла ошибка при публикации.
	PublishVisit(code string) error
}

type LinkService struct {
	cache     LinkCache
	storage   LinkRepository
	publisher VisitPublisher
}

// syncVisits засчитывает переход сразу в хранилище, без брокера.
type syncVisits struct {
	storage LinkRepository
}

func (v syncVisits) PublishVisit(code string) error {
	return v.storage.RecordVisit(code)
}

func NewLinkService(store LinkRepository, cache LinkCache, publisher VisitPublisher) *LinkService {
	if publisher == nil {
		publisher = syncVisits{storage: store}
	}
	return &LinkService{storage: store, cache: cache, publisher: publisher}
}

const maxAttempts = 10

var ErrInvalidURL = errors.New("это не ссылка")
var ErrNoFreeCode = errors.New("виноват сервис, не смог найти свободный код")
var ErrLinkNotFound = errors.New("ссылка не найдена")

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

	link, err := s.storage.GetLink(code)
	if errors.Is(err, storage.ErrNotFound) {
		return domain.Link{}, ErrLinkNotFound
	}
	if err != nil {
		return domain.Link{}, fmt.Errorf("чтение ссылки: %w", err)
	}
	return link, nil
}

func (s *LinkService) Resolve(code string) (string, error) {
	url, ok := s.cache.Get(code)
	if ok {
		slog.Debug("кэш: попадание", "code", code)
		err := s.publisher.PublishVisit(code)
		if errors.Is(err, storage.ErrNotFound) {
			return "", ErrLinkNotFound
		}
		if err != nil {
			slog.Warn("не удалось опубликовать событие перехода", "code", code, "err", err)
		}
		return url, nil
	}
	slog.Debug("кэш: промах", "code", code)
	url, err := s.storage.GetURL(code)
	if errors.Is(err, storage.ErrNotFound) {
		return "", ErrLinkNotFound
	}
	if err != nil {
		return "", fmt.Errorf("получение ссылки: %w", err)
	}
	s.cache.Set(code, url)
	return url, nil
}
