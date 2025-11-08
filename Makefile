.PHONY: help run build test test-coverage lint lint-fix clean docker-build swagger

APP_NAME=gotodo
BUILD_DIR=bin
MAIN_PATH=cmd/api/main.go

help:
	@echo "Available commands:"
	@echo "  make run             - Run the application"
	@echo "  make build           - Build the application binary"
	@echo "  make test            - Run tests"
	@echo "  make test-coverage   - Run tests with coverage report"
	@echo "  make swagger         - Generate Swagger documentation"
	@echo "  make lint            - Run linter"
	@echo "  make lint-fix        - Run linter with auto-fix"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make docker-build    - Build Docker image"

swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs

run: swagger
	go run $(MAIN_PATH)

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint:
	golangci-lint run

lint-fix:
	golangci-lint run --fix

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	rm -rf docs

docker-build:
	docker build -t $(APP_NAME):latest .
