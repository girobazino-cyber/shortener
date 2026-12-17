package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"shortener/internal/domain"
	"shortener/internal/service"
	"shortener/internal/storage"
	"time"
)

type LinkService interface {
	Shorten(long string) (string, error)
	GetLink(code string) (domain.Link, error)
	Resolve(code string) (string, error)
}
type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Short string `json:"short"`
}

type statsResponse struct {
	URL       string    `json:"url"`
	Visits    int       `json:"visits"`
	CreatedAt time.Time `json:"createdAt"`
	LastSeen  time.Time `json:"lastVisit"`
}

func ShortenHandler(svc LinkService) http.HandlerFunc { //HandlerFunc- сокращение (w http.ResponseWriter, r *http.Request)
	return func(w http.ResponseWriter, r *http.Request) {
		var req shortenRequest
		errDecode := json.NewDecoder(r.Body).Decode(&req)
		if errDecode != nil {
			slog.Warn("кривой json при передаче", "err", errDecode)
			http.Error(w, "Кривой Json", http.StatusBadRequest)
			return
		}
		short, err := svc.Shorten(req.URL)
		if errors.Is(err, service.ErrInvalidURL) {
			slog.Warn("неправильная ссылка при передаче", "url", req.URL, "err", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("ошибка со стороны сервиса", "url", req.URL, "err", err)
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		slog.Info("ссылка успешно создалась", "url", req.URL, "short", short)
		json.NewEncoder(w).Encode(shortenResponse{Short: short})
	}
}

func RedirectHandler(svc LinkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		long, err := svc.Resolve(code)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				slog.Info("такого нету", "err", err, "code", code)
				http.Error(w, "такого нету", http.StatusNotFound)
				return
			}
			slog.Error("Resolve вернул ошибку", "err", err, "code", code)
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, long, http.StatusFound)
	}

}

func StatsHandler(svc LinkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		link, err := svc.GetLink(code)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				slog.Info("такого нету", "err", err, "code", code)
				http.Error(w, "такого нету", http.StatusNotFound)
				return
			}
			slog.Error("Stats вернул ошибку", "err", err, "code", code)
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
			return
		}
		res := statsResponse{
			URL:       link.URL,
			Visits:    link.Visits,
			CreatedAt: link.CreatedAt,
			LastSeen:  link.LastSeen,
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(res)
	}
}
