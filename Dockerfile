# Используем официальный образ Go для сборки
FROM golang:1.23-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o image-previewer .

# Используем минимальный образ для запуска
FROM alpine:latest

# Устанавливаем ca-certificates и wget для HTTPS запросов и healthcheck
RUN apk --no-cache add ca-certificates wget

# Создаем пользователя для безопасности
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем собранное приложение из builder stage
COPY --from=builder /app/image-previewer .

# Меняем владельца файла
RUN chown appuser:appgroup image-previewer

# Переключаемся на непривилегированного пользователя
USER appuser

# Открываем порт
EXPOSE 8081

# Запускаем приложение
CMD ["./image-previewer"]
