.PHONY: help run build test test-race vet tidy docker-build docker-up docker-down migrate-up migrate-down

APP_NAME := platform-backend
BINARY_DIR := bin
MAIN_PATH := ./cmd/api

help: ## Tampilkan daftar command Makefile
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

tidy: ## Download dan rapikan dependency Go
	go mod tidy

run: ## Jalankan aplikasi secara lokal
	go run $(MAIN_PATH)/main.go

build: ## Build binary Go independen untuk production
	mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY_DIR)/$(APP_NAME) $(MAIN_PATH)

test: ## Jalankan seluruh unit & handler test
	go test -v ./...

test-race: ## Jalankan test dengan race detector
	go test -race ./...

vet: ## Jalankan static analysis go vet
	go vet ./...

docker-build: ## Build Docker image
	docker build -t $(APP_NAME):latest .

docker-up: ## Jalankan PostgreSQL & Backend dengan Docker Compose
	docker compose up -d --build

docker-down: ## Matikan layanan Docker Compose
	docker compose down

