package main

import (
	"log"

	_ "image/gif"
	_ "image/png"

	"03-image-previewer/config"
	"03-image-previewer/server"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Создаем и запускаем сервер
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Запускаем сервер
	if err := srv.Start(); err != nil {
		log.Fatalf("Error starting the server: %v", err)
	}
}
