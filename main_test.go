package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateAsciiWord(t *testing.T) {
	bannerLines, err := readBannerFile("standard.txt")
	if err != nil {
		t.Fatalf("Не удалось прочитать баннер: %v", err)
	}
	_, err = generateAsciiWord("Hi", bannerLines)
	if err != nil {
		t.Errorf("ожидался успех на латинице, получили ошибку: %v", err)
	}
	_, err = generateAsciiWord("Привет", bannerLines)
	if err == nil {
		t.Errorf("ожидалась ошибка на кириллице, но её не было")
	}
}

func TestGenerateAsciiWordTable(t *testing.T) {
	bannerLines, err := readBannerFile("standard.txt")
	if err != nil {
		t.Fatalf("не удалось прочитать баннер: %v", err)
	}

	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{"латиница", "Hello", false},
		{"цифры", "123", false},
		{"спецсимволы", "!@#", false},
		{"кириллица", "Привет", true},
		{"эмодзи", "😀", true},
		{"пустая строка", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := generateAsciiWord(tc.input, bannerLines)
			if tc.wantError && err == nil {
				t.Errorf("ожидалась ошибка для %q, но её не было", tc.input)
			}
			if !tc.wantError && err != nil {
				t.Errorf("ошибка не ожидалась для %q, но получили: %v", tc.input, err)
			}
		})
	}
}

func TestReadBannerFile(t *testing.T) {
	lines, err := readBannerFile("standard.txt")
	if err != nil {
		t.Errorf("ожидался успех на standard.txt, получили ошибку: %v", err)
	}
	if len(lines) == 0 {
		t.Errorf("файл прочитан, но строк нет — баннер пустой?")
	}

	_, err = readBannerFile("nonexistent.txt")
	if err == nil {
		t.Errorf("ожидалась ошибка на несуществующем файле, но её не было")
	}
}

func TestHomeHandler(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"главная страница", "/", http.StatusOK},
		{"несуществующий путь", "/abc", http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			homeHandler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("путь %q: ожидался статус %d, получили %d",
					tc.path, tc.wantStatus, rec.Code)
			}
		})
	}
}
