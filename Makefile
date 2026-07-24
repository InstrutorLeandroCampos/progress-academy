.PHONY: dev build migrate-up migrate-down migrate-version tidy

dev:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-version:
	go run ./cmd/migrate version

tidy:
	go mod tidy
