.PHONY: help build run stop test bench clean docker-up docker-down publisher stress-test

help:
	@echo "=== Order Service Commands ==="
	@echo ""
	@echo "Docker:"
	@echo "  make docker-up       - Запустить PostgreSQL и NATS"
	@echo "  make docker-down     - Остановить Docker контейнеры"
	@echo "  make docker-logs     - Показать логи контейнеров"
	@echo ""
	@echo "Service:"
	@echo "  make run             - Запустить сервис"
	@echo "  make build           - Собрать бинарные файлы"
	@echo "  make stop            - Остановить сервис"
	@echo ""
	@echo "Testing:"
	@echo "  make test            - Запустить unit тесты"
	@echo "  make test-verbose    - Запустить тесты с подробным выводом"
	@echo "  make bench           - Запустить бенчмарки"
	@echo "  make coverage        - Показать покрытие тестами"
	@echo ""
	@echo "Publisher:"
	@echo "  make publisher       - Отправить 10 тестовых заказов"
	@echo "  make publisher-1     - Отправить 1 заказ"
	@echo "  make publisher-100   - Отправить 100 заказов"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean           - Очистить бинарники и кэш"
	@echo "  make clean-all       - Полная очистка (включая Docker volumes)"

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@timeout /t 10 /nobreak >nul
	@echo "Docker containers started!"

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-ps:
	docker-compose ps

run: docker-up
	@echo "Starting Order Service..."
	go run cmd/service/main.go

build:
	@echo "Building binaries..."
	@if not exist "bin" mkdir bin
	go build -o bin/service.exe cmd/service/main.go
	go build -o bin/publisher.exe cmd/publisher/main.go
	@echo "Build complete! Binaries in ./bin/"

stop:
	@echo "Stopping service..."
	@taskkill /F /IM service.exe 2>nul || echo "Service not running"

test:
	@echo "Running tests..."
	go test ./tests/...

test-verbose:
	@echo "Running tests (verbose)..."
	go test -v ./tests/...

bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./tests/...

coverage:
	@echo "Generating coverage report..."
	go test -coverprofile=coverage.out ./tests/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

publisher:
	@echo "Publishing 10 test orders..."
	go run cmd/publisher/main.go -count=10

publisher-1:
	@echo "Publishing 1 test order..."
	go run cmd/publisher/main.go -count=1

publisher-100:
	@echo "Publishing 100 test orders..."
	go run cmd/publisher/main.go -count=100

clean:
	@echo "Cleaning..."
	@if exist "bin" rd /s /q bin
	@if exist "coverage.out" del coverage.out
	@if exist "coverage.html" del coverage.html
	go clean
	@echo "Clean complete!"

clean-all: clean docker-down
	@echo "Removing Docker volumes..."
	docker-compose down -v
	@echo "Full cleanup complete!"

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...

check: fmt vet test
	@echo "All checks passed!"

.DEFAULT_GOAL := help