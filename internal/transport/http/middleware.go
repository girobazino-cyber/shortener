package http

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int // А сюда запомним статус
	body   bytes.Buffer
	debug  bool
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.debug {
		s.body.Write(b)
	}
	return s.ResponseWriter.Write(b)
}

func WithLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now() //ДО: запомнили время
		debug := slog.Default().Enabled(r.Context(), slog.LevelDebug)
		if debug {
			bodyBytes, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			slog.Debug("тело запроса", "body", string(bodyBytes), "path", r.URL.Path)
		}
		st := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
			debug:          debug,
		}
		next.ServeHTTP(st, r) //вызвали хендлер

		if debug {
			slog.Debug("тело ответа", "body", st.body.String())
		}

		slog.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start), //ПОСЛЕ: записали сколько заняло
			"status", st.status,
		)
	})
}

func WithRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("паника в хэндлере", "path", r.URL.Path, "panic", rec)
				http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r) //вызвали хендлер
	})
}
