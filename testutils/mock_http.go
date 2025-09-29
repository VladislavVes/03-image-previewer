package testutils

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"03-image-previewer/testdata/images"
)

// MockHTTPServer создает мок HTTP сервер для тестирования
type MockHTTPServer struct {
	server *httptest.Server
}

// NewMockHTTPServer создает новый мок HTTP сервер
func NewMockHTTPServer() *MockHTTPServer {
	return &MockHTTPServer{}
}

// Start запускает мок сервер
func (m *MockHTTPServer) Start() {
	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Обрабатываем различные пути
		switch r.URL.Path {
		case "/valid-image.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
			// Возвращаем реальное изображение gopher
			imageData, err := images.GetGopherOriginal()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_, err := w.Write([]byte("Failed to load test image"))
				if err != nil {
					log.Fatalf("Failed to write response: %v", err)
					return
				}
				return
			}
			_, err = w.Write(imageData)
			if err != nil {
				log.Fatalf("Failed to write response: %v", err)
				return
			}
		case "/not-found":
			w.WriteHeader(http.StatusNotFound)
			_, err := w.Write([]byte("Not Found"))
			if err != nil {
				log.Fatalf("Failed to write response: %v", err)
				return
			}
		case "/server-error":
			w.WriteHeader(http.StatusInternalServerError)
			_, err := w.Write([]byte("Internal Server Error"))
			if err != nil {
				log.Fatalf("Failed to write response: %v", err)
				return
			}
		case "/slow-response":
			// Имитируем медленный ответ
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
			_, err := io.Copy(w, strings.NewReader("slow response data"))
			if err != nil {
				log.Fatalf("Failed to write response: %v", err)
				return
			}
		default:
			w.WriteHeader(http.StatusNotFound)
			_, err := w.Write([]byte("Not Found"))
			if err != nil {
				log.Fatalf("Failed to write response: %v", err)
				return
			}
		}
	}))
}

// Stop останавливает мок сервер
func (m *MockHTTPServer) Stop() {
	if m.server != nil {
		m.server.Close()
	}
}

// URL возвращает URL мок сервера
func (m *MockHTTPServer) URL() string {
	if m.server == nil {
		return ""
	}
	return m.server.URL
}

// GetImageURL возвращает URL для получения тестового изображения
func (m *MockHTTPServer) GetImageURL() string {
	baseURL := strings.TrimPrefix(m.URL(), "http://")
	return fmt.Sprintf("%s/valid-image.jpg", baseURL)
}

// GetNotFoundURL возвращает URL, который вернет 404
func (m *MockHTTPServer) GetNotFoundURL() string {
	baseURL := strings.TrimPrefix(m.URL(), "http://")
	return fmt.Sprintf("%s/not-found", baseURL)
}

// GetServerErrorURL возвращает URL, который вернет 500
func (m *MockHTTPServer) GetServerErrorURL() string {
	baseURL := strings.TrimPrefix(m.URL(), "http://")
	return fmt.Sprintf("%s/server-error", baseURL)
}
