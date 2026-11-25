package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
} // логика рандомного кода для маленькой ссылки, пока хуй знает как работает

type StoreLinks interface {
	Get(code string) (string, bool)
	Save(code, url string)
}

type Url struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Short string `json:"short"`
}

type Link struct {
	url      string
	lastSeen time.Time
}

type Store struct {
	links map[string]Link // Код - длинная ссылка
	// В ключе - маленькая ссылка(код), в значении - большая ссылка
	mu sync.RWMutex //Это настройка над обычным позволяет разделять опер чтения и опер взятия и мы можем их различать
} // То из чего состоит наше хранилище
//запись - приоритетнее, должны полностью блокировать, источник правды
//узкое место какая операция происходит чаще чтение или запись
//что будет если 1000 тыщ запросов на чтение и они все идут последовательно
//для этого есть sync.RWMutex
//Mutex защищает общую область памяти
//когда добавлю ручку делит тогда можно будет подумать нужен ли Mutex
//Используем только если знаем что чтения будет больше чем записи

func NewStore() *Store {
	return &Store{links: make(map[string]Link)}
}

func (s *Store) Save(code, url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := Link{
		url:      url,
		lastSeen: time.Now(),
	}
	s.links[code] = l // 2 сейва могут конкурировать друг между другом
	//Мутабельная, то есть изменяет состояние системы, было одно состояние стало другим
}

func (s *Store) Get(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.links[code]
	if ok {
		l.lastSeen = time.Now()
		s.links[code] = l
	}

	return l.url, ok
}

func shortenHandler(s StoreLinks) http.HandlerFunc { //HandlerFunc- сокращение (w http.ResponseWriter, r *http.Request)
	return func(w http.ResponseWriter, r *http.Request) {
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
		s.Save(code, req.URL)
		short := ShortenResponse{Short: "http://localhost:8080/" + code}
		//"{short:" + "http://localhost:8080/" + code + "}"
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		err := json.NewEncoder(w).Encode(short)
		if err != nil {
			http.Error(w, "ошибка", http.StatusInternalServerError)
			return
		}
	}
}

func redirectHandler(s StoreLinks) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		long, ok := s.Get(code)
		if !ok {
			http.Error(w, "такого нету", http.StatusNotFound)
			return
		}
		http.Redirect(w, r, long, http.StatusFound)
	}
}

func (s *Store) staleCrone() {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for code, l := range s.links {
		if now.Sub(l.lastSeen) >= 10*time.Second {
			delete(s.links, code)
		}
	}
}

func (s *Store) croner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		s.staleCrone()
	}
}

func main() {
	store := NewStore()
	go store.croner(30 * time.Second)

	http.HandleFunc("POST /shorten", shortenHandler(store))
	http.HandleFunc("GET /{code}", redirectHandler(store))
	fmt.Println("Сервер запущен на localhost:8080")
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// откуда GET и POST - REST API идемпатентность патч
// разделять понятия tcp и udp
//какие есть протоколы слои
//ip DNS
// сертификаты безопасности https s - секурити
//dhcp - локальные айпи
// изучаю какие-то новые приколы из бекенда и применяю их здесь
// допустим урл не используется 10 дней и его надо удалить типо нахуя он нужен
//
