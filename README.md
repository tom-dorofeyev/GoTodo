# GoTodo

A production-ready RESTful API built with Go, demonstrating clean architecture, SOLID principles, and modern Go development practices.

## Quick Start

```bash
# Clone and run
git clone https://github.com/tom-dorofeyev/GoTodo.git
cd GoTodo
make run
```

Visit `http://localhost:8080/swagger/index.html` for interactive API documentation.

## What This Demonstrates

**Go Fundamentals**
- Clean architecture with proper separation of concerns
- Interface-based design for testability and flexibility
- Concurrent-safe in-memory storage using sync.RWMutex
- Proper error handling and context usage

**Production Practices**
- RESTful API design with Gin framework
- Auto-generated Swagger documentation
- Repository pattern with swappable implementations (in-memory & MongoDB)
- Comprehensive unit tests
- Docker support with multi-stage builds

**SOLID Principles in Action**
- Switch between storage backends with zero code changes:
  ```bash
  # In-memory storage
  make run

  # MongoDB storage (requires MongoDB running)
  STORAGE_TYPE=mongodb make run
  ```

## Project Structure

```
GoTodo/
├── cmd/api/              # Application entry point
├── internal/todo/        # Core domain logic
│   ├── model.go          # Domain models
│   ├── repository.go     # Repository interface
│   ├── repository_*.go   # Storage implementations
│   ├── service.go        # Business logic
│   └── controller.go     # HTTP handlers
├── pkg/                  # Shared packages
└── docs/                 # Auto-generated Swagger docs
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/todos` | Create todo |
| GET | `/api/v1/todos` | List all todos |
| GET | `/api/v1/todos/:id` | Get todo by ID |
| PUT | `/api/v1/todos/:id` | Update todo |
| DELETE | `/api/v1/todos/:id` | Delete todo |

## Tech Stack

- **Go 1.24** - Latest Go features
- **Gin** - High-performance HTTP framework
- **MongoDB** - NoSQL database integration
- **Swagger** - API documentation
- **Docker** - Containerization

## Available Commands

```bash
make run             # Run the application
make test            # Run all tests
make test-coverage   # Generate coverage report
make build           # Build binary
make docker-build    # Build Docker image
make swagger         # Generate API docs
```

## Testing

```bash
make test
# Includes unit tests for repositories with proper table-driven test design
```

## Docker Deployment

```bash
# Build and run
make docker-build
docker run -p 8080:8080 gotodo

# With MongoDB
docker run -p 8080:8080 \
  -e STORAGE_TYPE=mongodb \
  -e MONGO_URI=mongodb://host.docker.internal:27017 \
  gotodo
```

## Key Features

- **Clean Architecture** - Domain-driven design with clear layer separation
- **Interface Segregation** - Small, focused interfaces for better maintainability
- **Dependency Injection** - All dependencies injected via constructors
- **Liskov Substitution** - Swap storage implementations seamlessly
- **Thread-Safe** - Concurrent-safe operations using Go's sync primitives
- **Production Ready** - Proper logging, error handling, and graceful shutdown

## Example Usage

```bash
# Create a todo
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"Master clean architecture patterns"}'

# Get all todos
curl http://localhost:8080/api/v1/todos
```
