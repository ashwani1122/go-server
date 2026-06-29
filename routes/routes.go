package routes

import (
	"todo-server/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	userRoutes := r.Group("/users")
	{
		userRoutes.GET("", handlers.GetUsers)
		userRoutes.POST("", handlers.CreateUser)
		userRoutes.GET("/:userId", handlers.GetUserByID)
		userRoutes.GET("/:userId/todos", handlers.GetTodosByUserID)
		userRoutes.POST("/:userId/todos", handlers.CreateTodoForUser)
		userRoutes.GET("/:userId/with-todos", handlers.GetUserWithTodos)
	}

	todoRoutes := r.Group("/todos")
	{
		todoRoutes.GET("", handlers.GetTodos)
		todoRoutes.POST("", handlers.CreateTodo)
		todoRoutes.GET("/:todoId", handlers.GetTodoByID)
		todoRoutes.PUT("/:todoId", handlers.UpdateTodo)
		todoRoutes.DELETE("/:todoId", handlers.DeleteTodo)
	}
}