.PHONY: help build run test migrate-up migrate-down migrate-create docker-up docker-down clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the API binary
	@echo "Building API..."
	@go build -o bin/api ./cmd/api
	@echo "Build complete: bin/api"

run: ## Run the API locally
	@echo "Starting API server..."
	@go run ./cmd/api

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	@docker run --rm -v $(PWD)/migrations:/migrations --network host migrate/migrate \
		-path=/migrations/ \
		-database "postgres://postgres:postgres@localhost:5432/finances?sslmode=disable" up

migrate-down: ## Rollback last migration
	@echo "Rolling back migration..."
	@docker run --rm -v $(PWD)/migrations:/migrations --network host migrate/migrate \
		-path=/migrations/ \
		-database "postgres://postgres:postgres@localhost:5432/finances?sslmode=disable" down 1

migrate-create: ## Create a new migration (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(NAME)"
	@docker run --rm -v $(PWD)/migrations:/migrations migrate/migrate \
		create -ext sql -dir /migrations -seq $(NAME)

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@cd build && docker-compose up -d
	@echo "Containers started!"

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@cd build && docker-compose down
	@echo "Containers stopped!"

docker-logs: ## Show Docker logs
	@cd build && docker-compose logs -f

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@go clean
	@echo "Clean complete!"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated!"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete!"

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run || echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"

swagger: ## Generate Swagger documentation
	@echo "Generating Swagger docs..."
	@swag init -g cmd/api/main.go -o docs || echo "swag not installed. Run: go install github.com/swaggo/swag/cmd/swag@latest"
	@echo "Swagger docs generated at docs/"

