package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"shortener/internal/domain"
	"shortener/internal/service"
	"strings"
	"testing"
	"time"
)

type fakeService struct {
	code string
	url  string
	err  error
	link domain.Link
}

func (f *fakeService) Shorten(long string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.code, nil
}

func (f *fakeService) GetLink(code string) (domain.Link, error) {
	if f.err != nil {
		return domain.Link{}, f.err
	}
	return f.link, nil
}

func (f *fakeService) Resolve(code string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.url, nil
}

func TestShortenBadJSON(t *testing.T) {
	svc := &fakeService{}

	h := NewHandler(svc, "http://localhost:8080/")
	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader("{testBadJson"))

	rec := httptest.NewRecorder()
	h.shorten(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус %d, хотели %d", rec.Code, http.StatusBadRequest)
	}
}

func TestShortenOK(t *testing.T) {
	svc := &fakeService{code: "test"}
	h := NewHandler(svc, "http://localhost:8080/")
	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://go.dev"}`))
	rec := httptest.NewRecorder()
	h.shorten(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус %d, хотели %d", rec.Code, http.StatusOK)
	}

	var resp shortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось разобрать JSON ответа: %v", err)
	}

	wantShort := "http://localhost:8080/test"
	if resp.Short != wantShort {
		t.Fatalf("получили short %q, хотели %q", resp.Short, wantShort)
	}

}

func TestShortenErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "неправильная ссылка",
			err:        service.ErrInvalidURL,
			wantStatus: http.StatusBadRequest,
		},

		{
			name:       "ошибка сервиса",
			err:        errors.New("база упала"),
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{err: tt.err}
			h := NewHandler(svc, "http://localhost:8080/")
			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://go.dev"}`))
			rec := httptest.NewRecorder()
			h.shorten(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("получили статус %d, ожидали %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		err          error
		wantStatus   int
		wantLocation string
	}{
		{
			name:         "успешный redirect",
			url:          "https://go.dev",
			wantStatus:   http.StatusFound,
			wantLocation: "https://go.dev",
		},
		{
			name:       "ссылка не найдена",
			err:        service.ErrLinkNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "ошибка сервиса",
			err:        errors.New("база упала"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{url: tt.url, err: tt.err}
			h := NewHandler(svc, "http://localhost:8080/")

			req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
			rec := httptest.NewRecorder()
			mux := http.NewServeMux()
			h.Register(mux)
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("получили статус %d, ожидали %d", rec.Code, tt.wantStatus)
			}

			gotLoc := rec.Header().Get("Location")
			if gotLoc != tt.wantLocation {
				t.Fatalf("получили Location %q, ожидали %q", gotLoc, tt.wantLocation)
			}
		})
	}
}

func TestStats(t *testing.T) {
	created := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	link := domain.Link{
		URL:       "https://go.dev",
		Visits:    3,
		CreatedAt: created,
		LastSeen:  created.Add(time.Hour),
	}
	tests := []struct {
		name       string
		err        error
		wantStatus int
		link       domain.Link
	}{
		{
			name:       "успешная статистика",
			link:       link,
			wantStatus: http.StatusOK,
		},
		{
			name:       "ссылка не найдена",
			err:        service.ErrLinkNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "ошибка сервиса",
			err:        errors.New("база упала"),
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{link: tt.link, err: tt.err}
			h := NewHandler(svc, "http://localhost:8080/")
			req := httptest.NewRequest(http.MethodGet, "/stats/test", nil)
			rec := httptest.NewRecorder()
			mux := http.NewServeMux()
			h.Register(mux)
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("получили статус %d, ожидали %d", rec.Code, tt.wantStatus)
			}

			if tt.wantStatus != http.StatusOK {
				return
			}

			var resp statsResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("не удалось разобрать JSON ответа: %v", err)
			}

			if resp.URL != tt.link.URL {
				t.Fatalf("получили URL %q, ожидали %q", resp.URL, tt.link.URL)
			}
			if resp.Visits != tt.link.Visits {
				t.Fatalf("получили Visits %d, ожидали %d", resp.Visits, tt.link.Visits)
			}
			if !resp.CreatedAt.Equal(tt.link.CreatedAt) {
				t.Fatalf("получили CreatedAt %v, ожидали %v", resp.CreatedAt, tt.link.CreatedAt)
			}
			if !resp.LastSeen.Equal(tt.link.LastSeen) {
				t.Fatalf("получили LastSeen %v, ожидали %v", resp.LastSeen, tt.link.LastSeen)
			}

		})

	}
}

// go test ./internal/transport/http/ -run='^$' -bench=BenchmarkShorten -benchmem
func BenchmarkShorten(b *testing.B) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	b.ReportAllocs()
	svc := &fakeService{code: "test"}
	h := NewHandler(svc, "http://localhost:8080/")
	for b.Loop() {
		req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://go.dev"}`))
		rec := httptest.NewRecorder()
		h.shorten(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус %d, хотели %d", rec.Code, http.StatusOK)
		}
	}
}
