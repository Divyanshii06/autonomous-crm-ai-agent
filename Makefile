.PHONY: help install build run test clean docker-up docker-down docker-logs

help:
	@echo "ApexFlow - Makefile Commands"
	@echo "============================="
	@echo "make install       - Download Go dependencies"
	@echo "make build         - Build the application"
	@echo "make run           - Run the application"
	@echo "make test          - Run tests"
	@echo "make clean         - Clean build artifacts"
	@echo "make docker-up     - Start Docker containers"
	@echo "make docker-down   - Stop Docker containers"
	@echo "make docker-logs   - View Docker logs"
	@echo "make dev           - Run in development mode"

install:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

build:
	@echo "Building ApexFlow..."
	go build -o apexflow cmd/server/main.go
	@echo "Build complete: ./apexflow"

run:
	@echo "Running ApexFlow..."
	go run cmd/server/main.go

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning artifacts..."
	rm -f apexflow
	go clean

docker-up:
	@echo "Starting Docker services..."
	docker-compose up -d
	@echo "Waiting for services to be healthy..."
	sleep 15
	docker-compose ps

docker-down:
	@echo "Stopping Docker services..."
	docker-compose down

docker-logs:
	@echo "Showing Docker logs (Ctrl+C to stop)..."
	docker-compose logs -f

docker-build:
	@echo "Building Docker image..."
	docker build -t apexflow:latest .

docker-run: docker-build
	@echo "Running ApexFlow container..."
	docker run -p 8080:8080 \
		-e POSTGRES_HOST=postgres \
		-e REDIS_ADDR=redis:6379 \
		-e KAFKA_BROKERS=kafka:9092 \
		apexflow:latest

dev: docker-up
	@echo "Starting development environment..."
	@echo "Services running on:"
	@echo "  - ApexFlow API: http://localhost:8080"
	@echo "  - Kafka UI: http://localhost:8080"
	@echo "  - PostgreSQL: localhost:5432"
	@echo "  - Redis: localhost:6379"
	@echo ""
	go run cmd/server/main.go

lint:
	@echo "Running linter..."
	go fmt ./...
	go vet ./...

ci: install test build
	@echo "CI build complete!"

all: help
