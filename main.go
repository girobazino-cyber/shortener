package main

import (
	"bufio"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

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
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	baseUrl := os.Getenv("BASE_URL")
	if baseUrl == "" {
		baseUrl = "http://localhost:8080/"
	}

	linkTTL := envDuration("LINK_TTL", 10*time.Second)
	interval := envDuration("CLEANUP_INTERVAL", 30*time.Second)
	store := NewStore(linkTTL)
	go store.croner(interval)
	svc := NewService(store, baseUrl)
	http.HandleFunc("POST /shorten", shortenHandler(svc))
	http.HandleFunc("GET /{code}", redirectHandler(svc))
	http.HandleFunc("GET /stats/{code}", statsHandler(svc))
	slog.Info("сервер запущен", "addr", addr, "base_url", baseUrl, "cleanup_interval", interval, "link_ttl", linkTTL)
	go func() {
		err := http.ListenAndServe(addr, nil)
		if err != nil {
			slog.Error("сервер завершился с ошибкой", "err", err)
			os.Exit(1)
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		cmd := strings.TrimSpace(scanner.Text())
		if cmd == "/exit" || cmd == "/stop" {
			slog.Info("Выключаю сервер", "addr", addr, "base_url", baseUrl)
			break
		}
	}

}
