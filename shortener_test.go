package main

import (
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
		{"валидный URL с длинным путем", "https://example.com/very/long/path/to/resource", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"URL без схемы", "example.com", true},
		{"FTP URL", "ftp://example.com", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(shortID) < 6 {
					t.Errorf("короткий ID слишком короткий: %s", shortID)
				}
				// Проверяем, что URL сохранен
				original, err := shortener.GetOriginal(shortID)
				if err != nil {
					t.Errorf("не удалось получить оригинальный URL: %v", err)
				}
				if original != tt.url {
					t.Errorf("получен = %v, ожидали = %v", original, tt.url)
				}
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	tests := []struct {
		name     string
		setupURL string
		shortID  string
		wantErr  bool
		wantURL  string
	}{
		{
			name:     "существующий короткий URL",
			setupURL: "https://example.com",
			wantErr:  false,
		},
		{
			name:    "несуществующий короткий URL",
			shortID: "nonexistent",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortener := NewURLShortener()

			var shortID string
			if tt.setupURL != "" {
				var err error
				shortID, err = shortener.Shorten(tt.setupURL)
				if err != nil {
					t.Fatalf("не удалось создать короткий URL: %v", err)
				}
			} else {
				shortID = tt.shortID
			}

			originalURL, err := shortener.GetOriginal(shortID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && originalURL != tt.setupURL {
				t.Errorf("получен = %v, ожидали = %v", originalURL, tt.setupURL)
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
		{"валидный HTTP", "http://example.com", true},
		{"валидный HTTPS", "https://example.com", true},
		{"с параметрами", "https://example.com?param=value", true},
		{"с якорем", "https://example.com#section", true},
		{"без схемы", "example.com", false},
		{"пустая строка", "", false},
		{"FTP", "ftp://example.com", false},
		{"невалидный", "ht!tp://example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL() = %v, ожидали %v", got, tt.want)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	t.Run("генерация уникальных ID", func(t *testing.T) {
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := generateShortID()
			if len(id) < 6 || len(id) > 8 {
				t.Errorf("длина ID = %d, ожидали 6-8", len(id))
			}
			if ids[id] {
				t.Errorf("сгенерирован дублирующийся ID: %s", id)
			}
			ids[id] = true
		}
	})
}
