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
		{"URL без схемы", "example.com/long/path", true},
		{"схема ftp не поддерживается", "ftp://files.example.com", true},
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
				t.Errorf("длина короткого ID %d вне диапазона 6-8: %q", l, shortID)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	const original = "https://example.com/some/long/path?x=1"
	shortID, err := shortener.Shorten(original)
	if err != nil {
		t.Fatalf("не удалось сократить URL: %v", err)
	}

	tests := []struct {
		name    string
		shortID string
		want    string
		wantErr bool
	}{
		{"существующий идентификатор", shortID, original, false},
		{"несуществующий идентификатор", "unknown", "", true},
		{"пустой идентификатор", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shortener.GetOriginal(tt.shortID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("ожидали ErrNotFound, получили %v", err)
				}
				return
			}
			if got != tt.want {
				t.Errorf("получили %q, ожидали %q", got, tt.want)
			}
		})
	}
}

func TestURLShortener_ShortenUnique(t *testing.T) {
	shortener := NewURLShortener()
	seen := make(map[string]bool)

	for range 1000 {
		id, err := shortener.Shorten("https://example.com")
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if seen[id] {
			t.Fatalf("сгенерирован дублирующийся идентификатор: %q", id)
		}
		seen[id] = true
	}
}

func TestGenerateShortID(t *testing.T) {
	for range 100 {
		id := generateShortID()
		if l := len(id); l < 6 || l > 8 {
			t.Fatalf("длина ID %d вне диапазона 6-8: %q", l, id)
		}
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"http", "http://example.com", true},
		{"https с путём", "https://example.com/a/b", true},
		{"с query", "https://example.com?q=1", true},
		{"пусто", "", false},
		{"без схемы", "example.com", false},
		{"мусор", "not a url", false},
		{"ftp", "ftp://example.com", false},
		{"без хоста", "http://", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL(%q) = %v, ожидали %v", tt.url, got, tt.want)
			}
		})
	}
}
