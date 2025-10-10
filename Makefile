.PHONY: build run docker-build docker-up docker-down docker-clean migrate-up migrate-down clean

# Build the Go application
build:
	go build -o main ./cmd/api

# Run the application locally
run:
	go run ./cmd/api/main.go

# Build Docker image
docker-build:
	docker-compose build

# Start Docker containers
docker-up:
	docker-compose up -d

# Stop Docker containers
docker-down:
	docker-compose down

# Stop and remove volumes
docker-clean:
	docker-compose down -v

# View logs
logs:
	docker-compose logs -f app

# Run migrations up
migrate-up:
	sql-migrate up -env="production"

# Run migrations down
migrate-down:
	sql-migrate down -env="production"

# Install dependencies
deps:
	go mod download
	go mod tidy

# Clean build artifacts
clean:
	rm -f main
	go clean

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Full setup: build and start containers
setup: docker-build docker-up

# Restart the application
restart: docker-down docker-up