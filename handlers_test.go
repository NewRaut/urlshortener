package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleShorten(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		body          string
		wantStatus    int
		wantShortURL  bool
		checkResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:         "валидный запрос",
			method:       http.MethodPost,
			body:         `{"url":"https://example.com"}`,
			wantStatus:   http.StatusCreated,
			wantShortURL: true,
			checkResponse: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var resp ShortenResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("не удалось декодировать ответ: %v", err)
				}
				if resp.ShortURL == "" {
					t.Error("short_url пустой")
				}
				if resp.OriginalURL != "https://example.com" {
					t.Errorf("original_url = %v, ожидали https://example.com", resp.OriginalURL)
				}
			},
		},
		{
			name:       "невалидный JSON",
			method:     http.MethodPost,
			body:       `{invalid json}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "невалидный URL",
			method:     http.MethodPost,
			body:       `{"url":"not-a-url"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "пустой URL",
			method:     http.MethodPost,
			body:       `{"url":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "неправильный метод",
			method:     http.MethodGet,
			body:       `{"url":"https://example.com"}`,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortener = NewURLShortener()

			req := httptest.NewRequest(tt.method, "/shorten", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handleShorten(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("статус = %v, ожидали %v", rec.Code, tt.wantStatus)
			}

			if tt.checkResponse != nil {
				tt.checkResponse(t, rec)
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		setupURL   string
		path       string
		wantStatus int
		wantHeader string
	}{
		{
			name:       "успешный редирект",
			method:     http.MethodGet,
			setupURL:   "https://example.com",
			wantStatus: http.StatusFound,
		},
		{
			name:       "несуществующий короткий URL",
			method:     http.MethodGet,
			path:       "/nonexistent",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "пустой путь",
			method:     http.MethodGet,
			path:       "/",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "неправильный метод",
			method:     http.MethodPost,
			path:       "/test",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortener = NewURLShortener()

			path := tt.path
			if tt.setupURL != "" {
				shortID, err := shortener.Shorten(tt.setupURL)
				if err != nil {
					t.Fatalf("не удалось создать короткий URL: %v", err)
				}
				path = "/" + shortID
			}

			req := httptest.NewRequest(tt.method, path, nil)
			rec := httptest.NewRecorder()

			handleRedirect(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("статус = %v, ожидали %v", rec.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusFound {
				location := rec.Header().Get("Location")
				if location != tt.setupURL {
					t.Errorf("Location = %v, ожидали %v", location, tt.setupURL)
				}
			}
		})
	}
}

func TestIntegration(t *testing.T) {
	t.Run("полный цикл: создание и редирект", func(t *testing.T) {
		shortener = NewURLShortener()

		// Создаем короткий URL
		body := `{"url":"https://google.com/search?q=golang"}`
		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handleShorten(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("статус создания = %v, ожидали %v", rec.Code, http.StatusCreated)
		}

		var resp ShortenResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("не удалось декодировать ответ: %v", err)
		}

		// Проверяем редирект
		req2 := httptest.NewRequest(http.MethodGet, "/"+resp.ShortURL, nil)
		rec2 := httptest.NewRecorder()

		handleRedirect(rec2, req2)

		if rec2.Code != http.StatusFound {
			t.Errorf("статус редиректа = %v, ожидали %v", rec2.Code, http.StatusFound)
		}

		location := rec2.Header().Get("Location")
		if location != "https://google.com/search?q=golang" {
			t.Errorf("Location = %v, ожидали https://google.com/search?q=golang", location)
		}
	})
}
