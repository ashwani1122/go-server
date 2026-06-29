package handlers

import (
	"net/http"

	"todo-server/models"

	"github.com/gin-gonic/gin"
)

var Todos = []models.Todo{
	{
		ID:        "todo-1",
		Title:     "Learn Go",
		Completed: false,
		UserId:    "user-1",
	},
}

func GetTodos(c *gin.Context) {
	c.JSON(http.StatusOK, Todos)
}

func GetTodoByID(c *gin.Context) {
	todoID := c.Param("todoId")

	for _, todo := range Todos {
		if todo.ID == todoID {
			c.JSON(http.StatusOK, todo)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "todo not found",
	})
}

func CreateTodo(c *gin.Context) {
	var newTodo models.Todo

	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	Todos = append(Todos, newTodo)

	c.JSON(http.StatusCreated, newTodo)
}

func CreateTodoForUser(c *gin.Context) {
	userID := c.Param("userId")

	userExists := false

	for _, user := range Users {
		if user.ID == userID {
			userExists = true
			break
		}
	}

	if !userExists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}

	var newTodo models.Todo

	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newTodo.UserId = userID

	Todos = append(Todos, newTodo)

	c.JSON(http.StatusCreated, newTodo)
}

func GetTodosByUserID(c *gin.Context) {
	userID := c.Param("userId")

	userTodos := []models.Todo{}

	for _, todo := range Todos {
		if todo.UserId == userID {
			userTodos = append(userTodos, todo)
		}
	}

	c.JSON(http.StatusOK, userTodos)
}

func UpdateTodo(c *gin.Context) {
	todoID := c.Param("todoId")

	var updatedTodo models.Todo

	if err := c.ShouldBindJSON(&updatedTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	for index, todo := range Todos {
		if todo.ID == todoID {
			Todos[index].Title = updatedTodo.Title
			Todos[index].Completed = updatedTodo.Completed

			c.JSON(http.StatusOK, Todos[index])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "todo not found",
	})
}

func DeleteTodo(c *gin.Context) {
	todoID := c.Param("todoId")

	for index, todo := range Todos {
		if todo.ID == todoID {
			Todos = append(Todos[:index], Todos[index+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"message": "todo deleted",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "todo not found",
	})
}