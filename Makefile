# Makefile для проекта image-previewer

.PHONY: test test-unit test-integration test-coverage build clean run help docker-compose-up docker-compose-down docker-compose-logs docker-compose-restart docker-compose-ps

# Переменные
BINARY_NAME=image-previewer
BUILD_DIR=build
COVERAGE_DIR=coverage

# Цвета для вывода
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Показать справку
	@echo "$(GREEN)Доступные команды:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

build: ## Собрать приложение
	@echo "$(GREEN)Сборка приложения...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "$(GREEN)Приложение собрано: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

run: ## Запустить приложение через Docker Compose
	@echo "$(GREEN)Запуск приложения через Docker Compose...$(NC)"
	@docker-compose up --build

test: ## Запустить все тесты
	@echo "$(GREEN)Запуск всех тестов...$(NC)"
	@go test -v ./...

test-unit: ## Запустить только unit тесты
	@echo "$(GREEN)Запуск unit тестов...$(NC)"
	@go test -v -short ./cache ./config ./clients ./processors ./handlers

test-integration: ## Запустить только интеграционные тесты
	@echo "$(GREEN)Запуск интеграционных тестов...$(NC)"
	@go test -v ./integration

test-coverage: ## Запустить тесты с покрытием кода
	@echo "$(GREEN)Запуск тестов с покрытием кода...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	@go test -v -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	@go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "$(GREEN)Отчет о покрытии создан: $(COVERAGE_DIR)/coverage.html$(NC)"

test-coverage-func: ## Показать покрытие по функциям
	@echo "$(GREEN)Покрытие по функциям:$(NC)"
	@go test -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	@go tool cover -func=$(COVERAGE_DIR)/coverage.out

benchmark: ## Запустить бенчмарки
	@echo "$(GREEN)Запуск бенчмарков...$(NC)"
	@go test -bench=. -benchmem ./...

lint: ## Запустить линтер
	@echo "$(GREEN)Запуск линтера...$(NC)"
	@go vet ./...
	@go fmt ./...

clean: ## Очистить собранные файлы
	@echo "$(GREEN)Очистка...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@go clean

deps: ## Установить зависимости
	@echo "$(GREEN)Установка зависимостей...$(NC)"
	@go mod download
	@go mod tidy

check: lint test ## Проверить код (линт + тесты)

ci: deps check test-coverage ## Полная проверка для CI/CD

# Тесты для отдельных пакетов
test-cache: ## Тесты для пакета cache
	@go test -v ./cache

test-config: ## Тесты для пакета config
	@go test -v ./config

test-clients: ## Тесты для пакета clients
	@go test -v ./clients

test-processors: ## Тесты для пакета processors
	@go test -v ./processors

test-handlers: ## Тесты для пакета handlers
	@go test -v ./handlers

# Дополнительные команды
install: build ## Установить приложение в GOPATH/bin
	@go install

docker-build: ## Собрать Docker образ
	@echo "$(GREEN)Сборка Docker образа...$(NC)"
	@docker build -t $(BINARY_NAME) .

docker-run: docker-build ## Запустить в Docker
	@echo "$(GREEN)Запуск в Docker...$(NC)"
	@docker run -p 8081:8081 $(BINARY_NAME)

# Docker Compose команды
docker-compose-up: ## Запустить через Docker Compose
	@echo "$(GREEN)Запуск через Docker Compose...$(NC)"
	@docker-compose up --build

docker-compose-down: ## Остановить Docker Compose
	@echo "$(GREEN)Остановка Docker Compose...$(NC)"
	@docker-compose down

docker-compose-logs: ## Показать логи Docker Compose
	@echo "$(GREEN)Логи Docker Compose:$(NC)"
	@docker-compose logs -f

docker-compose-restart: ## Перезапустить Docker Compose
	@echo "$(GREEN)Перезапуск Docker Compose...$(NC)"
	@docker-compose restart

docker-compose-ps: ## Показать статус контейнеров
	@echo "$(GREEN)Статус контейнеров:$(NC)"
	@docker-compose ps

# Показать информацию о проекте
info: ## Показать информацию о проекте
	@echo "$(GREEN)Информация о проекте:$(NC)"
	@echo "  Название: $(BINARY_NAME)"
	@echo "  Go версия: $(shell go version)"
	@echo "  Модули: $(shell go list -m all | wc -l)"
	@echo "  Тесты: $(shell find . -name "*_test.go" | wc -l)"
