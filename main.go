package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// shortenRequest — тело запроса POST /shorten.
type shortenRequest struct {
	URL string `json:"url"`
}

// shortenResponse — тело ответа POST /shorten.
type shortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// errorResponse — тело ответа при ошибке.
type errorResponse struct {
	Error string `json:"error"`
}

// Server связывает HTTP-обработчики с бизнес-логикой.
type Server struct {
	shortener *URLShortener
}

// NewServer создаёт Server с заданным сокращателем.
func NewServer(s *URLShortener) *Server {
	return &Server{shortener: s}
}

// Routes возвращает http.Handler со всеми маршрутами сервиса.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", s.handleShorten)
	mux.HandleFunc("GET /{short_url}", s.handleRedirect)
	return mux
}

// handleShorten обрабатывает POST /shorten.
func (s *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	shortID, err := s.shortener.Shorten(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{
		ShortURL:    shortID,
		OriginalURL: req.URL,
	})
}

// handleRedirect обрабатывает GET /{short_url}.
func (s *Server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := strings.TrimSpace(r.PathValue("short_url"))
	if shortID == "" {
		writeError(w, http.StatusBadRequest, "отсутствует короткий идентификатор")
		return
	}

	original, err := s.shortener.GetOriginal(shortID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	http.Redirect(w, r, original, http.StatusFound)
}

// writeJSON сериализует значение в JSON и отправляет с заданным статусом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError отправляет JSON-ответ с сообщением об ошибке.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func main() {
	server := NewServer(NewURLShortener())

	addr := ":8080"
	log.Printf("URL shortener запущен на %s", addr)
	if err := http.ListenAndServe(addr, server.Routes()); err != nil {
		log.Fatalf("ошибка сервера: %v", err)
	}
}
