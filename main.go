package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// shortenRequest — тело запроса на сокращение URL.
type shortenRequest struct {
	URL string `json:"url"`
}

// shortenResponse — ответ с коротким и оригинальным URL.
type shortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// errorResponse — унифицированное тело ошибки.
type errorResponse struct {
	Error string `json:"error"`
}

// server связывает HTTP-обработчики с бизнес-логикой сокращения URL.
type server struct {
	shortener *URLShortener
}

// newServer создаёт server с готовым к работе URLShortener.
func newServer() *server {
	return &server{shortener: NewURLShortener()}
}

// routes собирает маршруты сервиса в http.Handler.
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", s.handleShorten)
	mux.HandleFunc("GET /{short_url}", s.handleRedirect)
	return mux
}

// writeJSON сериализует значение в JSON и пишет его в ответ с заданным кодом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// handleShorten обрабатывает POST /shorten: принимает JSON с URL,
// возвращает короткий идентификатор.
func (s *server) handleShorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "некорректный JSON"})
		return
	}

	shortID, err := s.shortener.Shorten(req.URL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, shortenResponse{
		ShortURL:    shortID,
		OriginalURL: req.URL,
	})
}

// handleRedirect обрабатывает GET /{short_url}: отдаёт 302-редирект на
// оригинальный URL или 404, если идентификатор неизвестен.
func (s *server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := strings.TrimSpace(r.PathValue("short_url"))

	originalURL, err := s.shortener.GetOriginal(shortID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func main() {
	srv := newServer()
	addr := ":8080"
	log.Printf("URL shortener слушает на %s", addr)
	if err := http.ListenAndServe(addr, srv.routes()); err != nil {
		log.Fatal(err)
	}
}
