package processors

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"

	"github.com/nfnt/resize"
)

// Processor обрабатывает изображения (изменение размера, кодирование)
type Processor struct{}

// New создает новый экземпляр Processor
func New() *Processor {
	return &Processor{}
}

// ResizeImage изменяет размер изображения и кодирует в JPEG
func (p *Processor) ResizeImage(imgData []byte, width, height int) ([]byte, error) {
	// Декодируем изображение
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Изменяем размер
	resized := resize.Resize(uint(width), uint(height), img, resize.Lanczos3)

	// Кодируем в JPEG
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 90}); err != nil {
		return nil, fmt.Errorf("failed to encode jpeg: %w", err)
	}

	return buf.Bytes(), nil
}
