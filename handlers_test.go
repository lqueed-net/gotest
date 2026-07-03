package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleShorten(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"валидный URL", `{"url":"https://example.com/very/long/path"}`, http.StatusOK},
		{"невалидный URL", `{"url":"not-a-url"}`, http.StatusBadRequest},
		{"пустой URL", `{"url":""}`, http.StatusBadRequest},
		{"некорректный JSON", `{"url":`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer()
			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			srv.routes().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидали %d (тело: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusOK {
				var resp shortenResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("не удалось разобрать ответ: %v", err)
				}
				if l := len(resp.ShortURL); l < 6 || l > 8 {
					t.Errorf("длина short_url вне диапазона 6-8: %q", resp.ShortURL)
				}
				if resp.OriginalURL != "https://example.com/very/long/path" {
					t.Errorf("original_url = %q", resp.OriginalURL)
				}
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	srv := newServer()

	// Готовим сокращённый URL для позитивного сценария.
	const original = "https://example.com/very/long/path"
	shortID, err := srv.shortener.Shorten(original)
	if err != nil {
		t.Fatalf("подготовка: %v", err)
	}

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantLocation string
	}{
		{"существующий short_url", "/" + shortID, http.StatusFound, original},
		{"отсутствующий short_url", "/missing", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			srv.routes().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидали %d", rec.Code, tt.wantStatus)
			}
			if tt.wantLocation != "" {
				if loc := rec.Header().Get("Location"); loc != tt.wantLocation {
					t.Errorf("Location = %q, ожидали %q", loc, tt.wantLocation)
				}
			}
		})
	}
}

// TestShortenThenRedirect проверяет сквозной сценарий: сокращаем URL и
// сразу переходим по короткому идентификатору.
func TestShortenThenRedirect(t *testing.T) {
	srv := newServer()
	handler := srv.routes()

	const original = "https://google.com/search?q=test"

	postReq := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"`+original+`"}`))
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusOK {
		t.Fatalf("shorten вернул %d", postRec.Code)
	}

	var resp shortenResponse
	if err := json.Unmarshal(postRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("разбор ответа: %v", err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/"+resp.ShortURL, nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusFound {
		t.Fatalf("redirect вернул %d, ожидали 302", getRec.Code)
	}
	if loc := getRec.Header().Get("Location"); loc != original {
		t.Errorf("Location = %q, ожидали %q", loc, original)
	}
}
