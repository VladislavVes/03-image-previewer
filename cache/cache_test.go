package cache

import (
	"testing"
)

func TestImageCache_New(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{
			name:    "valid size",
			size:    10,
			wantErr: false,
		},
		{
			name:    "zero size",
			size:    0,
			wantErr: true,
		},
		{
			name:    "negative size",
			size:    -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache, err := New(tt.size)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && cache == nil {
				t.Error("New() returned nil cache when no error expected")
			}
		})
	}
}

func TestImageCache_GetSet(t *testing.T) {
	cache, err := New(5)
	if err != nil {
		t.Fatalf("Failed to create cache: %v", err)
	}

	// Тест пустого кэша
	if _, ok := cache.Get("nonexistent"); ok {
		t.Error("Expected false for nonexistent key")
	}

	// Тест добавления и получения
	testData := []byte("test image data")
	key := "test-key"

	cache.Set(key, testData)

	retrievedData, ok := cache.Get(key)
	if !ok {
		t.Error("Expected to find key in cache")
	}

	if string(retrievedData) != string(testData) {
		t.Errorf("Expected %s, got %s", string(testData), string(retrievedData))
	}
}

func TestImageCache_LRUBehavior(t *testing.T) {
	cache, err := New(3)
	if err != nil {
		t.Fatalf("Failed to create cache: %v", err)
	}

	// Добавляем 3 элемента
	cache.Set("key1", []byte("data1"))
	cache.Set("key2", []byte("data2"))
	cache.Set("key3", []byte("data3"))

	// Проверяем, что все элементы есть
	if _, ok := cache.Get("key1"); !ok {
		t.Error("Expected key1 to be in cache")
	}
	if _, ok := cache.Get("key2"); !ok {
		t.Error("Expected key2 to be in cache")
	}
	if _, ok := cache.Get("key3"); !ok {
		t.Error("Expected key3 to be in cache")
	}

	// Добавляем 4-й элемент, который должен вытеснить key1
	cache.Set("key4", []byte("data4"))

	// key1 должен быть вытеснен
	if _, ok := cache.Get("key1"); ok {
		t.Error("Expected key1 to be evicted from cache")
	}

	// Остальные ключи должны остаться
	if _, ok := cache.Get("key2"); !ok {
		t.Error("Expected key2 to still be in cache")
	}
	if _, ok := cache.Get("key3"); !ok {
		t.Error("Expected key3 to still be in cache")
	}
	if _, ok := cache.Get("key4"); !ok {
		t.Error("Expected key4 to be in cache")
	}
}

func TestGenerateKey(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		url    string
		want   string
	}{
		{
			name:   "basic case",
			width:  100,
			height: 200,
			url:    "example.com/image.jpg",
			want:   "100x200|example.com/image.jpg",
		},
		{
			name:   "zero dimensions",
			width:  0,
			height: 0,
			url:    "test.com/img.png",
			want:   "0x0|test.com/img.png",
		},
		{
			name:   "empty url",
			width:  50,
			height: 50,
			url:    "",
			want:   "50x50|",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateKey(tt.width, tt.height, tt.url)
			if got != tt.want {
				t.Errorf("GenerateKey() = %v, want %v", got, tt.want)
			}
		})
	}
}
