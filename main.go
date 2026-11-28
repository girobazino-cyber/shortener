package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	store := NewStore()
	go store.croner(30 * time.Second)
	svc := NewService(store, "http://localhost:8080/")
	http.HandleFunc("POST /shorten", shortenHandler(svc))
	http.HandleFunc("GET /{code}", redirectHandler(svc))
	slog.Info("сервер запущен", "addr", "http://localhost:8080/")
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		slog.Error("сервер завершился с ошибкой", "err", err)
		os.Exit(1)
	}
}
