package httpclient

import (
	"testing"

	"03-image-previewer/testutils"
)

func TestClient_FetchImage(t *testing.T) {
	// Создаем мок сервер
	mockServer := testutils.NewMockHTTPServer()
	mockServer.Start()
	defer mockServer.Stop()

	client := New()

	tests := []struct {
		name        string
		url         string
		wantErr     bool
		expectError string
	}{
		{
			name:    "valid jpeg image",
			url:     mockServer.URL() + "/valid-image.jpg",
			wantErr: false,
		},
		{
			name:        "not found",
			url:         mockServer.URL() + "/not-found",
			wantErr:     true,
			expectError: "bad status: 404 Not Found",
		},
		{
			name:        "server error",
			url:         mockServer.URL() + "/server-error",
			wantErr:     true,
			expectError: "bad status: 500 Internal Server Error",
		},
		{
			name:        "invalid url",
			url:         "invalid-url",
			wantErr:     true,
			expectError: "failed to fetch image",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, contentType, err := client.FetchImage(tt.url)

			if (err != nil) != tt.wantErr {
				t.Errorf("FetchImage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if err != nil && tt.expectError != "" {
					if err.Error()[:len(tt.expectError)] != tt.expectError {
						t.Errorf("FetchImage() error = %v, expected to contain %v", err, tt.expectError)
					}
				}
				return
			}

			// Проверяем успешный случай
			if data == nil {
				t.Error("FetchImage() returned nil data")
			}

			if contentType == "" {
				t.Error("FetchImage() returned empty contentType")
			}
		})
	}
}

func TestClient_New(t *testing.T) {
	client := New()
	if client == nil || client.httpClient == nil {
		t.Error("New() returned nil")
	}
}

func TestClient_FetchImage_ContentType(t *testing.T) {
	mockServer := testutils.NewMockHTTPServer()
	mockServer.Start()
	defer mockServer.Stop()

	client := New()

	// Тест JPEG
	data, contentType, err := client.FetchImage(mockServer.URL() + "/valid-image.jpg")
	if err != nil {
		t.Fatalf("FetchImage() error = %v", err)
	}

	if contentType != "image/jpeg" {
		t.Errorf("Expected content type 'image/jpeg', got '%s'", contentType)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty data")
	}
}
