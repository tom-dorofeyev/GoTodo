package todo

import (
	"errors"
	"sync"
	"time"
)

type InMemoryRepository struct {
	todos map[string]*Todo
	mu    sync.RWMutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		todos: make(map[string]*Todo),
	}
}

func (r *InMemoryRepository) Create(todo *Todo) (*Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[todo.ID]; exists {
		return nil, errors.New("todo already exists")
	}

	createdAt := time.Now()
	todo.CreatedAt = createdAt
	todo.UpdatedAt = createdAt
	r.todos[todo.ID] = todo
	return todo, nil
}

func (r *InMemoryRepository) GetByID(id string) (*Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todo, exists := r.todos[id]
	if !exists {
		return nil, errors.New("todo not found")
	}

	return todo, nil
}

func (r *InMemoryRepository) GetAll() ([]*Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todos := make([]*Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *InMemoryRepository) Update(todo *Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[todo.ID]; !exists {
		return errors.New("todo not found")
	}

	todo.UpdatedAt = time.Now()
	r.todos[todo.ID] = todo
	return nil
}

func (r *InMemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id]; !exists {
		return errors.New("todo not found")
	}

	delete(r.todos, id)
	return nil
}
