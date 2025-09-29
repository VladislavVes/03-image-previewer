package cache

import (
	"fmt"

	"github.com/hashicorp/golang-lru/v2"
)

// ImageCache управляет кэшированием изображений
type ImageCache struct {
	cache *lru.Cache[string, []byte]
}

// New создает новый экземпляр ImageCache
func New(size int) (*ImageCache, error) {
	lruCache, err := lru.New[string, []byte](size)
	if err != nil {
		return nil, fmt.Errorf("failed to create cache: %w", err)
	}

	return &ImageCache{
		cache: lruCache,
	}, nil
}

// Get получает изображение из кэша по ключу
func (ic *ImageCache) Get(key string) ([]byte, bool) {
	return ic.cache.Get(key)
}

// Set сохраняет изображение в кэш
func (ic *ImageCache) Set(key string, data []byte) {
	ic.cache.Add(key, data)
}

// GenerateKey создает ключ кэша для изображения
func GenerateKey(width, height int, url string) string {
	return fmt.Sprintf("%dx%d|%s", width, height, url)
}
