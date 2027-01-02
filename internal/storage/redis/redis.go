package redis

import (
	"context"
	"errors"
	"shortener/internal/domain"
	"shortener/internal/storage"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore реализует хранилище ссылок на базе бд Redis.
// Каждая ссылка - хеш link:code с полями url, visits, created_at, last_visit.
type RedisStore struct {
	rdb *redis.Client // Клиент для подключения к Redis.
	ttl time.Duration // Время жизни ссылки с момента последнего перехода
	// (по истечении Redis удаляет запись автоматически).
}

func linkKey(code string) string {
	return "link:" + code
}

func NewRedisStore(addr string, ttl time.Duration) *RedisStore {
	client := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisStore{rdb: client, ttl: ttl}
}

// SaveNew сохраняет ссылку одним хешем и ставит срок жизни.
func (r *RedisStore) SaveNew(code, url string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	// HSetNX работает атомарно и защищает от гонок: проверяет, что поля "url" ещё нет,
	// и записывает его за одну операцию. Если поле уже существует, вернётся false.
	// Атомарность (от греч. atomos — «неделимый») — это свойство операции выполняться как единое неразрывное целое:
	// либо она выполняется полностью от начала до конца без вмешательства других процессов, либо не выполняется вообще.
	saved, err := r.rdb.HSetNX(ctx, linkKey(code), "url", url).Result()
	if err != nil {
		return false, err
	}

	if !saved {
		return false, nil
	}

	now := time.Now().Format(time.RFC3339)
	err = r.rdb.HSet(ctx, linkKey(code), "created_at", now, "last_visit", now, "visits", 0).Err()

	if err != nil {
		return false, err
	}

	err = r.rdb.Expire(ctx, linkKey(code), r.ttl).Err()

	if err != nil {
		return false, err
	}

	return true, nil
}

// GetURL возвращает исходный URL по короткому коду.
// При успешном поиске увеличивает счётчик visits, обновляет last_visit и продлевает TTL.
func (r *RedisStore) GetURL(code string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	// Expire обновляет ttl, плюсом проверяет что ключ вообще есть.
	// Если продлевать в конце, ключ может истечь между командами, поэтому Expire в начало.
	ok, err := r.rdb.Expire(ctx, linkKey(code), r.ttl).Result()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", storage.ErrNotFound
	}
	// В redis отсутствие ключа или поля возвращается как ошибка redis.Nil, а не пустая строка.
	url, err := r.rdb.HGet(ctx, linkKey(code), "url").Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", storage.ErrNotFound
		}
		return "", err
	}
	err = r.rdb.HIncrBy(ctx, linkKey(code), "visits", 1).Err()
	if err != nil {
		return "", err
	}
	now := time.Now().Format(time.RFC3339)
	err = r.rdb.HSet(ctx, linkKey(code), "last_visit", now).Err()
	if err != nil {
		return "", err
	}

	return url, nil
}

// GetLink возвращает статистику переходов по короткому коду.
// Не обновляет счётчик просмотров, время визита и TTL ключа.
func (r *RedisStore) GetLink(code string) (domain.Link, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	// HGetAll для несуществующего ключа возвращает пустую не nil мапу,
	// поэтому проверяем len(st).
	st, err := r.rdb.HGetAll(ctx, linkKey(code)).Result()
	if err != nil {
		return domain.Link{}, err
	}

	if len(st) == 0 {
		return domain.Link{}, storage.ErrNotFound
	}

	visits, err := strconv.Atoi(st["visits"])
	if err != nil {
		return domain.Link{}, err
	}

	createdAt, err := time.Parse(time.RFC3339, st["created_at"])
	if err != nil {
		return domain.Link{}, err
	}

	lastVisit, err := time.Parse(time.RFC3339, st["last_visit"])
	if err != nil {
		return domain.Link{}, err
	}

	stats := domain.Link{
		URL:       st["url"],
		Visits:    visits,
		CreatedAt: createdAt,
		LastSeen:  lastVisit,
	}

	return stats, nil
}

func (r *RedisStore) RecordVisit(code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	ok, err := r.rdb.Expire(ctx, linkKey(code), r.ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return storage.ErrNotFound
	}

	err = r.rdb.HIncrBy(ctx, linkKey(code), "visits", 1).Err()
	if err != nil {
		return err
	}
	now := time.Now().Format(time.RFC3339)
	err = r.rdb.HSet(ctx, linkKey(code), "last_visit", now).Err()
	if err != nil {
		return err
	}

	return nil

}
