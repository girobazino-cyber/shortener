package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"shortener/internal/domain"
	"shortener/internal/service"
	"time"
)

type LinkService interface {
	Shorten(long string) (string, error)
	GetLink(code string) (domain.Link, error)
	Resolve(code string) (string, error)
}

type Handler struct {
	svc     LinkService
	baseURL string
}

func NewHandler(svc LinkService, baseurl string) *Handler {
	return &Handler{
		svc:     svc,
		baseURL: baseurl,
	}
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

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /shorten", h.shorten)
	mux.HandleFunc("GET /{code}", h.redirect)
	mux.HandleFunc("GET /stats/{code}", h.stats)
}

func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	errDecode := json.NewDecoder(r.Body).Decode(&req)
	if errDecode != nil {
		slog.Warn("кривой json при передаче", "err", errDecode)
		http.Error(w, "Кривой Json", http.StatusBadRequest)
		return
	}
	code, err := h.svc.Shorten(req.URL)
	if errors.Is(err, service.ErrLinkNotFound) {
		slog.Warn("неправильная ссылка при передаче", "url", req.URL, "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error("ошибка со стороны сервиса", "url", req.URL, "err", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	shortURL, err := url.JoinPath(h.baseURL, code)
	if err != nil {
		slog.Error("не удалось собрать ссылку", "BASE_URL", h.baseURL, "url", req.URL, "err", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	slog.Info("ссылка успешно создалась", "url", req.URL, "short", shortURL)
	json.NewEncoder(w).Encode(shortenResponse{Short: shortURL})
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	long, err := h.svc.Resolve(code)
	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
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

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, err := h.svc.GetLink(code)
	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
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
