package config

import (
	"flag"
	"os"
	"testing"
)

func TestConfig_Load(t *testing.T) {
	// Сохраняем оригинальные аргументы
	originalArgs := os.Args
	defer func() {
		os.Args = originalArgs
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}()

	tests := []struct {
		name     string
		args     []string
		expected *Config
	}{
		{
			name: "default values",
			args: []string{"program"},
			expected: &Config{
				CacheSize: 128,
				Port:      ":8081",
			},
		},
		{
			name: "custom cache size",
			args: []string{"program", "-cache-size", "256"},
			expected: &Config{
				CacheSize: 256,
				Port:      ":8081",
			},
		},
		{
			name: "custom port",
			args: []string{"program", "-port", "9090"},
			expected: &Config{
				CacheSize: 128,
				Port:      ":9090",
			},
		},
		{
			name: "both custom values",
			args: []string{"program", "-cache-size", "512", "-port", "3000"},
			expected: &Config{
				CacheSize: 512,
				Port:      ":3000",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Устанавливаем аргументы командной строки
			os.Args = tt.args
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			config := Load()

			if config.CacheSize != tt.expected.CacheSize {
				t.Errorf("CacheSize = %v, want %v", config.CacheSize, tt.expected.CacheSize)
			}

			if config.Port != tt.expected.Port {
				t.Errorf("Port = %v, want %v", config.Port, tt.expected.Port)
			}
		})
	}
}

func TestConfig_Print(t *testing.T) {
	config := &Config{
		CacheSize: 256,
		Port:      ":9090",
	}

	// Тест не падает при вызове Print
	// В реальном приложении можно было бы перехватить вывод
	config.Print()
}
