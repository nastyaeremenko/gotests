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
		{"валидный URL", `{"url":"https://example.com/long/path"}`, http.StatusCreated},
		{"валидный http URL", `{"url":"http://example.com"}`, http.StatusCreated},
		{"невалидный URL", `{"url":"not-a-url"}`, http.StatusBadRequest},
		{"пустой URL", `{"url":""}`, http.StatusBadRequest},
		{"некорректный JSON", `{"url":`, http.StatusBadRequest},
		{"пустое тело", ``, http.StatusBadRequest},
	}

	server := NewServer(NewURLShortener())
	handler := server.Routes()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидали %d (тело: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var resp shortenResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("не удалось разобрать ответ: %v", err)
				}
				if l := len(resp.ShortURL); l < 6 || l > 8 {
					t.Errorf("длина short_url %d вне диапазона 6-8: %q", l, resp.ShortURL)
				}
				if resp.OriginalURL == "" {
					t.Error("original_url пуст")
				}
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	server := NewServer(NewURLShortener())
	handler := server.Routes()

	// Предварительно сохраняем URL.
	const original = "https://example.com/target"
	shortID, err := server.shortener.Shorten(original)
	if err != nil {
		t.Fatalf("подготовка не удалась: %v", err)
	}

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantLocation string
	}{
		{"существующий short_url", "/" + shortID, http.StatusFound, original},
		{"несуществующий short_url", "/nonexistent", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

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

func TestShortenThenRedirect(t *testing.T) {
	server := NewServer(NewURLShortener())
	handler := server.Routes()
	const original = "https://example.com/full/flow"

	// Шаг 1: сокращаем.
	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"`+original+`"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("shorten вернул %d", rec.Code)
	}
	var resp shortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось разобрать ответ: %v", err)
	}

	// Шаг 2: переходим по короткому URL.
	req2 := httptest.NewRequest(http.MethodGet, "/"+resp.ShortURL, nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusFound {
		t.Fatalf("redirect вернул %d, ожидали %d", rec2.Code, http.StatusFound)
	}
	if loc := rec2.Header().Get("Location"); loc != original {
		t.Errorf("Location = %q, ожидали %q", loc, original)
	}
}
