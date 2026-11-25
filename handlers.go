package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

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
