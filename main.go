package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"sync"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
} // логика рандомного кода для маленькой ссылки, пока хуй знает как работает

type Url struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Short string `json:"short"`
}

type Store struct {
	links map[string]string // Код - длинная ссылка
	// В ключе - маленькая ссылка(код), в значении - большая ссылка
	mu sync.Mutex
} // То из чего состоит наше хранилище

func NewStore() *Store {
	return &Store{links: make(map[string]string)}
}

var store = NewStore()

func (s *Store) Save(code, url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[code] = url
}

func (s *Store) Get(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	url, ok := s.links[code]
	return url, ok
}

func shorten(w http.ResponseWriter, r *http.Request) {
	var req Url
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "хуевый json", http.StatusBadRequest)
		return
	}
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		http.Error(w, "ссылка не пришла", http.StatusBadRequest)
		return
	}
	code := randomCode(6)
	store.Save(code, req.URL)
	short := ShortenResponse{Short: "http://localhost:8080/" + code}
	//"{short:" + "http://localhost:8080/" + code + "}"
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	err := json.NewEncoder(w).Encode(short)
	if err != nil {
		http.Error(w, "ошибка", http.StatusInternalServerError)
		return
	}

}

func redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	url, ok := store.Get(code)
	if !ok {
		http.Error(w, "такого нету", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func main() {
	http.HandleFunc("POST /shorten", shorten)
	http.HandleFunc("GET /{code}", redirect)
	fmt.Println("Сервер запущен на localhost:8080")
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
