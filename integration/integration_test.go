package integration

import (
	"bytes"
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"03-image-previewer/cache"
	httpclient "03-image-previewer/clients"
	"03-image-previewer/config"
	"03-image-previewer/handlers"
	"03-image-previewer/processors"
	"03-image-previewer/server"
	"03-image-previewer/testdata/images"
)

// setupTestComponents создает компоненты для тестирования
func setupTestComponents(t *testing.T, cacheSize int) (*cache.ImageCache, *httpclient.Client, *processors.Processor, *handlers.ImageHandler) {
	imageCache, err := cache.New(cacheSize)
	if err != nil {
		t.Fatalf("Failed to create cache: %v", err)
	}

	httpClient := httpclient.New()
	processor := processors.New()
	handler := handlers.New(imageCache, httpClient, processor)

	return imageCache, httpClient, processor, handler
}

// createTestImageServer создает HTTP сервер с тестовым изображением
func createTestImageServer(t *testing.T) *httptest.Server {
	testImageData, err := images.GetGopherOriginal()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, err2 := w.Write(testImageData)
		if err2 != nil {
			t.Fatal("Expected no error")
		}
	}))
}

// validateImageResponse проверяет, что ответ является валидным изображением
func validateImageResponse(t *testing.T, w *httptest.ResponseRecorder) {
	validateImageResponseWithContentType(t, w, "image/jpeg")
}

// validateImageResponseWithContentType проверяет, что ответ является валидным изображением с ожидаемым Content-Type
func validateImageResponseWithContentType(t *testing.T, w *httptest.ResponseRecorder, expectedContentType string) {
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	responseData := w.Body.Bytes()
	if len(responseData) == 0 {
		t.Fatal("Expected non-empty response")
	}

	// Проверяем, что это валидное изображение
	_, _, err := image.Decode(bytes.NewReader(responseData))
	if err != nil {
		t.Fatalf("Response is not a valid image: %v", err)
	}

	// Проверяем заголовки
	contentType := w.Header().Get("Content-Type")
	if contentType != expectedContentType {
		t.Errorf("Expected Content-Type '%s', got '%s'", expectedContentType, contentType)
	}
}

// TestFullImageProcessingFlow тестирует полный поток обработки изображений
func TestFullImageProcessingFlow(t *testing.T) {
	// Создаем HTTP сервер с тестовым изображением
	imageServer := createTestImageServer(t)
	defer imageServer.Close()

	// Создаем компоненты
	_, _, _, handler := setupTestComponents(t, 10)

	// Тестируем полный поток
	imageURL := imageServer.URL // Используем полный URL с протоколом
	path := fmt.Sprintf("/fill/100/100/%s", imageURL)

	req := httptest.NewRequest("GET", path, nil)
	w := httptest.NewRecorder()

	handler.HandleImageResize(w, req)

	// Проверяем результат
	validateImageResponse(t, w)
}

// TestServerIntegration тестирует интеграцию сервера
func TestServerIntegration(t *testing.T) {
	// Создаем конфигурацию для тестирования
	cfg := &config.Config{
		CacheSize: 5,
		Port:      ":8081",
	}

	// Создаем сервер
	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Проверяем, что сервер создался корректно
	if srv == nil {
		t.Fatal("Server is nil")
	}

	// Проверяем адрес сервера
	addr := srv.GetAddr()
	if addr == "" {
		t.Fatal("Server address is empty")
	}

	// Проверяем, что адрес содержит порт
	if !strings.Contains(addr, "8081") {
		t.Errorf("Expected port 8081 in address, got: %s", addr)
	}
}

// TestCacheIntegration тестирует интеграцию кэша
func TestCacheIntegration(t *testing.T) {
	// Создаем компоненты
	imageCache, _ := cache.New(3)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := handlers.New(imageCache, httpClient, processor)

	// Загружаем тестовое изображение
	testImageData, err := images.GetGopherOriginal()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	// Создаем HTTP сервер для изображений
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, err := w.Write(testImageData)
		if err != nil {
			t.Fatal("Expected no error")
		}
	}))
	defer imageServer.Close()

	imageURL := imageServer.URL
	path := fmt.Sprintf("/fill/50/50/%s", imageURL)

	// Первый запрос - должен загрузить изображение
	req1 := httptest.NewRequest("GET", path, nil)
	w1 := httptest.NewRecorder()
	handler.HandleImageResize(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed with status %d", w1.Code)
	}

	firstResponse := w1.Body.Bytes()

	// Второй запрос - должен взять из кэша
	req2 := httptest.NewRequest("GET", path, nil)
	w2 := httptest.NewRecorder()
	handler.HandleImageResize(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("Second request failed with status %d", w2.Code)
	}

	secondResponse := w2.Body.Bytes()

	// Проверяем, что ответы идентичны
	if !bytes.Equal(firstResponse, secondResponse) {
		t.Error("Expected cached response to be identical to first response")
	}

	// Проверяем, что кэш содержит наш ключ
	cacheKey := cache.GenerateKey(50, 50, imageURL)
	if _, ok := imageCache.Get(cacheKey); !ok {
		t.Error("Expected image to be in cache")
	}
}

