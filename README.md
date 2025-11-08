# GoTodo - REST API Todo Application

A RESTful API for managing todos, built with Go and following clean architecture principles with domain-driven design.

## Architecture

This project demonstrates Go best practices and SOLID principles with a domain-separated structure:

- **Domain-Driven Design**: Each domain (todo, user, etc.) is self-contained
- **Controller Layer**: Handles HTTP requests and responses
- **UseCase Layer**: Contains business logic
- **Repository Layer**: Manages data persistence (in-memory or MongoDB)
- **Dependency Injection**: All layers depend on abstractions, not concrete implementations

### SOLID Principles Demonstrated

1. **Single Responsibility**: Each layer has one clear purpose
   - Controllers handle HTTP concerns only
   - UseCases handle business logic only
   - Repositories handle data access only

2. **Open/Closed**: Easy to extend with new implementations without modifying existing code
   - Add new repository implementations without changing usecases or controllers
   - Add new domains without touching existing ones

3. **Liskov Substitution**: **`InMemoryRepository` and `MongoRepository` are interchangeable**
   - Both implement `Repository` interface
   - Swap implementations via environment variable without code changes
   - No other layer needs to know which implementation is being used

4. **Interface Segregation**: Small, focused interfaces
   - `Repository` interface contains only essential methods
   - `UseCase` interface defines clear business operations

5. **Dependency Inversion**: Depend on abstractions, not concretions
   - UseCase depends on `Repository` interface, not concrete repository
   - Controller depends on `UseCase` interface, not concrete usecase

## Project Structure

```
GoTodo/
├── cmd/api/                      # Application entry point
│   └── main.go
├── internal/                     # Private application code
│   ├── todo/                     # Todo domain (self-contained)
│   │   ├── model.go              # Domain models
│   │   ├── repository.go         # Repository interface
│   │   ├── repository_inmemory.go    # In-memory implementation
│   │   ├── repository_mongo.go       # MongoDB implementation (LSP!)
│   │   ├── repository_test.go    # Repository tests
│   │   ├── usecase.go            # Business logic
│   │   └── controller.go         # HTTP handlers with Swagger annotations
│   └── user/                     # User domain (placeholder for future)
│       └── README.md
├── pkg/                          # Public packages
│   └── response/                 # HTTP response helpers
├── docs/                         # Generated Swagger documentation
├── go.mod
├── go.sum
├── Dockerfile
├── Makefile
├── .gitignore
├── .golangci.yml
└── README.md
```

## Domain Separation

The project is structured to support multiple domains. Each domain is a self-contained package:

- **Current**: `internal/todo/` - Todo management
- **Future**: `internal/user/` - User management (prepared structure)

To add a new domain, simply create a new package following the same pattern as `todo`.

## Prerequisites

- Go 1.21 or higher
- Make (optional, for using Makefile commands)
- Docker (optional, for containerization)
- MongoDB (optional, if using MongoDB storage)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd GoTodo
```

2. Install dependencies:
```bash
go mod download
```

## Running the Application

### Using In-Memory Storage (Default)

```bash
# Using Make (generates Swagger docs automatically)
make run

# Or using Go directly
go run cmd/api/main.go
```

### Using MongoDB Storage (Liskov Substitution Principle Demo!)

```bash
# Start MongoDB (using Docker)
docker run -d -p 27017:27017 --name mongodb mongo:latest

# Run with MongoDB
STORAGE_TYPE=mongodb make run

# Or with custom MongoDB URI
STORAGE_TYPE=mongodb MONGO_URI=mongodb://localhost:27017 go run cmd/api/main.go
```

**Notice**: Switching from in-memory to MongoDB requires **ZERO code changes** - only an environment variable! This demonstrates the Liskov Substitution Principle in action.

### Using Docker

```bash
# Build the image
make docker-build

# Run with in-memory storage
docker run -p 8080:8080 gotodo

# Run with MongoDB
docker run -p 8080:8080 -e STORAGE_TYPE=mongodb -e MONGO_URI=mongodb://host.docker.internal:27017 gotodo
```

The server will start on `http://localhost:8080`

