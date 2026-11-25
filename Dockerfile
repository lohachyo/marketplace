FROM golang:1.22-alpine AS builder
WORKDIR /app

# 1. Копируем ВЕСЬ код проекта сразу
COPY . .

# 2. Синхронизируем зависимости (эта команда создаст go.sum внутри контейнера)
RUN go mod tidy

# 3. Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

# Финальный лёгкий образ для запуска
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app

# Копируем собранный сервер и миграции из этапа builder
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
CMD ["./server"]