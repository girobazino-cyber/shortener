package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}
	baseUrl := os.Getenv("BASE_URL")
	if baseUrl == "" {
		baseUrl = "http://localhost:8080/"
	}
	store := NewStore()
	go store.croner(30 * time.Second)
	svc := NewService(store, baseUrl)
	http.HandleFunc("POST /shorten", shortenHandler(svc))
	http.HandleFunc("GET /{code}", redirectHandler(svc))
	slog.Info("сервер запущен", "addr", addr, "base_url", baseUrl)
	err := http.ListenAndServe(addr, nil)
	if err != nil {
		slog.Error("сервер завершился с ошибкой", "err", err)
		os.Exit(1)
	}
}
