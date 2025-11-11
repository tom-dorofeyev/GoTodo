package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	_ "github.com/tom-dorofeyev/GoTodo/docs"
	"github.com/tom-dorofeyev/GoTodo/internal/todo"
)

// @title GoTodo API
// @version 1.0
// @description A REST API for managing todos, demonstrating clean architecture and SOLID principles
// @contact.name API Support
// @contact.url https://github.com/tom-dorofeyev/GoTodo
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:8080
// @BasePath /
func main() {
	var todoRepo todo.Repository

	storageType := os.Getenv("STORAGE_TYPE")
	if storageType == "mongodb" {
		mongoURI := os.Getenv("MONGO_URI")
		if mongoURI == "" {
			mongoURI = "mongodb://localhost:27017"
		}

		client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURI))
		if err != nil {
			log.Fatal("Failed to connect to MongoDB:", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Ping(ctx, nil); err != nil {
			log.Fatal("Failed to ping MongoDB:", err)
		}

		db := client.Database("gotodo")
		todoRepo = todo.NewMongoRepository(db)
		log.Println("Using MongoDB repository")
	} else {
		todoRepo = todo.NewInMemoryRepository()
		log.Println("Using in-memory repository")
	}

	todoService := todo.NewTodoService(todoRepo)
	todoController := todo.NewController(todoService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/api/v1")
	{
		todos := v1.Group("/todos")
		{
			todos.POST("", todoController.CreateTodo)
			todos.GET("", todoController.GetAllTodos)
			todos.GET("/:id", todoController.GetTodoByID)
			todos.PUT("/:id", todoController.UpdateTodo)
			todos.DELETE("/:id", todoController.DeleteTodo)
		}
	}

	log.Println("Starting server on :8080")
	log.Println("Swagger docs available at http://localhost:8080/swagger/index.html")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
