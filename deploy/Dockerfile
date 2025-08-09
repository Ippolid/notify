# syntax=docker/dockerfile:1
######################## stage 1: build ########################
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0 GOOS=linux
# Исправлены пути сборки, чтобы они указывали на файлы
RUN go build -o producer ./cmd/producer.go
RUN go build -o consumer ./cmd/consumer.go

######################## stage 2: runtime ######################
FROM alpine:3.20
RUN apk update && apk add --no-cache ca-certificates tzdata && rm -rf /var/cache/apk/*
WORKDIR /app
COPY --from=builder /app/producer .
COPY --from=builder /app/consumer .
RUN chmod +x producer consumer