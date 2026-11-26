package main

import (
	"fmt"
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
	fmt.Println("Сервер запущен на localhost:8080")
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
