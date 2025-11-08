package todo

type Repository interface {
	Create(todo *Todo) (*Todo, error)
	GetByID(id string) (*Todo, error)
	GetAll() ([]*Todo, error)
	Update(todo *Todo) error
	Delete(id string) error
}
