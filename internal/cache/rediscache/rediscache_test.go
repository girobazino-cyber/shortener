package rediscache

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	redistest "github.com/testcontainers/testcontainers-go/modules/redis"
)

func newTestCache(t *testing.T, ttl time.Duration) *Cache {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()

	ctr, err := redistest.Run(ctx, "redis:7")
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("не удалось запустить контейнер redis: %v", err)
	}

	connStr, err := ctr.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("не удалось получить строку подключения redis: %v", err)
	}

	opts, err := goredis.ParseURL(connStr)
	if err != nil {
		t.Fatalf("не удалось разобрать строку подключения redis: %v", err)
	}

	client := goredis.NewClient(opts)

	cache := New(client, ttl)

	t.Cleanup(func() {
		client.Close()
	})
	return cache
}

func TestCacheHit(t *testing.T) {
	ttl := 5 * time.Minute
	cache := newTestCache(t, ttl)
	code := "test1"
	url := "https://go.dev"

	cache.Set(code, url)

	got, ok := cache.Get(code)
	if !ok || got != url {
		t.Fatalf("ожидали %s , true, получили %s, %v.", url, got, ok)
	}
}

func TestCacheMiss(t *testing.T) {
	ttl := 5 * time.Minute
	cache := newTestCache(t, ttl)
	got, ok := cache.Get("pencil")
	if ok {
		t.Fatalf("ожидали промах, получили %s", got)
	}
}

func TestSetOverwritesURL(t *testing.T) {
	ttl := 5 * time.Minute
	cache := newTestCache(t, ttl)
	code := "pencil"
	urlFirst := "https://go.dev"
	urlSecond := "https://www.youtube.com"

	cache.Set(code, urlFirst)
	cache.Set(code, urlSecond)
	got, ok := cache.Get(code)
	if got != urlSecond {
		t.Fatalf("ожидали %s true, получили %s %v", urlSecond, got, ok)
	}
}

func TestSetSetsTTL(t *testing.T) {
	ttl := 5 * time.Minute
	cache := newTestCache(t, ttl)

	code := "test1"
	url := "https://go.dev"

	cache.Set(code, url)

	remaining, err := cache.rdb.TTL(context.Background(), key(code)).Result()
	if err != nil {
		t.Fatalf("не удалось получить TTL: %v", err)
	}

	if remaining <= 0 {
		t.Fatalf("ожидали положительный ttl, получили %v", remaining)
	}
	if remaining > ttl {
		t.Fatalf("ожидали что remaining будет не больше %v, получили %v", ttl, remaining)
	}
}

func TestCacheClosedClient(t *testing.T) {
	ttl := 5 * time.Minute
	cache := newTestCache(t, ttl)

	if err := cache.rdb.Close(); err != nil {
		t.Fatalf("не удалось закрыть клиент redis: %v", err)
	}

	cache.Set("abc", "https://go.dev")
	got, ok := cache.Get("abc")
	if ok || got != "" {
		t.Fatalf("при закрытом клиенте ожидали false, получили %q, %v", got, ok)
	}
}
