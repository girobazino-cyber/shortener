package main

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	rdb *redis.Client
}

func NewUrlstorage(addr string) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   0,
	})
	return &RedisStorage{rdb: client}
}

func (r *RedisStorage) SaveNew(code, url string) bool {
	ctx := context.Background()
	_, err := r.rdb.SetNX(ctx, "url"+code, url, 0).Result()
	if err != nil {
		return false
	}
	return true
}
