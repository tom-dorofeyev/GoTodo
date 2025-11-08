# User Domain

This directory is a placeholder for the future User domain.

## Structure

When implementing the user domain, follow the same pattern as the todo domain:

- `model.go` - User entity and request/response types
- `repository.go` - Repository interface
- `repository_inmemory.go` - In-memory implementation
- `repository_mongo.go` - MongoDB implementation
- `repository_test.go` - Repository tests
- `usecase.go` - Business logic layer
- `controller.go` - HTTP handlers with Swagger annotations

## Example

```go
type User struct {
    ID        string
    Email     string
    Name      string
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Repository interface {
    Create(user *User) error
    GetByID(id string) (*User, error)
    GetAll() ([]*User, error)
    Update(user *User) error
    Delete(id string) error
}

// ... implementations follow
```
