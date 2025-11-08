package todo

import (
	"testing"
)

func TestCreateTodo(t *testing.T) {
	// Arrange
	repo := NewInMemoryRepository()
	todo := &Todo{
		ID:          "test-id-123",
		Title:       "Test Todo",
		Description: "This is a test todo",
		Completed:   false,
	}

	// Act
	createdTodo, createTodoErr := repo.Create(todo)
	_, duplicateIdErr := repo.Create(todo)

	// Assert
	if createTodoErr != nil {
		t.Errorf("expected no error, got %v", createTodoErr)
	}

	if createdTodo.Title != "Test Todo" {
		t.Errorf("expected Title to be \"Test Todo\", got %v", createdTodo.Title)
	}

	if createdTodo.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, got zero value")
	}

	if createdTodo.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set, got zero value")
	}

	if !createdTodo.CreatedAt.Equal(createdTodo.UpdatedAt) {
		t.Errorf("expected CreatedAt and UpdatedAt to be equal on creation, got %v and %v",
			createdTodo.CreatedAt, createdTodo.UpdatedAt)
	}

	if duplicateIdErr == nil {
		t.Errorf("expected duplicate ID to cause error")
	}
}
