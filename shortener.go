package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"sync"
)

// Ошибки бизнес-логики сервиса сокращения URL.
var (
	// ErrInvalidURL возвращается, когда переданный адрес не является
	// корректным HTTP/HTTPS URL.
	ErrInvalidURL = errors.New("невалидный URL")
	// ErrNotFound возвращается, когда по короткому идентификатору
	// не найден оригинальный URL.
	ErrNotFound = errors.New("URL не найден")
)

// shortIDBytes задаёт число случайных байт для генерации идентификатора.
// 5 байт в base64 (без паддинга) дают ~7 символов, что укладывается в 6-8.
const shortIDBytes = 5

// URLShortener хранит соответствие коротких идентификаторов оригинальным URL.
// Безопасен для конкурентного использования.
type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

// NewURLShortener создаёт готовый к работе экземпляр URLShortener.
func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создаёт короткий идентификатор для URL, валидирует адрес и
// сохраняет соответствие в памяти. Возвращает ErrInvalidURL для некорректного
// адреса.
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	// Гарантируем уникальность идентификатора среди уже сохранённых.
	var shortID string
	for {
		shortID = generateShortID()
		if _, exists := us.urls[shortID]; !exists {
			break
		}
	}

	us.urls[shortID] = originalURL
	return shortID, nil
}

// GetOriginal возвращает оригинальный URL по короткому идентификатору.
// Возвращает ErrNotFound, если идентификатор неизвестен.
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	originalURL, ok := us.urls[shortID]
	if !ok {
		return "", ErrNotFound
	}
	return originalURL, nil
}

// generateShortID генерирует случайный URL-safe идентификатор длиной 6-8
// символов.
func generateShortID() string {
	b := make([]byte, shortIDBytes)
	// crypto/rand.Read не возвращает ошибку при штатной работе ОС.
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// isValidURL проверяет, что строка является корректным HTTP/HTTPS URL
// с непустым хостом.
func isValidURL(str string) bool {
	if str == "" {
		return false
	}
	u, err := url.Parse(str)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}
