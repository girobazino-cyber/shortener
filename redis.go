package main

import (
	"context"
	"errors"
	"strconv"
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

func (r *RedisStore) Get(code string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	url, err := r.rdb.HGet(ctx, linkKey(code), "url").Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	} else if err != nil {
		return "", false, err
	}

	err = r.rdb.HIncrBy(ctx, linkKey(code), "visits", 1).Err()
	if err != nil {
		return "", false, err
	}

	now := time.Now().Format(time.RFC3339)
	err = r.rdb.HSet(ctx, linkKey(code), "last_visit", now).Err()
	if err != nil {
		return "", false, err
	}

	err = r.rdb.Expire(ctx, linkKey(code), r.ttl).Err()
	if err != nil {
		return "", false, err
	}

	return url, true, nil
}

func (r *RedisStore) GetStat(code string) (Stats, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	st, err := r.rdb.HGetAll(ctx, linkKey(code)).Result()
	if err != nil {
		return Stats{}, false, err
	}

	if len(st) == 0 {
		return Stats{}, false, nil
	}

	visits, err := strconv.Atoi(st["visits"])
	if err != nil {
		return Stats{}, false, err
	}

	createdAt, err := time.Parse(time.RFC3339, st["created_at"])
	if err != nil {
		return Stats{}, false, err
	}

	lastVisit, err := time.Parse(time.RFC3339, st["last_visit"])
	if err != nil {
		return Stats{}, false, err
	}

	stats := Stats{
		URL:       st["url"],
		Visits:    visits,
		CreatedAt: createdAt,
		LastVisit: lastVisit,
	}

	return stats, true, nil
}
