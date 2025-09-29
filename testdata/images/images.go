package images

import (
	"embed"
	"io"
)

//go:embed *.jpg
var imageFiles embed.FS

// GetGopherOriginal возвращает оригинальное изображение gopher (1024x504)
func GetGopherOriginal() ([]byte, error) {
	return imageFiles.ReadFile("_gopher_original_1024x504.jpg")
}

// GetGopher50x50 возвращает изображение gopher размером 50x50
func GetGopher50x50() ([]byte, error) {
	return imageFiles.ReadFile("gopher_50x50.jpg")
}

// GetGopherOriginalReader возвращает io.Reader для оригинального изображения gopher
func GetGopherOriginalReader() (io.Reader, error) {
	data, err := imageFiles.ReadFile("_gopher_original_1024x504.jpg")
	if err != nil {
		return nil, err
	}
	return &reader{data: data}, nil
}

// GetGopher50x50Reader возвращает io.Reader для изображения gopher 50x50
func GetGopher50x50Reader() (io.Reader, error) {
	data, err := imageFiles.ReadFile("gopher_50x50.jpg")
	if err != nil {
		return nil, err
	}
	return &reader{data: data}, nil
}

// reader реализует io.Reader для данных изображения
type reader struct {
	data []byte
	pos  int
}

func (r *reader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