// TestErrorHandlingIntegration тестирует обработку ошибок в интеграции
func TestErrorHandlingIntegration(t *testing.T) {
	// Создаем компоненты
	imageCache, _ := cache.New(10)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := handlers.New(imageCache, httpClient, processor)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "invalid path format",
			path:           "/invalid/path",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid dimensions",
			path:           "/fill/invalid/height/test.com/image.jpg",
			expectedStatus: http.StatusNotFound, // Регулярное выражение не совпадает, поэтому 404
		},
		{
			name:           "invalid width",
			path:           "/fill/abc/100/test.com/image.jpg",
			expectedStatus: http.StatusNotFound, // Регулярное выражение не совпадает
		},
		{
			name:           "invalid height",
			path:           "/fill/100/xyz/test.com/image.jpg",
			expectedStatus: http.StatusNotFound, // Регулярное выражение не совпадает
		},
		{
			name:           "nonexistent image",
			path:           "/fill/100/100/nonexistent.com/image.jpg",
			expectedStatus: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			handler.HandleImageResize(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// TestPerformanceIntegration тестирует производительность
func TestPerformanceIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Создаем компоненты
	imageCache, _ := cache.New(100)
	httpClient := httpclient.New()
	processor := processors.New()
	handler := handlers.New(imageCache, httpClient, processor)

	// Загружаем тестовое изображение
	testImageData, err := images.GetGopherOriginal()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	// Создаем HTTP сервер для изображений
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, err := w.Write(testImageData)
		if err != nil {
			t.Fatal("Expected no error")
		}
	}))
	defer imageServer.Close()

	imageURL := imageServer.URL
	path := fmt.Sprintf("/fill/200/200/%s", imageURL)

	// Тестируем производительность
	numRequests := 10
	start := time.Now()

	for i := 0; i < numRequests; i++ {
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		handler.HandleImageResize(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Request %d failed with status %d", i+1, w.Code)
		}
	}

	elapsed := time.Since(start)
	avgTime := elapsed / time.Duration(numRequests)

	t.Logf("Processed %d requests in %v (avg: %v per request)", numRequests, elapsed, avgTime)

	// Проверяем, что среднее время обработки разумное (менее 1 секунды)
	if avgTime > time.Second {
		t.Errorf("Average processing time %v is too slow", avgTime)
	}
}

// TestConcurrentRequests тестирует обработку конкурентных запросов
func TestConcurrentRequests(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent test in short mode")
	}

	// Создаем компоненты
	_, _, _, handler := setupTestComponents(t, 50)

	// Создаем HTTP сервер с тестовым изображением
	imageServer := createTestImageServer(t)
	defer imageServer.Close()

	imageURL := imageServer.URL
	path := fmt.Sprintf("/fill/100/100/%s", imageURL)

	// Количество конкурентных запросов
	numRequests := 20
	results := make(chan error, numRequests)

	// Запускаем конкурентные запросы
	for i := 0; i < numRequests; i++ {
		go func() {
			req := httptest.NewRequest("GET", path, nil)
			w := httptest.NewRecorder()
			handler.HandleImageResize(w, req)

			if w.Code != http.StatusOK {
				results <- fmt.Errorf("request failed with status %d", w.Code)
				return
			}

			// Проверяем, что ответ валидный
			responseData := w.Body.Bytes()
			if len(responseData) == 0 {
				results <- fmt.Errorf("empty response")
				return
			}

			results <- nil
		}()
	}

	// Собираем результаты
	var errors []error
	for i := 0; i < numRequests; i++ {
		if err := <-results; err != nil {
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		t.Errorf("Concurrent requests failed: %v", errors)
	}
}

// TestCacheEviction тестирует вытеснение из кэша
func TestCacheEviction(t *testing.T) {
	// Создаем кэш с размером 2
	imageCache, _, _, handler := setupTestComponents(t, 2)

	// Создаем HTTP сервер с тестовым изображением
	imageServer := createTestImageServer(t)
	defer imageServer.Close()

	imageURL := imageServer.URL

	// Делаем 3 запроса с разными размерами
	sizes := []struct{ w, h int }{{50, 50}, {100, 100}, {150, 150}}

	for i, size := range sizes {
		path := fmt.Sprintf("/fill/%d/%d/%s", size.w, size.h, imageURL)
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()

		handler.HandleImageResize(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("Request %d failed with status %d", i+1, w.Code)
		}
	}

	// Проверяем, что в кэше только 2 элемента (последние 2)
	cacheKey1 := cache.GenerateKey(100, 100, imageURL)
	cacheKey2 := cache.GenerateKey(150, 150, imageURL)
	cacheKey3 := cache.GenerateKey(50, 50, imageURL)

	if _, ok := imageCache.Get(cacheKey1); !ok {
		t.Error("Expected second image to be in cache")
	}
	if _, ok := imageCache.Get(cacheKey2); !ok {
		t.Error("Expected third image to be in cache")
	}
	if _, ok := imageCache.Get(cacheKey3); ok {
		t.Error("Expected first image to be evicted from cache")
	}
}
