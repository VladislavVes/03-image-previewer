package processors

import (
	"testing"

	"03-image-previewer/testdata/images"
)

func TestProcessor_New(t *testing.T) {
	processor := New()
	if processor == nil {
		t.Error("New() returned nil processor")
	}
}

func TestProcessor_ResizeImage(t *testing.T) {
	processor := New()

	tests := []struct {
		name        string
		imgData     []byte
		width       int
		height      int
		wantErr     bool
		expectError string
	}{
		{
			name: "valid jpeg resize",
			imgData: func() []byte {
				data, _ := images.GetGopherOriginal()
				return data
			}(),
			width:   50,
			height:  50,
			wantErr: false,
		},
		{
			name: "resize to larger size",
			imgData: func() []byte {
				data, _ := images.GetGopher50x50()
				return data
			}(),
			width:   200,
			height:  200,
			wantErr: false,
		},
		{
			name: "resize to same size",
			imgData: func() []byte {
				data, _ := images.GetGopher50x50()
				return data
			}(),
			width:   50,
			height:  50,
			wantErr: false,
		},
		{
			name:        "invalid image data",
			imgData:     []byte("invalid image data"),
			width:       100,
			height:      100,
			wantErr:     true,
			expectError: "failed to decode image",
		},
		{
			name:        "empty image data",
			imgData:     []byte{},
			width:       100,
			height:      100,
			wantErr:     true,
			expectError: "failed to decode image",
		},
		{
			name: "zero dimensions",
			imgData: func() []byte {
				data, _ := images.GetGopher50x50()
				return data
			}(),
			width:   0,
			height:  0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := processor.ResizeImage(tt.imgData, tt.width, tt.height)

			if (err != nil) != tt.wantErr {
				t.Errorf("ResizeImage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if err != nil && tt.expectError != "" {
					if err.Error()[:len(tt.expectError)] != tt.expectError {
						t.Errorf("ResizeImage() error = %v, expected to contain %v", err, tt.expectError)
					}
				}
				return
			}

			// Проверяем успешный случай
			if result == nil {
				t.Error("ResizeImage() returned nil result")
			}

			if len(result) == 0 {
				t.Error("ResizeImage() returned empty result")
			}
		})
	}
}

func TestProcessor_ResizeImage_Quality(t *testing.T) {
	processor := New()

	// Загружаем тестовое изображение
	originalData, err := images.GetGopherOriginal()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	// Изменяем размер
	resizedData, err := processor.ResizeImage(originalData, 50, 50)
	if err != nil {
		t.Fatalf("ResizeImage() error = %v", err)
	}

	// Проверяем, что размер изменился (данные должны быть разными)
	if len(resizedData) == len(originalData) {
		t.Error("Expected resized image to have different size than original")
	}

	// Проверяем, что результат меньше оригинала (из-за уменьшения размера)
	if len(resizedData) >= len(originalData) {
		t.Error("Expected resized image to be smaller than original")
	}
}

func TestProcessor_ResizeImage_DifferentSizes(t *testing.T) {
	processor := New()

	originalData, err := images.GetGopherOriginal()
	if err != nil {
		t.Fatalf("Failed to load test image: %v", err)
	}

	testCases := []struct {
		width  int
		height int
	}{
		{50, 50},
		{100, 100},
		{150, 150},
		{300, 300},
		{50, 100},
		{100, 50},
	}

	for _, tc := range testCases {
		t.Run("", func(t *testing.T) {
			result, err := processor.ResizeImage(originalData, tc.width, tc.height)
			if err != nil {
				t.Errorf("ResizeImage(%d, %d) error = %v", tc.width, tc.height, err)
				return
			}

			if result == nil {
				t.Errorf("ResizeImage(%d, %d) returned nil result", tc.width, tc.height)
			}
		})
	}
}
