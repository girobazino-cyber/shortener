package main

import (
	"log/slog"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter     // Встроили: Write, Header и всё остальное работает как обычно
	status              int // А сюда запомним статус
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now() //ДО: запомнили время
		st := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}
		next.ServeHTTP(st, r) //вызвали хендлер

		slog.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start), //ПОСЛЕ: записали сколько заняло
			"status", st.status,
		)
	})
}

func withRecover(next http.Handler) http.Handler {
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
