SHELL := /bin/bash

.PHONY: help
help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: setup
setup: ## Setup the project (install dependencies)
	go mod download
	go mod tidy
	cp .env.example .env

.PHONY: build
build: ## Build the application
	go build -o bin/api ./cmd/api

.PHONY: run
run: ## Run the application
	go run ./cmd/api/main.go

.PHONY: dev
dev: ## Run the application with hot reload (requires air)
	air

.PHONY: test
test: ## Run tests
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

.PHONY: docker-build
docker-build: ## Build Docker image
	docker build -t go-ticketing-api:latest .

.PHONY: docker-up
docker-up: ## Start all services with Docker Compose
	docker-compose up -d

.PHONY: docker-down
docker-down: ## Stop all services with Docker Compose
	docker-compose down

.PHONY: docker-logs
docker-logs: ## View Docker Compose logs
	docker-compose logs -f

.PHONY: migrate-up
migrate-up: ## Run database migrations
	go run ./cmd/api/main.go

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out

.PHONY: lint
lint: ## Run linter
	golangci-lint run

.PHONY: fmt
fmt: ## Format code
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: mod-tidy
mod-tidy: ## Tidy go modules
	go mod tidy
