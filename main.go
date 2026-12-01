// Shortener - программа для сокращения длинных ссылок.
package main

import (
	"log/slog"
	"net/http"
	"os"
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
	linkTTL := envDuration("LINK_TTL", 10*time.Minute)
	interval := envDuration("CLEANUP_INTERVAL", 30*time.Second)
	addr := os.Getenv("ADDR")

	if addr == "" {
		addr = "localhost:8080"
	}

	redisAddr := os.Getenv("REDIS_ADDR")

	var storage LinkRepository

	if redisAddr != "" {
		redisStore := NewRedisStore(redisAddr, linkTTL)
		storage = redisStore
		slog.Info("используется Redis хранилище", "redisAddr", redisAddr)
	} else {
		mem := NewStore(linkTTL)
		// Запускаем уборщик croner только для памяти: в Redis удаление по TTL работает автоматически.
		go mem.croner(interval)
		storage = mem
		slog.Info("используется in-memory хранилище", "cleanup_interval", interval)
	}

	baseUrl := os.Getenv("BASE_URL")
	if baseUrl == "" {
		baseUrl = "http://localhost:8080/"
	}

	svc := NewService(storage, baseUrl)
	http.HandleFunc("POST /shorten", shortenHandler(svc))
	http.HandleFunc("GET /{code}", redirectHandler(svc))
	http.HandleFunc("GET /stats/{code}", statsHandler(svc))
	slog.Info("сервер запущен", "addr", addr, "base_url", baseUrl, "cleanup_interval", interval, "link_ttl", linkTTL)

	err := http.ListenAndServe(addr, nil)
	if err != nil {
		slog.Error("сервер завершился с ошибкой", "err", err)
		os.Exit(1)
	}

}
