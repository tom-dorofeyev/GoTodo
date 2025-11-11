package todo

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tom-dorofeyev/GoTodo/pkg/response"
)

type Controller struct {
	service TodoService
}

func NewController(service TodoService) *Controller {
	return &Controller{
		service: service,
	}
}

// CreateTodo godoc
// @Summary Create a new todo
// @Description Create a new todo item with title and description
// @Tags todos
// @Accept json
// @Produce json
// @Param todo body CreateTodoRequest true "Todo to create"
// @Success 201 {object} response.Response{data=Todo}
// @Failure 400 {object} response.Response
// @Router /api/v1/todos [post]
func (ctrl *Controller) CreateTodo(c *gin.Context) {
	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	todo, err := ctrl.service.CreateTodo(&req)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	response.Success(c, http.StatusCreated, todo)
}

// GetTodoByID godoc
// @Summary Get a todo by ID
// @Description Get a single todo item by its ID
// @Tags todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Success 200 {object} response.Response{data=Todo}
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/todos/{id} [get]
func (ctrl *Controller) GetTodoByID(c *gin.Context) {
	id := c.Param("id")

	todo, err := ctrl.service.GetTodoByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, err)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusOK, todo)
}

// GetAllTodos godoc
// @Summary Get all todos
// @Description Get a list of all todo items
// @Tags todos
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]Todo}
// @Failure 500 {object} response.Response
// @Router /api/v1/todos [get]
func (ctrl *Controller) GetAllTodos(c *gin.Context) {
	todos, err := ctrl.service.GetAllTodos()
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusOK, todos)
}

// UpdateTodo godoc
// @Summary Update a todo
// @Description Update an existing todo item by ID
// @Tags todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Param todo body UpdateTodoRequest true "Todo updates"
// @Success 200 {object} response.Response{data=Todo}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/todos/{id} [put]
func (ctrl *Controller) UpdateTodo(c *gin.Context) {
	id := c.Param("id")

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	todo, err := ctrl.service.UpdateTodo(id, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, err)
			return
		}
		response.BadRequest(c, err)
		return
	}

	response.Success(c, http.StatusOK, todo)
}

// DeleteTodo godoc
// @Summary Delete a todo
// @Description Delete a todo item by ID
// @Tags todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/todos/{id} [delete]
func (ctrl *Controller) DeleteTodo(c *gin.Context) {
	id := c.Param("id")

	err := ctrl.service.DeleteTodo(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.NotFound(c, err)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "todo deleted successfully"})
}
