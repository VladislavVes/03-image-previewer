package httpclient

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client предоставляет методы для загрузки изображений
type Client struct {
	httpClient *http.Client
}

// New создает новый экземпляр Client
func New() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

// FetchImage загружает изображение по URL
func (c *Client) FetchImage(url string) ([]byte, string, error) {
	// Если URL уже содержит протокол, используем его как есть
	fullURL := url
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		fullURL = "https://" + url
	}

	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("bad status: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response body: %w", err)
	}

	// пробуем взять Content-Type из ответа
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return data, contentType, nil
}
