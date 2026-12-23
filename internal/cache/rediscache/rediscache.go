package rediscache

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
	ttl time.Duration
}

func key(code string) string {
	return "cache:" + code
}

func New(rdb *redis.Client, ttl time.Duration) *Cache {
	return &Cache{rdb: rdb, ttl: ttl}
}

func (r *Cache) Set(code, url string) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := r.rdb.Set(ctx, key(code), url, r.ttl).Err()
	if err != nil {
		slog.Warn("не удалось записать ссылку в кэш", "code", code, "err", err)
	}
}

func (r *Cache) Get(code string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	url, err := r.rdb.Get(ctx, key(code)).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.Warn("не удалось прочитать ссылку из кэша", "code", code, "err", err)
		}
		return "", false
	}
	return url, true
}