## API Documentation

### Swagger UI

Interactive API documentation is available at:
```
http://localhost:8080/swagger/index.html
```

Swagger documentation is **integrated into the code** using annotations and automatically stays in sync with your implementation.

### Generate Swagger Docs

```bash
make swagger
```

This generates the Swagger documentation from code annotations in `internal/todo/controller.go`.

## API Endpoints

### Health Check
```
GET /health
```

### Todo Endpoints

All endpoints are documented in Swagger. Quick reference:

- `POST /api/v1/todos` - Create a new todo
- `GET /api/v1/todos` - Get all todos
- `GET /api/v1/todos/:id` - Get a todo by ID
- `PUT /api/v1/todos/:id` - Update a todo
- `DELETE /api/v1/todos/:id` - Delete a todo

### Example Request

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"Study clean architecture"}'
```

## API Response Format

All responses follow a consistent format:

**Success Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "title": "Todo title",
    "description": "Todo description",
    "completed": false,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Response:**
```json
{
  "success": false,
  "error": "error message"
}
```

## Testing

Run tests with:

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run tests with verbose output
go test -v ./...
```

## Linting

This project uses golangci-lint for code quality:

```bash
# Run linter
make lint

# Run linter with auto-fix
make lint-fix
```

## Building

```bash
# Build the binary
make build

# The binary will be created at ./bin/gotodo
./bin/gotodo
```

## Development Commands

```bash
make help           # Show all available commands
make run            # Generate Swagger docs and run the application
make build          # Build the binary
make test           # Run tests
make test-coverage  # Run tests with coverage
make swagger        # Generate Swagger documentation
make lint           # Run linter
make lint-fix       # Run linter with auto-fix
make clean          # Clean build artifacts
make docker-build   # Build Docker image
```

## Repository Implementations (Liskov Substitution)

This project includes two repository implementations for the Todo domain:

1. **InMemoryRepository**: Stores todos in memory using a map with mutex for thread-safety
2. **MongoRepository**: Stores todos in MongoDB with proper context handling

Both implement the same `Repository` interface, meaning they can be swapped without any code changes. This is the **Liskov Substitution Principle** in action:

```go
// Both of these work identically in the application!
var todoRepo todo.Repository

// Option 1: In-memory
todoRepo = todo.NewInMemoryRepository()

// Option 2: MongoDB
todoRepo = todo.NewMongoRepository(db)

// The rest of the application doesn't know or care which one we chose!
todoUseCase := todo.NewUseCase(todoRepo)
```

## Adding a New Domain

To add a new domain (e.g., `user`), create a new package under `internal/`:

1. Create `internal/user/model.go` with your domain models
2. Create `internal/user/repository.go` with the repository interface
3. Implement repositories (e.g., `repository_inmemory.go`, `repository_mongo.go`)
4. Create `internal/user/usecase.go` with business logic
5. Create `internal/user/controller.go` with HTTP handlers and Swagger annotations
6. Wire it up in `cmd/api/main.go`

See `internal/user/README.md` for a detailed template.

## Technologies Used

- **[Gin](https://github.com/gin-gonic/gin)**: Fast HTTP web framework (most popular Go web framework)
- **[UUID](https://github.com/google/uuid)**: UUID generation for unique IDs
- **[MongoDB Driver](https://github.com/mongodb/mongo-go-driver)**: Official MongoDB driver for Go
- **[Swagger](https://github.com/swaggo/swag)**: Automated API documentation integrated with code
- **Standard Library**: Go's built-in packages for testing, context, sync, etc.

## Why This Architecture Matters for Employers

This project demonstrates:

1. **Clean Architecture**: Clear separation of concerns across layers
2. **Domain-Driven Design**: Easy to scale with multiple domains
3. **SOLID Principles**: Not just theory - practical application
4. **Testability**: Interface-based design makes testing easy
5. **Maintainability**: Changes to one layer don't affect others
6. **Scalability**: Easy to add new features or swap implementations
7. **Production-Ready Patterns**: Proper error handling, structured logging, context usage
8. **API Documentation**: Swagger integrated with code, always in sync

## License

MIT License
