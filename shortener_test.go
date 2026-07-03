package main

import (
	"errors"
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"URL с портом и путём", "http://localhost:8080/a/b/c", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"ftp-схема не поддерживается", "ftp://example.com", true},
		{"схема без хоста", "http://", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Errorf("ожидали ErrInvalidURL, получили %v", err)
				}
				return
			}
			if l := len(shortID); l < 6 || l > 8 {
				t.Errorf("длина короткого ID вне диапазона 6-8: %q (len=%d)", shortID, l)
			}
		})
	}
}

func TestURLShortener_ShortenUnique(t *testing.T) {
	shortener := NewURLShortener()
	seen := make(map[string]struct{})

	const n = 1000
	for i := 0; i < n; i++ {
		id, err := shortener.Shorten("https://example.com")
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("сгенерирован неуникальный ID: %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	const original = "https://example.com/very/long/path"

	shortID, err := shortener.Shorten(original)
	if err != nil {
		t.Fatalf("не удалось сократить URL: %v", err)
	}

	tests := []struct {
		name    string
		shortID string
		wantURL string
		wantErr error
	}{
		{"существующий ID", shortID, original, nil},
		{"отсутствующий ID", "missing", "", ErrNotFound},
		{"пустой ID", "", "", ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shortener.GetOriginal(tt.shortID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ошибка = %v, ожидали = %v", err, tt.wantErr)
			}
			if got != tt.wantURL {
				t.Errorf("URL = %q, ожидали %q", got, tt.wantURL)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"http", "http://example.com", true},
		{"https c путём", "https://example.com/path?q=1", true},
		{"без схемы", "example.com", false},
		{"пустая строка", "", false},
		{"ftp", "ftp://example.com", false},
		{"мусор", "not a url", false},
		{"только схема", "https://", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL(%q) = %v, ожидали %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	for i := 0; i < 100; i++ {
		id := generateShortID()
		if l := len(id); l < 6 || l > 8 {
			t.Fatalf("длина ID вне диапазона 6-8: %q (len=%d)", id, l)
		}
	}
}
