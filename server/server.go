package server

import (
	"fmt"
	"net/http"

	"03-image-previewer/cache"
	"03-image-previewer/clients"
	"03-image-previewer/config"
	"03-image-previewer/handlers"
	"03-image-previewer/processors"
)

// Server представляет HTTP сервер
type Server struct {
	config *config.Config
	server *http.Server
}

// New создает новый экземпляр Server
func New(cfg *config.Config) (*Server, error) {
	// Создаем кэш
	imageCache, err := cache.New(cfg.CacheSize)
	if err != nil {
		return nil, fmt.Errorf("failed to create cache: %w", err)
	}

	// Создаем HTTP клиент
	httpClient := httpclient.New()

	// Создаем процессор изображений
	processor := processors.New()

	// Создаем обработчик
	imageHandler := handlers.New(imageCache, httpClient, processor)

	// Настраиваем маршруты
	mux := http.NewServeMux()
	mux.HandleFunc("/", imageHandler.HandleImageResize)
	mux.HandleFunc("/health", handlers.HealthHandler())

	server := &http.Server{
		Addr:    cfg.Port,
		Handler: mux,
	}

	return &Server{
		config: cfg,
		server: server,
	}, nil
}

// Start запускает сервер
func (s *Server) Start() error {
	s.config.Print()
	return s.server.ListenAndServe()
}

// GetAddr возвращает адрес сервера
func (s *Server) GetAddr() string {
	return s.server.Addr
}
