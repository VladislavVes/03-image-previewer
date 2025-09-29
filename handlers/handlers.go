package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"

	"03-image-previewer/cache"
	"03-image-previewer/clients"
	"03-image-previewer/processors"
)

// ImageHandler обрабатывает HTTP запросы для изменения размера изображений
type ImageHandler struct {
	cache      *cache.ImageCache
	httpClient *httpclient.Client
	processor  *processors.Processor
	regex      *regexp.Regexp
}

// New создает новый экземпляр ImageHandler
func New(cache *cache.ImageCache, httpClient *httpclient.Client, processor *processors.Processor) *ImageHandler {
	return &ImageHandler{
		cache:      cache,
		httpClient: httpClient,
		processor:  processor,
		regex:      regexp.MustCompile(`^/fill/(\d+)/(\d+)/(.*)$`),
	}
}

// HandleImageResize обрабатывает запросы на изменение размера изображений
func (h *ImageHandler) HandleImageResize(w http.ResponseWriter, r *http.Request) {
	matches := h.regex.FindStringSubmatch(r.URL.Path)
	if len(matches) != 4 {
		http.NotFound(w, r)
		return
	}

	width, err := strconv.Atoi(matches[1])
	if err != nil {
		http.Error(w, "invalid width", http.StatusBadRequest)
		return
	}

	height, err := strconv.Atoi(matches[2])
	if err != nil {
		http.Error(w, "invalid height", http.StatusBadRequest)
		return
	}

	url := matches[3]

	fmt.Printf("resize to %dx%d, url=%s\n", width, height, url)
	cacheKey := cache.GenerateKey(width, height, url)

	// Проверяем кэш
	if imgBytes, ok := h.cache.Get(cacheKey); ok {
		fmt.Println(">> from cache:", cacheKey)
		h.writeImageResponse(w, imgBytes, "image/jpeg")
		return
	}

	fmt.Println(">> fetch + resize:", cacheKey)

	// Загружаем изображение
	data, contentType, err := h.httpClient.FetchImage(url)
	if err != nil {
		fmt.Printf(">> error fetching image: %v\n", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}

	// Обрабатываем изображение
	imgBytes, err := h.processor.ResizeImage(data, width, height)
	if err != nil {
		fmt.Printf(">> error processing image: %v\n", err)
		http.Error(w, "failed to process image: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Сохраняем в кэш
	h.cache.Set(cacheKey, imgBytes)

	// Отправляем ответ
	h.writeImageResponse(w, imgBytes, contentType)
}

// writeImageResponse записывает изображение в HTTP ответ
func (h *ImageHandler) writeImageResponse(w http.ResponseWriter, imgBytes []byte, contentType string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(imgBytes)))
	_, err := w.Write(imgBytes)
	if err != nil {
		fmt.Printf("Failed to write response: %v\n", err)
		return
	}
}
