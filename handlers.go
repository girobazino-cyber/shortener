package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Url struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Short string `json:"short"`
}

func shortenHandler(svc *Service) http.HandlerFunc { //HandlerFunc- сокращение (w http.ResponseWriter, r *http.Request)
	return func(w http.ResponseWriter, r *http.Request) {
		var req Url
		errDecode := json.NewDecoder(r.Body).Decode(&req)
		if errDecode != nil {
			http.Error(w, "Кривой Json", http.StatusBadRequest)
			return
		}
		short, err := svc.Shorten(req.URL)
		if errors.Is(err, ErrInvalidURL) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(ShortenResponse{Short: short})
	}
}

func redirectHandler(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		long, ok := svc.Resolve(code)
		if !ok {
			http.Error(w, "такого нету", http.StatusNotFound)
			return
		}
		http.Redirect(w, r, long, http.StatusFound)
	}
}
