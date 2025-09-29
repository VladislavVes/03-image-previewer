package config

import (
	"flag"
	"fmt"
)

// Config содержит конфигурацию сервера
type Config struct {
	CacheSize int
	Port      string
}

// Load загружает конфигурацию из флагов командной строки
func Load() *Config {
	cacheSize := flag.Int("cache-size", 128, "max number of cached images")
	port := flag.String("port", "8081", "server port")
	flag.Parse()

	return &Config{
		CacheSize: *cacheSize,
		Port:      ":" + *port,
	}
}

// Print выводит информацию о конфигурации
func (c *Config) Print() {
	fmt.Printf("Cache initialized with size = %d\n", c.CacheSize)
	fmt.Printf("Starting server at port %s\n", c.Port)
}
