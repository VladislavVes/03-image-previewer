package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"03-image-previewer/cache"
	"03-image-previewer/clients"
	"03-image-previewer/processors"
	"03-image-previewer/testdata/images"
	"03-image-previewer/testutils"
)

func TestImageHandler_New(t *testing.T) {
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()

	handler := New(imageCache, httpClient, processor)
	if handler == nil {
		t.Error("New() returned nil handler")
	}
}

func TestImageHandler_HandleImageResize(t *testing.T) {
	// Создаем мок сервер для изображений
	mockServer := testutils.NewMockHTTPServer()
	mockServer.Start()
	defer mockServer.Stop()

	// Создаем компоненты
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := New(imageCache, httpClient, processor)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "valid resize request",
			path:           "/fill/100/100/" + mockServer.URL() + "/valid-image.jpg",
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:           "invalid path format",
			path:           "/invalid/path",
			expectedStatus: http.StatusNotFound,
			expectError:    false,
		},
		{
			name:           "invalid width",
			path:           "/fill/invalid/100/test.com/image.jpg",
			expectedStatus: http.StatusNotFound,
			expectError:    false,
		},
		{
			name:           "invalid height",
			path:           "/fill/100/invalid/test.com/image.jpg",
			expectedStatus: http.StatusNotFound,
			expectError:    false,
		},
		{
			name:           "missing parameters",
			path:           "/fill/100",
			expectedStatus: http.StatusNotFound,
			expectError:    false,
		},
		{
			name:           "image not found",
			path:           "/fill/100/100/" + mockServer.URL() + "/not-found",
			expectedStatus: http.StatusBadGateway,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			handler.HandleImageResize(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("HandleImageResize() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			// Для успешных запросов проверяем заголовки
			if tt.expectedStatus == http.StatusOK {
				contentType := w.Header().Get("Content-Type")
				if contentType == "" {
					t.Error("Expected Content-Type header")
				}

				contentLength := w.Header().Get("Content-Length")
				if contentLength == "" {
					t.Error("Expected Content-Length header")
				}

				if w.Body.Len() == 0 {
					t.Error("Expected non-empty response body")
				}
			}
		})
	}
}

func TestImageHandler_CacheBehavior(t *testing.T) {
	// Создаем мок сервер
	mockServer := testutils.NewMockHTTPServer()
	mockServer.Start()
	defer mockServer.Stop()

	// Создаем компоненты
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := New(imageCache, httpClient, processor)

	path := "/fill/100/100/" + mockServer.URL() + "/valid-image.jpg"

	// Первый запрос - должен загрузить и обработать изображение
	req1 := httptest.NewRequest("GET", path, nil)
	w1 := httptest.NewRecorder()
	handler.HandleImageResize(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed with status %d", w1.Code)
	}

	// Второй запрос - должен взять из кэша
	req2 := httptest.NewRequest("GET", path, nil)
	w2 := httptest.NewRecorder()
	handler.HandleImageResize(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("Second request failed with status %d", w2.Code)
	}

	// Проверяем, что ответы одинаковые (из кэша)
	if w1.Body.String() != w2.Body.String() {
		t.Error("Expected cached response to be identical to first response")
	}

	// Проверяем, что данные в кеше
	expectedKey := cache.GenerateKey(100, 100, mockServer.URL()+"/valid-image.jpg")
	_, ok := imageCache.Get(expectedKey)

	if !ok {
		t.Error("Expected value in cache")
	}
}

func TestImageHandler_WriteImageResponse(t *testing.T) {
	// Загружаем тестовые данные
	testImageData, err := images.GetGopher50x50()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	// Создаем компоненты
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := New(imageCache, httpClient, processor)

	// Создаем запрос и ответ
	w := httptest.NewRecorder()

	// Вызываем приватный метод через рефлексию или создаем публичный метод для тестирования
	// Для простоты создадим публичный метод для тестирования
	handler.writeImageResponse(w, testImageData, "image/jpeg")

	// Проверяем заголовки
	contentType := w.Header().Get("Content-Type")
	if contentType != "image/jpeg" {
		t.Errorf("Expected Content-Type 'image/jpeg', got '%s'", contentType)
	}

	contentLength := w.Header().Get("Content-Length")
	expectedLength := len(testImageData)
	if contentLength != fmt.Sprintf("%d", expectedLength) {
		t.Errorf("Expected Content-Length '%d', got '%s'", expectedLength, contentLength)
	}

	// Проверяем тело ответа
	if w.Body.Len() != len(testImageData) {
		t.Errorf("Expected body length %d, got %d", len(testImageData), w.Body.Len())
	}
}

func TestImageHandler_RegexMatching(t *testing.T) {
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := New(imageCache, httpClient, processor)

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "valid format",
			path:     "/fill/100/200/example.com/image.jpg",
			expected: true,
		},
		{
			name:     "valid format with subdomain",
			path:     "/fill/50/75/sub.example.com/path/to/image.png",
			expected: true,
		},
		{
			name:     "invalid format - missing height",
			path:     "/fill/100/example.com/image.jpg",
			expected: false,
		},
		{
			name:     "invalid format - missing width",
			path:     "/fill//200/example.com/image.jpg",
			expected: false,
		},
		{
			name:     "invalid format - wrong prefix",
			path:     "/resize/100/200/example.com/image.jpg",
			expected: false,
		},
		{
			name:     "empty path",
			path:     "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := handler.regex.FindStringSubmatch(tt.path)
			hasMatch := len(matches) == 4

			if hasMatch != tt.expected {
				t.Errorf("Regex matching for '%s' = %v, want %v", tt.path, hasMatch, tt.expected)
			}
		})
	}
}
