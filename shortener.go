package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"sync"
)

// Ошибки бизнес-логики.
var (
	ErrInvalidURL = errors.New("некорректный URL")
	ErrNotFound   = errors.New("короткий URL не найден")
)

// URLShortener хранит соответствие коротких идентификаторов и оригинальных URL.
type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

// NewURLShortener создаёт новый экземпляр URLShortener.
func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создаёт короткий идентификатор для URL.
// Возвращает ErrInvalidURL, если URL некорректен.
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	// Генерируем уникальный ID (на случай коллизий повторяем).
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
// Возвращает ErrNotFound, если идентификатор отсутствует.
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	original, ok := us.urls[shortID]
	if !ok {
		return "", ErrNotFound
	}
	return original, nil
}

// generateShortID генерирует случайный короткий идентификатор длиной 6-8 символов.
func generateShortID() string {
	// 6 случайных байт → 8 символов в base64 (URL-safe, без паддинга).
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand практически не падает; в крайнем случае вернём детерминированный fallback.
		panic("не удалось сгенерировать случайные байты: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// isValidURL проверяет, что строка является корректным HTTP/HTTPS адресом.
func isValidURL(str string) bool {
	if str == "" {
		return false
	}
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	// Должен присутствовать хост.
	return u.Host != ""
}
