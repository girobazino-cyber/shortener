// Shortener - программа для сокращения длинных ссылок.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"shortener/internal/cache/lru"
	"shortener/internal/service"
	"shortener/internal/storage/memory"
	"shortener/internal/storage/postgres"
	"shortener/internal/storage/redis"
	httptransport "shortener/internal/transport/http"
	"time"
)

// envDuration читает переменную окружения по ключу key, парсит её в time.Duration и возвращает значение по умолчанию
// def, если переменная не задана или некорректна.
func envDuration(key string, def time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			slog.Warn("неверная длительность в переменной окружения, ожидается вида 10s, 5m", "key", key, "value", value, "default", def)
		} else if parsed <= 0 {
			slog.Warn("длительность должна быть больше нуля", "key", key, "value", value, "default", def)
		} else {
			return parsed
		}
	}
	return def
}
func main() {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{Level: level}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	linkTTL := envDuration("LINK_TTL", 10*time.Minute)
	interval := envDuration("CLEANUP_INTERVAL", 30*time.Second)
	addr := os.Getenv("ADDR")

	if addr == "" {
		addr = "localhost:8080"
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	dbURL := os.Getenv("DATABASE_URL")
	var storage service.LinkRepository

	if dbURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if redisAddr != "" {
			slog.Warn("заданы оба адреса (Postgres и Redis), приоритет отдан Postgres")
		}
		postgresStorage, err := postgres.NewPostgresStore(ctx, dbURL, linkTTL)
		if err != nil {
			slog.Error("не удалось подключиться к postgres", "err", err)
			os.Exit(1)
		}
		go postgresStorage.Croner(interval)
		storage = postgresStorage
		slog.Info("используется Postgres хранилище")

	} else if redisAddr != "" {
		redisStore := redis.NewRedisStore(redisAddr, linkTTL)
		storage = redisStore
		slog.Info("используется Redis хранилище", "redisAddr", redisAddr)

	} else {
		mem := memory.NewStore(linkTTL)
		go mem.Croner(interval)
		storage = mem
		slog.Info("используется in-memory хранилище", "cleanup_interval", interval)
	}

	baseUrl := os.Getenv("BASE_URL")
	if baseUrl == "" {
		baseUrl = "http://localhost:8080/"
	}
	mux := http.NewServeMux()

	cache := lru.New(1000)

	svc := service.NewService(storage, baseUrl, cache)
	mux.HandleFunc("POST /shorten", httptransport.ShortenHandler(svc))
	mux.HandleFunc("GET /{code}", httptransport.RedirectHandler(svc))
	mux.HandleFunc("GET /stats/{code}", httptransport.StatsHandler(svc))
	slog.Info("сервер запущен", "addr", addr, "base_url", baseUrl, "cleanup_interval", interval, "link_ttl", linkTTL)

	err := http.ListenAndServe(addr, httptransport.WithLogging(httptransport.WithRecover(mux)))
	if err != nil {
		slog.Error("сервер завершился с ошибкой", "err", err)
		os.Exit(1)
	}
}
