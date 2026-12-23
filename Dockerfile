# Этап 1: сборка приложения
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Сначала копируем зависимости для кеширования слоёв
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o server ./cmd

# Этап 2: запуск приложения
FROM alpine:3.22

WORKDIR /app

# Сертификаты для HTTPS и непривилегированный пользователь
RUN apk --no-cache add ca-certificates \
    && adduser -D -u 10001 appuser \
    && mkdir -p /app/data \
    && chown -R appuser:appuser /app

# Копируем бинарник из этапа сборки
COPY --from=builder --chown=appuser:appuser /app/server ./server

# Приложение будет работать от непривилегированного пользователя
USER appuser

EXPOSE 8081

CMD ["./server"]
