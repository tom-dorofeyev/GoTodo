package todo

import (
	"errors"

	"github.com/google/uuid"
)

type TodoService interface {
	CreateTodo(req *CreateTodoRequest) (*Todo, error)
	GetTodoByID(id string) (*Todo, error)
	GetAllTodos() ([]*Todo, error)
	UpdateTodo(id string, req *UpdateTodoRequest) (*Todo, error)
	DeleteTodo(id string) error
}

type todoService struct {
	repo Repository
}

func NewTodoService(repo Repository) TodoService {
	return &todoService{
		repo: repo,
	}
}

func (u *todoService) CreateTodo(req *CreateTodoRequest) (*Todo, error) {
	if req.Title == "" {
		return nil, errors.New("title is required")
	}

	todo := &Todo{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
	}

	createdTodo, err := u.repo.Create(todo)
	if err != nil {
		return nil, err
	}

	return createdTodo, nil
}

func (u *todoService) GetTodoByID(id string) (*Todo, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

	return u.repo.GetByID(id)
}

func (u *todoService) GetAllTodos() ([]*Todo, error) {
	return u.repo.GetAll()
}

func (u *todoService) UpdateTodo(id string, req *UpdateTodoRequest) (*Todo, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

	todo, err := u.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Only update fields that are provided
	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Completed != nil {
		todo.Completed = *req.Completed
	}

	if err := u.repo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (u *todoService) DeleteTodo(id string) error {
	if id == "" {
		return errors.New("id is required")
	}

	return u.repo.Delete(id)
}
