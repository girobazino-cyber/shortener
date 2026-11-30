package main

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	rdb *redis.Client
	ttl time.Duration
}

func linkKey(code string) string {
	return "link:" + code
}

func NewRedisStore(addr string, ttl time.Duration) *RedisStore {
	client := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisStore{rdb: client, ttl: ttl}
}

func (r *RedisStore) SaveNew(code, url string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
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
